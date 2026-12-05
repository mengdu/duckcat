package result

import (
	"hash/fnv"
	"math"

	"github.com/egoist/mygo/ui"
)

var badgePalette = [...]ui.Color{
	ui.Hex("#2563eb"), ui.Hex("#059669"), ui.Hex("#9333ea"), ui.Hex("#b45309"),
	ui.Hex("#db2777"), ui.Hex("#0891b2"), ui.Hex("#dc2626"), ui.Hex("#4f46e5"),
	ui.Hex("#4d7c0f"), ui.Hex("#0f766e"), ui.Hex("#c2410c"), ui.Hex("#a21caf"),
	ui.Hex("#475569"), ui.Hex("#7c5e10"), ui.Hex("#9f3b5f"), ui.Hex("#436c93"),
}

// Reserve the palette for the first distinct values encountered in a column.
// Further values use deterministic generated colors, keeping memory bounded
// even for ID columns with millions of distinct values.
type badgeColors struct {
	values map[string]int
	used   [len(badgePalette)]bool
}

func (s *State) badgeColor(col int, text string, dark bool) ui.Color {
	if s.badgeColors == nil {
		s.badgeColors = make(map[int]*badgeColors)
	}
	colors := s.badgeColors[col]
	if colors == nil {
		colors = &badgeColors{values: make(map[string]int)}
		s.badgeColors[col] = colors
	}
	color := colors.color(text)
	if dark {
		color = color.Mix(ui.Hex("#ffffff"), 0.35)
	}
	return color
}

func (colors *badgeColors) color(text string) ui.Color {
	if index, ok := colors.values[text]; ok {
		return badgePalette[index]
	}
	value := badgeHash(text)
	if len(colors.values) == len(badgePalette) {
		return generatedBadgeColor(value)
	}
	preferred := int(value % uint32(len(badgePalette)))
	index := preferred
	if colors.used[index] {
		// Maximize the distance to the nearest assigned color; begin at the
		// hash position so ties have a stable, value-dependent result.
		best := float64(-1)
		for offset := range len(badgePalette) {
			candidate := (preferred + offset) % len(badgePalette)
			if colors.used[candidate] {
				continue
			}
			nearest := math.Inf(1)
			for assigned, used := range colors.used {
				if used {
					nearest = min(nearest, badgeColorDistance(badgePalette[candidate], badgePalette[assigned]))
				}
			}
			if nearest > best {
				best, index = nearest, candidate
			}
		}
	}
	colors.used[index] = true
	colors.values[text] = index
	return badgePalette[index]
}

func badgeHash(text string) uint32 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(text))
	// Spread similar identifiers across hues instead of relying on FNV's
	// low bits, which can cluster values differing only in the last digit.
	value := hash.Sum32()
	value ^= value >> 16
	value *= 0x85ebca6b
	value ^= value >> 13
	value *= 0xc2b2ae35
	return value ^ (value >> 16)
}

func badgeColorDistance(a, b ui.Color) float64 {
	r, g, bv := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return 2*r*r + 4*g*g + 3*bv*bv
}

func generatedBadgeColor(hash uint32) ui.Color {
	hue := float64(hash) / 4294967296 * 6
	saturation := 0.6 + float64((hash>>8)&255)/255*0.2
	value := 0.55 + float64((hash>>16)&255)/255*0.15
	chroma := value * saturation
	x := chroma * (1 - math.Abs(math.Mod(hue, 2)-1))
	var r, g, b float64
	switch int(hue) {
	case 0:
		r, g = chroma, x
	case 1:
		r, g = x, chroma
	case 2:
		g, b = chroma, x
	case 3:
		g, b = x, chroma
	case 4:
		r, b = x, chroma
	case 5:
		r, b = chroma, x
	}
	m := value - chroma
	r, g, b = (r+m)*255, (g+m)*255, (b+m)*255
	// Keep light-theme text legible for bright yellow and green hues.
	brightness := 0.2126*r + 0.7152*g + 0.0722*b
	if brightness > 120 {
		scale := 120 / brightness
		r, g, b = r*scale, g*scale, b*scale
	}
	return ui.RGB(uint8(math.Round(r)), uint8(math.Round(g)), uint8(math.Round(b)))
}
