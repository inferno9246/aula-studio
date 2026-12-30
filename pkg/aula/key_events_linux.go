//go:build linux

package aula

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// WatchKeyPresses listens to the selected Aula keyboard's Linux input events.
// It opens the keyboard read-only, without grabbing it, and reports LED indices
// for key-down events only. It never observes other keyboards.
func WatchKeyPresses(ctx context.Context, wireless bool, ready func(), pressed func(uint8)) error {
	nodes, err := aulaInputNodes(wireless)
	if err != nil {
		return err
	}
	type input struct {
		fd   int
		scan uint32
	}
	var inputs []input
	defer func() {
		for _, dev := range inputs {
			_ = syscall.Close(dev.fd)
		}
	}()
	for _, node := range nodes {
		fd, err := syscall.Open(node, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err != nil {
			return fmt.Errorf("leer pulsaciones del Aula (%s): %w", filepath.Base(node), err)
		}
		inputs = append(inputs, input{fd: fd})
	}
	ready()
	stampSize := int(unsafe.Sizeof(syscall.Timeval{}))
	eventSize := stampSize + 8
	buf := make([]byte, eventSize*32)
	ticker := time.NewTicker(12 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		for i := range inputs {
			dev := &inputs[i]
			for ctx.Err() == nil {
				n, err := syscall.Read(dev.fd, buf)
				if errors.Is(err, syscall.EAGAIN) {
					break
				}
				if errors.Is(err, syscall.EINTR) {
					continue
				}
				if err != nil {
					return fmt.Errorf("eventos del Aula: %w", err)
				}
				if n == 0 {
					return fmt.Errorf("el Aula dejó de enviar eventos")
				}
				for offset := 0; offset+eventSize <= n; offset += eventSize {
					e := buf[offset+stampSize : offset+eventSize]
					kind := binary.NativeEndian.Uint16(e[:2])
					code := binary.NativeEndian.Uint16(e[2:4])
					value := binary.NativeEndian.Uint32(e[4:8])
					if index := decodeAulaInputEvent(kind, code, value, &dev.scan); index != 0 {
						pressed(index)
					}
				}
			}
		}
	}
}

func aulaInputNodes(wireless bool) ([]string, error) {
	vendor, product := "0c45", "800a"
	if wireless {
		vendor, product = "05ac", "024f"
	}
	paths, err := filepath.Glob("/sys/class/input/event*")
	if err != nil {
		return nil, err
	}
	var nodes []string
	physical := ""
	for _, path := range paths {
		read := func(name string) string {
			data, _ := os.ReadFile(filepath.Join(path, "device", name))
			return strings.TrimSpace(string(data))
		}
		if !strings.EqualFold(read("id/vendor"), vendor) || !strings.EqualFold(read("id/product"), product) {
			continue
		}
		phys := read("phys")
		name := read("name")
		// Interface 0 is the standard keyboard. Some units expose an additional
		// keyboard collection on interface 1 for NKRO; ignore consumer/mouse nodes.
		if !strings.HasSuffix(phys, "/input0") && !(strings.HasSuffix(phys, "/input1") && strings.HasSuffix(name, " Keyboard")) {
			continue
		}
		prefix, _, _ := strings.Cut(phys, "/input")
		if physical != "" && prefix != physical {
			return nil, fmt.Errorf("hay más de un Aula conectado en este modo")
		}
		physical = prefix
		nodes = append(nodes, filepath.Join("/dev/input", filepath.Base(path)))
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no se encontró la interfaz de pulsaciones del Aula")
	}
	return nodes, nil
}

var lightIndexByHID = func() map[uint8]uint8 {
	result := make(map[uint8]uint8)
	for name, index := range KeyNameToIndex {
		if hid, ok := KeyNameToHID[name]; ok && hid != 0 {
			result[hid] = index
		}
	}
	return result
}()

// Linux EV_KEY codes, used when a device omits MSC_SCAN. These are stable
// input-event ABI values, and the key names reuse our physical LED mapping.
var linuxKeyNames = map[uint16]string{
	1: "esc", 2: "1", 3: "2", 4: "3", 5: "4", 6: "5", 7: "6", 8: "7", 9: "8", 10: "9", 11: "0", 12: "minus", 13: "equal", 14: "backspace", 15: "tab",
	16: "q", 17: "w", 18: "e", 19: "r", 20: "t", 21: "y", 22: "u", 23: "i", 24: "o", 25: "p", 26: "lbracket", 27: "rbracket", 28: "enter", 29: "lctrl",
	30: "a", 31: "s", 32: "d", 33: "f", 34: "g", 35: "h", 36: "j", 37: "k", 38: "l", 39: "semicolon", 40: "quote", 41: "grave", 42: "lshift", 43: "backslash",
	44: "z", 45: "x", 46: "c", 47: "v", 48: "b", 49: "n", 50: "m", 51: "comma", 52: "dot", 53: "slash", 54: "rshift", 55: "numstar", 56: "lalt", 57: "space", 58: "capslock",
	59: "f1", 60: "f2", 61: "f3", 62: "f4", 63: "f5", 64: "f6", 65: "f7", 66: "f8", 67: "f9", 68: "f10", 69: "numlock", 70: "scrolllock", 71: "num7", 72: "num8", 73: "num9", 74: "numminus", 75: "num4", 76: "num5", 77: "num6", 78: "numplus", 79: "num1", 80: "num2", 81: "num3", 82: "num0", 83: "numdot",
	87: "f11", 88: "f12", 96: "numenter", 97: "rctrl", 98: "numslash", 99: "printscreen", 100: "ralt", 102: "home", 103: "up", 104: "pageup", 105: "left", 106: "right", 107: "end", 108: "down", 109: "pagedown", 110: "insert", 111: "delete", 119: "pause", 125: "lwin", 126: "menu", 127: "menu", 139: "menu",
}

func decodeAulaInputEvent(kind, code uint16, value uint32, scan *uint32) uint8 {
	switch kind {
	case 0:
		*scan = 0 // EV_SYN
	case 4:
		if code == 4 {
			*scan = value
		} // EV_MSC / MSC_SCAN
	case 1: // EV_KEY
		usage := *scan
		*scan = 0
		if value != 1 {
			return 0
		} // ignore release and auto-repeat
		if usage>>16 == 7 {
			if index := lightIndexByHID[uint8(usage)]; index != 0 {
				return index
			}
		}
		return KeyNameToIndex[linuxKeyNames[code]]
	}
	return 0
}
