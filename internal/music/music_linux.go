//go:build linux

package music

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

// Modo musica por el dongle 2.4G (paquete 0B 1C). Formato reconstruido de capturas del
// software oficial: 21 niveles (0-5), uno por columna, enviados ~30 veces por segundo.
// El teclado no los guarda: si dejan de llegar, vuelve a su iluminacion normal.

const (
	musicColumns   = 21
	musicRate      = 48000
	musicFPS       = 30
	musicWindow    = 2048
	musicMaxLevel  = 5.0
	musicTilt      = 10.0 // dB extra hacia los agudos
	musicKeepalive = 250 * time.Millisecond
	musicIdleLimit = 20 * time.Second
)

type Config struct {
	Fore   int     `json:"fore"`   // efecto principal (1-7)
	Back   int     `json:"back"`   // fondo (0-12)
	Bright int     `json:"bright"` // brillo del fondo (0-100)
	Gain   float64 `json:"gain"`   // amplitud: cuanto reaccionan las barras
	Source string  `json:"source"` // "monitor" (lo que suena) o "mic"
}

func (c Config) validate() error {
	switch {
	case c.Fore < 1 || c.Fore > 7:
		return errors.New("el efecto debe estar entre 1 y 7")
	case c.Back < 0 || c.Back > 12:
		return errors.New("el fondo debe estar entre 0 y 12")
	case c.Bright < 0 || c.Bright > 100:
		return errors.New("el brillo del fondo debe estar entre 0 y 100")
	case c.Gain < 0.1 || c.Gain > 4:
		return errors.New("la amplitud debe estar entre 0.1 y 4")
	case c.Source != "monitor" && c.Source != "mic":
		return errors.New("la fuente debe ser \"monitor\" o \"mic\"")
	}
	return nil
}

// frameSender es lo que el bucle necesita del teclado (permite probarlo sin hardware).
type frameSender interface {
	SendMusicFrame(fore, back, bright byte, levels [21]byte) error
	Close() error
}

// Player owns one audio stream. deviceMu serializes its frame writes
// with other operations using the same keyboard.
type Player struct {
	deviceMu    *sync.Mutex
	mu          sync.Mutex
	running     bool
	cancel      context.CancelFunc
	done        chan struct{}
	cfg         Config
	lastSeen    time.Time
	err         string
	levels      [musicColumns]byte
	wired       bool
	desktop     bool
	sent, acked atomic.Int64
}

func New(deviceMu *sync.Mutex) *Player {
	return &Player{deviceMu: deviceMu}
}

type Status struct {
	Running     bool
	Error       string
	Sent, Acked int64
	Levels      [musicColumns]byte
}

// ---- analisis de audio (puro, probado en music_test.go) ----

func hann(n int) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n-1))
	}
	return w
}

// fft: transformada de Fourier iterativa (radix-2). len(a) debe ser potencia de 2.
func fft(a []complex128) {
	n := len(a)
	j := 0
	for i := 1; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for length := 2; length <= n; length <<= 1 {
		ang := -2 * math.Pi / float64(length)
		wl := complex(math.Cos(ang), math.Sin(ang))
		for i := 0; i < n; i += length {
			w := complex(1, 0)
			for k := 0; k < length/2; k++ {
				u := a[i+k]
				v := a[i+k+length/2] * w
				a[i+k] = u + v
				a[i+k+length/2] = u - v
				w *= wl
			}
		}
	}
}

// bandBins reparte los bins de la FFT en 21 bandas logaritmicas entre 40 Hz y 16 kHz.
func bandBins(size, rate int) [musicColumns][]int {
	var out [musicColumns][]int
	edge := func(i int) float64 { return 40 * math.Pow(16000.0/40.0, float64(i)/musicColumns) }
	for i := 0; i < musicColumns; i++ {
		lo, hi := edge(i), edge(i+1)
		for k := 1; k <= size/2; k++ {
			if f := float64(k) * float64(rate) / float64(size); f >= lo && f < hi {
				out[i] = append(out[i], k)
			}
		}
		if len(out[i]) == 0 { // banda mas estrecha que un bin: el mas cercano
			mid := math.Sqrt(lo * hi)
			best, bestD := 1, math.MaxFloat64
			for k := 1; k <= size/2; k++ {
				if d := math.Abs(float64(k)*float64(rate)/float64(size) - mid); d < bestD {
					best, bestD = k, d
				}
			}
			out[i] = []int{best}
		}
	}
	return out
}

// computeLevels convierte el espectro en 21 niveles (0-5). smooth conserva el estado
// entre fotogramas: sube de golpe y baja suavemente.
func computeLevels(spec []complex128, bins [musicColumns][]int, gain float64, smooth *[musicColumns]float64) [musicColumns]byte {
	var out [musicColumns]byte
	for i := 0; i < musicColumns; i++ {
		var sum float64
		for _, k := range bins[i] {
			sum += cmplx.Abs(spec[k]) / float64(len(spec))
		}
		m := sum / float64(len(bins[i]))
		db := 20*math.Log10(m+1e-9) + musicTilt*float64(i)/float64(musicColumns-1)
		lvl := (db + 75) / 50 * musicMaxLevel * gain
		lvl = math.Max(0, math.Min(musicMaxLevel, lvl))
		if lvl > smooth[i] {
			smooth[i] = lvl
		} else {
			smooth[i] = smooth[i]*0.75 + lvl*0.25
		}
		out[i] = byte(math.Round(smooth[i]))
	}
	return out
}

// ---- control ----

func startCapture(ctx context.Context, source string) (*exec.Cmd, io.Reader, error) {
	dev := "@DEFAULT_MONITOR@"
	if source == "mic" {
		dev = "@DEFAULT_SOURCE@"
	}
	cmd := exec.CommandContext(ctx, "parec", "--format=s16le", fmt.Sprintf("--rate=%d", musicRate),
		"--channels=1", "--latency-msec=20", "-d", dev)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("no se pudo iniciar parec (¿esta instalado libpulse?): %w", err)
	}
	return cmd, out, nil
}

func (p *Player) Start(parent context.Context, cfg Config) error {
	return p.start(parent, cfg, false, false, func() (frameSender, error) { return aula.OpenWireless() })
}

func (p *Player) StartDesktop(parent context.Context, cfg Config) error {
	return p.start(parent, cfg, false, true, func() (frameSender, error) { return aula.OpenWireless() })
}

type wiredSender struct {
	*aula.Device
	keys    []keylayout.Key
	started time.Time
	restore func(*aula.Device) error
}

func (s *wiredSender) SendMusicFrame(fore, back, bright byte, levels [musicColumns]byte) error {
	if s.started.IsZero() {
		s.started = time.Now()
	}
	cfg := Config{Fore: int(fore), Back: int(back), Bright: int(bright)}
	return s.StreamRGBFrame(KeyFrame(s.keys, cfg, levels, time.Since(s.started)))
}

func (s *wiredSender) Close() error {
	defer s.Device.Close()
	if !s.started.IsZero() {
		return s.restore(s.Device)
	}
	return nil
}

func (p *Player) StartWired(parent context.Context, cfg Config, keys []keylayout.Key, restore func(*aula.Device) error) error {
	return p.start(parent, cfg, true, true, func() (frameSender, error) {
		dev, err := aula.Open()
		if err != nil {
			return nil, err
		}
		return &wiredSender{Device: dev, keys: keys, restore: restore}, nil
	})
}

func (p *Player) start(parent context.Context, cfg Config, wired, desktop bool, open func() (frameSender, error)) error {
	if err := cfg.validate(); err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastSeen = time.Now()

	if p.running {
		if p.cfg.Source != cfg.Source || p.wired != wired {
			return errors.New("para cambiar la fuente de audio, detén el modo música y vuelve a activarlo")
		}
		p.cfg = cfg
		return nil
	}

	dev, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(parent)
	cmd, pcm, err := startCapture(ctx, cfg.Source)
	if err != nil {
		cancel()
		dev.Close()
		return err
	}

	p.running, p.cancel, p.cfg, p.err = true, cancel, cfg, ""
	p.wired, p.desktop, p.levels = wired, desktop, [musicColumns]byte{}
	p.done = make(chan struct{})
	p.sent.Store(0)
	p.acked.Store(0)
	go p.loop(ctx, p.done, dev, cmd, pcm)
	return nil
}

func (p *Player) Update(cfg Config) {
	if cfg.validate() != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running && p.cfg.Source == cfg.Source {
		p.cfg = cfg
	}
}

func (p *Player) Stop() {
	p.mu.Lock()
	cancel, done := p.cancel, p.done
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

// Status also renews the heartbeat so a closed frontend cannot leave audio capture running.
func (p *Player) Status() Status {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastSeen = time.Now()
	return Status{Running: p.running, Error: p.err, Sent: p.sent.Load(), Acked: p.acked.Load(), Levels: p.levels}
}

func (p *Player) fail(msg string) {
	p.mu.Lock()
	p.err = msg
	p.mu.Unlock()
}

func (p *Player) loop(ctx context.Context, done chan struct{}, dev frameSender, cmd *exec.Cmd, pcm io.Reader) {
	defer func() {
		if cmd != nil {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			_ = cmd.Wait()
		}
		p.mu.Lock()
		cfg, wired := p.cfg, p.wired
		p.mu.Unlock()
		p.deviceMu.Lock()
		if !wired {
			_ = dev.SendMusicFrame(byte(cfg.Fore), byte(cfg.Back), byte(cfg.Bright), [musicColumns]byte{})
		}
		err := dev.Close()
		p.deviceMu.Unlock()
		if err != nil {
			p.fail("no se pudo restaurar la iluminación: " + err.Error())
		}
		p.mu.Lock()
		p.running = false
		p.mu.Unlock()
		close(done)
	}()

	hop := musicRate / musicFPS
	samples := make([]float64, musicWindow)
	win := hann(musicWindow)
	bins := bandBins(musicWindow, musicRate)
	spec := make([]complex128, musicWindow)
	var smooth [musicColumns]float64
	var levels, last [musicColumns]byte
	var lastCfg Config
	var lastSend, lastAudio time.Time
	keepalive := time.NewTicker(musicKeepalive)
	defer keepalive.Stop()
	readContext, stopReading := context.WithCancel(ctx)
	defer stopReading()
	frames := make(chan []byte)
	go func() {
		defer close(frames)
		for {
			raw := make([]byte, hop*2)
			if _, err := io.ReadFull(pcm, raw); err != nil {
				return
			}
			select {
			case frames <- raw:
			case <-readContext.Done():
				return
			}
		}
	}()

	for ctx.Err() == nil {
		var raw []byte
		select {
		case <-ctx.Done():
			return
		case next, ok := <-frames:
			if !ok {
				if ctx.Err() == nil {
					p.fail("se cerró la fuente de audio. Comprueba la salida de sonido y vuelve a activar Música.")
				}
				return
			}
			raw, lastAudio = next, time.Now()
		case <-keepalive.C:
			if time.Since(lastAudio) > 2*musicKeepalive {
				levels = [musicColumns]byte{}
			}
		}

		p.mu.Lock()
		cfg, desktop, idle := p.cfg, p.desktop, time.Since(p.lastSeen)
		p.mu.Unlock()
		if !desktop && idle > musicIdleLimit {
			p.fail("detenido: la interfaz dejó de responder")
			return
		}

		if raw != nil {
			copy(samples, samples[hop:])
			for i := 0; i < hop; i++ {
				samples[musicWindow-hop+i] = float64(int16(binary.LittleEndian.Uint16(raw[2*i:]))) / 32768
			}
			for i := range spec {
				spec[i] = complex(samples[i]*win[i], 0)
			}
			fft(spec)
			levels = computeLevels(spec, bins, cfg.Gain, &smooth)
		}
		p.mu.Lock()
		p.levels = levels
		p.mu.Unlock()

		if levels == last && cfg == lastCfg && time.Since(lastSend) < musicKeepalive && raw != nil {
			continue // sin cambios: solo un latido cada 250 ms para mantener el modo
		}
		p.deviceMu.Lock()
		err := dev.SendMusicFrame(byte(cfg.Fore), byte(cfg.Back), byte(cfg.Bright), levels)
		p.deviceMu.Unlock()
		p.sent.Add(1)
		switch {
		case err == nil:
			p.acked.Add(1)
		case errors.Is(err, aula.ErrNoACK):
			// un fotograma perdido no importa
		default:
			p.fail("error al enviar al teclado: " + err.Error())
			return
		}
		last, lastCfg, lastSend = levels, cfg, time.Now()
	}
}
