package frames

import (
	"math"
	"strconv"
	"strings"
)

// Small drawing kit shared by the programming-socks, socks and uwu
// animations: a grid of coloured cells, sprites with a per-character colour
// map, and output in xterm 256 colours.

type psCell struct {
	ch    rune
	color uint8
}

type psCanvas struct {
	w, h  int
	cells [][]psCell
}

func newPsCanvas(w, h int) *psCanvas {
	c := &psCanvas{w: w, h: h, cells: make([][]psCell, h)}
	for y := range c.cells {
		c.cells[y] = make([]psCell, w)
		for x := range c.cells[y] {
			c.cells[y][x] = psCell{' ', 16}
		}
	}
	return c
}

func (c *psCanvas) set(x, y int, ch rune, color uint8) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y][x] = psCell{ch, color}
}

func (c *psCanvas) text(x, y int, s string, color uint8) {
	for i, ch := range []rune(s) {
		c.set(x+i, y, ch, color)
	}
}

// sprite draws art at (x, y). paint has the same shape as art and gives each
// character a palette key; a cell whose art and paint are both blank is
// transparent, so a blank in art with a key in paint is an opaque space.
func (c *psCanvas) sprite(x, y int, art, paint []string, palette map[byte]uint8) {
	for row, line := range art {
		keys := ""
		if row < len(paint) {
			keys = paint[row]
		}
		for col := 0; col < len(line) || col < len(keys); col++ {
			ch := byte(' ')
			if col < len(line) {
				ch = line[col]
			}
			key := byte(' ')
			if col < len(keys) {
				key = keys[col]
			}
			if ch == ' ' && key == ' ' {
				continue
			}
			color, ok := palette[key]
			if !ok {
				color = palette['*']
			}
			c.set(x+col, y+row, rune(ch), color)
		}
	}
}

func (c *psCanvas) String() string {
	var b strings.Builder
	b.Grow(c.w * c.h * 10)
	last := -1
	for y, row := range c.cells {
		for _, cell := range row {
			if cell.ch != ' ' && int(cell.color) != last {
				b.WriteString("\033[38;5;")
				b.WriteString(strconv.Itoa(int(cell.color)))
				b.WriteByte('m')
				last = int(cell.color)
			}
			b.WriteRune(cell.ch)
		}
		if y < c.h-1 {
			b.WriteByte('\n')
		}
	}
	b.WriteString("\033[0m")
	return b.String()
}

// psRGB maps a colour with components in [0, 1] onto the xterm 6x6x6 cube.
func psRGB(r, g, b float64) uint8 {
	level := func(v float64) int {
		v = math.Max(0, math.Min(1, v))
		return int(math.Round(v * 5))
	}
	return uint8(16 + 36*level(r) + 6*level(g) + level(b))
}

func psHash(x, y int) float64 {
	h := uint32(x)*2246822519 + uint32(y)*3266489917
	h = (h ^ (h >> 15)) * 668265263
	h ^= h >> 13
	return float64(h%10000) / 10000
}

func psWrap(i, n int) int {
	i %= n
	if i < 0 {
		i += n
	}
	return i
}

// The character shared by programming-socks and uwu, and the sock colours.
var (
	psHair     = psRGB(0.78, 0.62, 1)
	psHairDark = psRGB(0.55, 0.4, 0.85)
	psSkin     = psRGB(1, 0.86, 0.76)
	psEye      = psRGB(0.35, 0.3, 0.7)
	psBlush    = psRGB(1, 0.5, 0.65)
	psMouth    = psRGB(0.75, 0.35, 0.4)
	psHoodie   = psRGB(0.55, 0.78, 1)
	psHoodieDk = psRGB(0.4, 0.6, 0.85)
	psClip     = psRGB(1, 0.92, 0.4)
	psPink     = psRGB(1, 0.6, 0.82)
	psWhite    = psRGB(1, 1, 1)
	psNavy     = psRGB(0.2, 0.22, 0.45)
	psHeart    = psRGB(1, 0.42, 0.62)

	psPalette = map[byte]uint8{
		'h': psHair,
		'H': psHairDark,
		's': psSkin,
		'e': psEye,
		'b': psBlush,
		'm': psMouth,
		'c': psHoodie,
		'C': psHoodieDk,
		'k': psClip,
		'p': psPink,
		'w': psWhite,
		'n': psNavy,
		'*': psWhite,
	}
)

// psEyes returns the eye glyph for a mood: open, blinking or happy.
func psEyes(blink, happy bool) byte {
	switch {
	case happy:
		return '^'
	case blink:
		return '-'
	default:
		return 'o'
	}
}

// psFill replaces every '?' in the lines with ch.
func psFill(lines []string, ch byte) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.ReplaceAll(l, "?", string(ch))
	}
	return out
}
