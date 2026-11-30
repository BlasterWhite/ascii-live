package frames

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// A lighthouse at night. The lamp turns a full circle per loop: the beam
// sweeps long across the sky when it points sideways, shortens into a glare
// as it swings towards the viewer, and shimmers on the waves below.

const (
	lhWidth   = 80
	lhHeight  = 24
	lhFrames  = 96
	lhHorizon = 17
	lhLampX   = 58
	lhLampY   = 4
)

var Lighthouse = FrameType{
	GetFrame:  getLighthouseFrame,
	GetLength: func() int { return lhFrames },
	GetSleep:  func() time.Duration { return 70 * time.Millisecond },
}

var lhShades = []byte(" .:-=+*#%@")

type lhCell struct {
	ch    byte
	color uint8
}

func getLighthouseFrame(i int) string {
	i %= lhFrames
	if i < 0 {
		i += lhFrames
	}
	// Every periodic term below uses a whole multiple of theta, so the last
	// frame flows straight back into the first.
	theta := float64(i) * 2 * math.Pi / lhFrames

	var grid [lhHeight][lhWidth]lhCell
	for y := 0; y < lhHeight; y++ {
		for x := 0; x < lhWidth; x++ {
			if y < lhHorizon {
				grid[y][x] = lhSky(x, y, theta)
			} else {
				grid[y][x] = lhSea(x, y, theta)
			}
		}
	}
	lhDrawRock(&grid)
	lhDrawTower(&grid, theta)

	var b strings.Builder
	b.Grow(lhWidth * lhHeight * 12)
	last := -1
	for y := 0; y < lhHeight; y++ {
		for x := 0; x < lhWidth; x++ {
			c := grid[y][x]
			if c.ch != ' ' && int(c.color) != last {
				b.WriteString("\033[38;5;")
				b.WriteString(strconv.Itoa(int(c.color)))
				b.WriteByte('m')
				last = int(c.color)
			}
			b.WriteByte(c.ch)
		}
		if y < lhHeight-1 {
			b.WriteByte('\n')
		}
	}
	b.WriteString("\033[0m")
	return b.String()
}

// facing is 1 when the lamp points straight at the viewer, 0 when it points
// sideways or away.
func lhFacing(theta float64) float64 {
	return math.Max(0, -math.Sin(theta))
}

// lhBeam returns how lit a cell is by the rotating beam and the lamp's glare.
func lhBeam(x, y int, theta float64) float64 {
	dx := float64(x - lhLampX)
	dy := float64(y-lhLampY) * 2.1 // terminal cells are about twice as tall as wide
	dist := math.Hypot(dx, dy)

	reach := math.Cos(theta)
	facing := lhFacing(theta)

	beam := 0.0
	length := 95*math.Abs(reach) + 4
	if dist < length && dist > 0 {
		dir := 0.0
		if reach < 0 {
			dir = math.Pi
		}
		diff := math.Abs(math.Atan2(dy, dx) - dir)
		if diff > math.Pi {
			diff = 2*math.Pi - diff
		}
		spread := 0.1 + 0.22*(1-math.Abs(reach))
		strength := 0.55 + 0.45*facing
		beam = strength * math.Exp(-(diff*diff)/(spread*spread)) * math.Pow(1-dist/length, 0.6)
	}

	radius := 1.2 + 4.5*facing*facing
	glare := facing * facing * math.Exp(-(dist*dist)/(radius*radius))

	return math.Max(beam, glare)
}

func lhSky(x, y int, theta float64) lhCell {
	if light := lhBeam(x, y, theta); light > 0.07 {
		shade := int(light * float64(len(lhShades)-1) * 1.15)
		if shade < 1 {
			shade = 1
		}
		if shade >= len(lhShades) {
			shade = len(lhShades) - 1
		}
		v := 0.35 + 0.65*math.Min(1, light*1.2)
		return lhCell{lhShades[shade], lhRGB(v, v*0.93, v*0.62)}
	}

	if y < lhHorizon-2 {
		h := lhHash(x, y)
		if h < 0.035 {
			speed := float64(1 + int(h*1000)%3)
			tw := 0.5 + 0.5*math.Sin(theta*speed+h*700)
			switch {
			case tw > 0.85:
				return lhCell{'*', lhRGB(0.85, 0.85, 0.95)}
			case tw > 0.3:
				return lhCell{'.', lhRGB(0.6, 0.6, 0.75)}
			default:
				return lhCell{'.', lhRGB(0.3, 0.3, 0.42)}
			}
		}
	}
	return lhCell{' ', 16}
}

func lhSea(x, y int, theta float64) lhCell {
	depth := float64(y-lhHorizon) / float64(lhHeight-lhHorizon)
	fx := float64(x)
	wave := math.Sin(fx*0.31-2*theta+float64(y)*1.7) + 0.6*math.Sin(fx*0.83+3*theta-float64(y)*0.9)

	ch := byte(' ')
	switch {
	case wave > 1.0:
		ch = '~'
	case wave > 0.2:
		ch = '-'
	case wave > -0.6:
		ch = '.'
	}

	// The lamp's reflection: a wobbling column under the tower that flares
	// when the lamp faces the viewer.
	facing := lhFacing(theta)
	wobble := 1.6 * math.Sin(float64(y)*1.9+2*theta)
	width := 0.8 + depth*3 + facing*3
	if math.Abs(fx-lhLampX-wobble) < width && wave > -0.2 {
		v := 0.45 + 0.55*facing
		return lhCell{'~', lhRGB(v, v*0.88, v*0.5)}
	}

	// The beam catches wave crests on the side it points to.
	reach := math.Cos(theta)
	side := fx - lhLampX
	if wave > 0.7 && side*reach > 0 && math.Abs(side) < 80*math.Abs(reach) {
		glint := math.Abs(reach) * (1 - math.Abs(side)/(80*math.Abs(reach)+1))
		if glint > 0.2 {
			v := 0.3 + 0.5*glint
			return lhCell{'~', lhRGB(v, v*0.9, v*0.6)}
		}
	}

	if ch == ' ' {
		return lhCell{' ', 16}
	}
	v := 0.35 + 0.35*depth + 0.12*wave
	return lhCell{ch, lhRGB(v*0.25, v*0.45, v)}
}

func lhDrawRock(grid *[lhHeight][lhWidth]lhCell) {
	rows := []struct{ y, from, to int }{
		{15, 53, 63},
		{16, 51, 66},
		{17, 48, 69},
		{18, 50, 67},
	}
	rock := []byte("@%#&8")
	for _, r := range rows {
		for x := r.from; x <= r.to; x++ {
			h := lhHash(x, r.y)
			v := 0.25 + 0.2*h
			grid[r.y][x] = lhCell{rock[int(h*100)%len(rock)], lhRGB(v, v*0.92, v*0.85)}
		}
	}
}

func lhDrawTower(grid *[lhHeight][lhWidth]lhCell, theta float64) {
	put := func(x, y int, ch byte, color uint8) { grid[y][x] = lhCell{ch, color} }
	iron := lhRGB(0.45, 0.45, 0.5)

	put(lhLampX, 1, '|', iron)
	put(lhLampX-1, 2, '/', iron)
	put(lhLampX, 2, '^', iron)
	put(lhLampX+1, 2, '\\', iron)
	for x, ch := range []byte("/___\\") {
		put(lhLampX-2+x, 3, ch, iron)
	}

	// Lantern room: brighter as the lamp turns towards the viewer.
	v := 0.55 + 0.45*lhFacing(theta)
	lamp := lhRGB(v, v*0.92, v*0.45)
	put(lhLampX-2, lhLampY, '|', iron)
	put(lhLampX-1, lhLampY, '[', lamp)
	put(lhLampX, lhLampY, '@', lamp)
	put(lhLampX+1, lhLampY, ']', lamp)
	put(lhLampX+2, lhLampY, '|', iron)
	for x := lhLampX - 3; x <= lhLampX+3; x++ {
		put(x, 5, '=', iron)
	}

	red, white := lhRGB(0.75, 0.15, 0.12), lhRGB(0.85, 0.85, 0.82)
	redDark, whiteDark := lhRGB(0.45, 0.08, 0.07), lhRGB(0.5, 0.5, 0.5)
	for y := 6; y <= 15; y++ {
		half := 1.6 + float64(y-6)*0.22
		left := int(math.Round(lhLampX - half))
		right := int(math.Round(lhLampX + half))
		striped := ((y-6)/2)%2 == 0
		for x := left; x <= right; x++ {
			switch {
			case x == left:
				put(x, y, '/', iron)
			case x == right:
				put(x, y, '\\', iron)
			case (y == 8 || y == 12) && x == lhLampX:
				put(x, y, 'o', lhRGB(0.8*v, 0.7*v, 0.3*v))
			default:
				// The side away from the moonless sky reads darker.
				shadow := x > lhLampX
				switch {
				case striped && shadow:
					put(x, y, '#', redDark)
				case striped:
					put(x, y, '#', red)
				case shadow:
					put(x, y, ':', whiteDark)
				default:
					put(x, y, ':', white)
				}
			}
		}
	}
	for x := lhLampX - 4; x <= lhLampX+4; x++ {
		put(x, 16, '_', iron)
	}
}

func lhHash(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h%10000) / 10000
}

// lhRGB maps a colour with components in [0, 1] onto the xterm 6x6x6 cube.
func lhRGB(r, g, b float64) uint8 {
	level := func(c float64) int {
		c = math.Max(0, math.Min(1, c))
		return int(math.Round(c * 5))
	}
	return uint8(16 + 36*level(r) + 6*level(g) + level(b))
}
