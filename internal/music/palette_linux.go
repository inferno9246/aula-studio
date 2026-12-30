//go:build linux

package music

import (
	"image/color"
	"math"
	"time"

	"github.com/inferno9246/aula-studio/internal/keylayout"
	"github.com/inferno9246/aula-studio/pkg/aula"
)

var foregroundNames = [...]string{
	"Verde, amarillo y rojo", "Arcoíris", "Arcoíris invertido", "Degradado",
	"Ciclo de espectro", "Blanco", "Rojo",
}

var backgroundNames = [...]string{
	"Sin fondo", "Verde, amarillo y rojo", "Arcoíris", "Arcoíris invertido",
	"Degradado", "Ciclo de espectro", "Blanco", "Rojo", "Naranja", "Amarillo", "Azul", "Verde", "Verde menta",
}

func ForegroundNames() []string { return foregroundNames[:] }
func BackgroundNames() []string { return backgroundNames[:] }

func bandColumn(key keylayout.Key) int {
	return max(0, min(musicColumns-1, int(float64(key.Rect.X+key.Rect.W/2-25)/36)))
}

// BandLevels projects the brightness of an RGB composition into the receiver's
// 21 height values. Hue and individual row positions cannot be transmitted.
func BandLevels(keys []keylayout.Key, colors []aula.KeyColor) [musicColumns]byte {
	var byIndex [256]int
	for _, key := range colors {
		// Preserve hue-only movement instead of collapsing all saturated colors
		// to 255. White and red retain the full range of five steps.
		r, g, b := int(key.R), int(key.G), int(key.B)
		byIndex[key.LightIndex] = max(r, (4*g+r)/5, (3*b+g+r)/5)
	}
	var sums, peaks, counts [musicColumns]int
	for _, key := range keys {
		if key.LightIndex == 0 {
			continue
		}
		column := bandColumn(key)
		sums[column] += byIndex[key.LightIndex]
		peaks[column] = max(peaks[column], byIndex[key.LightIndex])
		counts[column]++
	}
	var levels [musicColumns]byte
	for i, count := range counts {
		if count > 0 {
			// Retain sparse highlights (comets, isolated presses and rain)
			// while keeping the average useful for soft background gradients.
			value := .6*float64(peaks[i]) + .4*float64(sums[i])/float64(count)
			levels[i] = byte(math.Round(5 * value / 255))
		}
	}
	return levels
}

func KeyFrame(keys []keylayout.Key, cfg Config, levels [musicColumns]byte, elapsed time.Duration) []aula.KeyColor {
	colors := make([]aula.KeyColor, 0, len(keys))
	for _, key := range keys {
		if key.LightIndex == 0 {
			continue
		}
		column := bandColumn(key)
		row := max(0, min(4, int(math.Round(float64(key.Rect.Y-52)/38))))
		height := int(min(5, levels[column]))
		position := float64(column) / (musicColumns - 1)
		col := palette(cfg.Back, position, row, elapsed)
		baseline := .25 * float64(cfg.Bright) / 100
		col = scale(col, baseline)
		if height >= 5-row {
			col = scale(palette(cfg.Fore, position, row, elapsed), .60+float64(row)*.08)
		}
		colors = append(colors, aula.KeyColor{LightIndex: key.LightIndex, R: col.R, G: col.G, B: col.B})
	}
	return colors
}

func palette(style int, position float64, row int, elapsed time.Duration) color.NRGBA {
	switch style {
	case 1:
		return [...]color.NRGBA{
			{R: 245, G: 77, B: 58}, {R: 237, G: 133, B: 53}, {R: 228, G: 197, B: 63},
			{R: 124, G: 219, B: 89}, {R: 68, G: 219, B: 126},
		}[row]
	case 2:
		return spectrum(position * .85)
	case 3:
		return spectrum((1 - position) * .85)
	case 4:
		return color.NRGBA{R: byte(41 + 173*position), G: byte(177 - 83*position), B: 245}
	case 5:
		return spectrum(elapsed.Seconds() / 10)
	case 6:
		return color.NRGBA{R: 215, G: 226, B: 244}
	case 7:
		return color.NRGBA{R: 239, G: 71, B: 81}
	case 8:
		return color.NRGBA{R: 255, G: 134, B: 54}
	case 9:
		return color.NRGBA{R: 250, G: 221, B: 75}
	case 10:
		return color.NRGBA{R: 65, G: 140, B: 255}
	case 11:
		return color.NRGBA{R: 75, G: 219, B: 94}
	case 12:
		return color.NRGBA{R: 60, G: 223, B: 151}
	default:
		return color.NRGBA{}
	}
}

func scale(c color.NRGBA, level float64) color.NRGBA {
	return color.NRGBA{R: byte(float64(c.R) * level), G: byte(float64(c.G) * level), B: byte(float64(c.B) * level), A: 255}
}

func spectrum(value float64) color.NRGBA {
	hue := (value - math.Floor(value)) * 6
	channel := func(offset float64) byte {
		return byte(240 * max(0, min(1, math.Abs(math.Mod(hue+offset, 6)-3)-1)))
	}
	return color.NRGBA{R: channel(0), G: channel(4), B: channel(2), A: 255}
}
