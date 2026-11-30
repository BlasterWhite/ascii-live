package frames

import (
	"math"
	"sort"
	"time"
)

// A pair of legs in striped thigh-high socks doing a can-can under a pleated
// skirt, with sparkles. The legs are drawn as thick jointed segments, so the
// stripes follow the bend of the knee.

const (
	skWidth  = 80
	skHeight = 24
	skFrames = 96
	skFloor  = 22
)

var Socks = FrameType{
	GetFrame:  getSocksFrame,
	GetLength: func() int { return skFrames },
	GetSleep:  func() time.Duration { return 70 * time.Millisecond },
}

var skSparkleColors = []uint8{psPink, psHair, psHoodie, psWhite, psClip}

type skPoint struct{ x, y float64 }

type skLeg struct {
	hip, knee, ankle, toe skPoint
	kick                  float64
}

func getSocksFrame(i int) string {
	i = psWrap(i, skFrames)
	theta := float64(i) * 2 * math.Pi / skFrames
	c := newPsCanvas(skWidth, skHeight)

	skDrawSparkles(c, theta)
	for x := 0; x < skWidth; x++ {
		c.set(x, skFloor, '=', psRGB(0.35, 0.3, 0.45))
	}

	// Each leg kicks twice per loop, alternating. Vertical units are doubled
	// because terminal cells are about twice as tall as they are wide.
	bob := 1.2 * (0.5 - 0.5*math.Cos(8*theta))
	legs := []skLeg{skPose(-1, 4*theta, bob), skPose(1, 4*theta+math.Pi, bob)}
	sort.Slice(legs, func(a, b int) bool { return legs[a].kick < legs[b].kick })
	for _, leg := range legs {
		skDrawLeg(c, leg)
	}
	skDrawSkirt(c, int(math.Round(bob/2)))

	caption := "programming socks equipped: +10 to coding"
	c.text((skWidth-len(caption))/2, skHeight-1, caption, psPink)
	return c.String()
}

func skPose(side, phase, bob float64) skLeg {
	kick := math.Pow(math.Max(0, math.Sin(phase)), 1.5)
	hip := skPoint{40 + side*5, 6 + bob}
	thigh := side * (0.1 + 0.9*kick)
	shin := thigh - side*1.3*math.Sin(math.Pi*kick)
	foot := shin + side*1.35

	knee := skPoint{hip.x + 17*math.Sin(thigh), hip.y + 17*math.Cos(thigh)}
	ankle := skPoint{knee.x + 17*math.Sin(shin), knee.y + 17*math.Cos(shin)}
	toe := skPoint{ankle.x + 4*math.Sin(foot), ankle.y + 4*math.Cos(foot)}
	return skLeg{hip, knee, ankle, toe, kick}
}

// skSegment returns the distance from p to the segment ab and how far along
// the segment the closest point lies, from 0 to 1.
func skSegment(p, a, b skPoint) (float64, float64) {
	dx, dy := b.x-a.x, b.y-a.y
	t := ((p.x-a.x)*dx + (p.y-a.y)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(p.x-(a.x+t*dx), p.y-(a.y+t*dy)), t
}

func skDrawLeg(c *psCanvas, leg skLeg) {
	parts := []struct {
		a, b        skPoint
		start, size float64
		rFrom, rTo  float64
	}{
		{leg.hip, leg.knee, 0, 17, 3.4, 2.7},
		{leg.knee, leg.ankle, 17, 17, 2.7, 2.0},
		{leg.ankle, leg.toe, 34, 4, 1.9, 1.5},
	}
	for y := 0; y < skFloor; y++ {
		for x := 0; x < skWidth; x++ {
			p := skPoint{float64(x) + 0.5, (float64(y) + 0.5) * 2}
			for _, part := range parts {
				d, t := skSegment(p, part.a, part.b)
				r := part.rFrom + (part.rTo-part.rFrom)*t
				if d > r {
					continue
				}
				along := part.start + t*part.size
				color := psSkin
				switch {
				case along >= 34:
					color = psPink
				case along >= 9:
					color = psPink
					if int((along-9)/2.8)%2 == 1 {
						color = psWhite
					}
				}
				ch := '#'
				if d > r*0.7 {
					ch = '+'
				}
				c.set(x, y, ch, color)
				break
			}
		}
	}
}

func skDrawSkirt(c *psCanvas, dy int) {
	for x := 28; x <= 52; x++ {
		c.set(x, dy, '=', psPink)
	}
	pleats := []rune{'/', '|', '\\'}
	for row := 1; row <= 3; row++ {
		for x := 28 - row*2; x <= 52+row*2; x++ {
			color := psNavy
			if (x/3)%2 == 0 {
				color = psRGB(0.3, 0.32, 0.6)
			}
			ch := pleats[psWrap(x+row, 3)]
			if row == 3 {
				ch = '_'
				color = psPink
			}
			c.set(x, row+dy, ch, color)
		}
	}
}

func skDrawSparkles(c *psCanvas, theta float64) {
	for y := 0; y < skFloor; y++ {
		for x := 0; x < skWidth; x++ {
			h := psHash(x, y)
			if h >= 0.025 {
				continue
			}
			speed := float64(1 + int(h*10000)%3)
			tw := 0.5 + 0.5*math.Sin(theta*speed+h*900)
			color := skSparkleColors[int(h*100000)%len(skSparkleColors)]
			switch {
			case tw > 0.8:
				c.set(x, y, '*', color)
			case tw > 0.45:
				c.set(x, y, '+', color)
			case tw > 0.2:
				c.set(x, y, '.', color)
			}
		}
	}
}
