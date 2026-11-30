package frames

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// "UWU" as solid 3D letters spinning in place. Each letter is extruded from a
// small bitmap into cubes; their visible faces are sampled into points that
// are rotated, projected with perspective, depth-sorted with a z-buffer and
// shaded by a fixed light, donut.c style.

const (
	uwWidth  = 80
	uwHeight = 24
	uwFrames = 90
	uwDepth  = 1.2 // half the extrusion depth, in glyph cells
	uwStep   = 0.25
	uwDist   = 60.0
	uwScale  = 150.0
)

var Uwu = FrameType{
	GetFrame:  getUwuFrame,
	GetLength: func() int { return uwFrames },
	GetSleep:  func() time.Duration { return 50 * time.Millisecond },
}

var uwGlyphs = []string{
	"##...##  ##.....##  ##...##",
	"##...##  ##.....##  ##...##",
	"##...##  ##..#..##  ##...##",
	"##...##  ##.###.##  ##...##",
	"##...##  #########  ##...##",
	"#######  .###.###.  #######",
	".#####.  ..#...#..  .#####.",
}

var uwLuminance = []byte(".,-~:;=!*#$@")

type uwPoint struct {
	x, y, z    float64
	nx, ny, nz float64
	hue        float64
}

var uwPoints = uwBuildPoints()

func uwFilled(gx, gy int) bool {
	if gy < 0 || gy >= len(uwGlyphs) || gx < 0 || gx >= len(uwGlyphs[gy]) {
		return false
	}
	return uwGlyphs[gy][gx] == '#'
}

// uwBuildPoints samples every face of the extruded letters that is not buried
// against a neighbouring cube, centred on the origin.
func uwBuildPoints() []uwPoint {
	cols := float64(len(uwGlyphs[0]))
	cx, cy := cols/2, float64(len(uwGlyphs))/2
	var pts []uwPoint

	add := func(x, y, z, nx, ny, nz float64) {
		pts = append(pts, uwPoint{x - cx, y - cy, z, nx, ny, nz, x / cols})
	}
	span := func(from, to float64, f func(float64)) {
		for v := from + uwStep/2; v < to; v += uwStep {
			f(v)
		}
	}

	for gy := range uwGlyphs {
		for gx := range uwGlyphs[gy] {
			if !uwFilled(gx, gy) {
				continue
			}
			x0, y0 := float64(gx), float64(gy)
			span(x0, x0+1, func(x float64) {
				span(y0, y0+1, func(y float64) {
					add(x, y, -uwDepth, 0, 0, -1)
					add(x, y, uwDepth, 0, 0, 1)
				})
			})
			span(-uwDepth, uwDepth, func(z float64) {
				span(y0, y0+1, func(y float64) {
					if !uwFilled(gx-1, gy) {
						add(x0, y, z, -1, 0, 0)
					}
					if !uwFilled(gx+1, gy) {
						add(x0+1, y, z, 1, 0, 0)
					}
				})
				span(x0, x0+1, func(x float64) {
					if !uwFilled(gx, gy-1) {
						add(x, y0, z, 0, -1, 0)
					}
					if !uwFilled(gx, gy+1) {
						add(x, y0+1, z, 0, 1, 0)
					}
				})
			})
		}
	}
	return pts
}

func getUwuFrame(i int) string {
	i %= uwFrames
	if i < 0 {
		i += uwFrames
	}
	theta := float64(i) * 2 * math.Pi / uwFrames

	// A full turn per loop with a gentle nod; both are periodic in theta.
	spin := theta
	tilt := 0.15 * math.Sin(2*theta)
	cs, ss := math.Cos(spin), math.Sin(spin)
	ct, st := math.Cos(tilt), math.Sin(tilt)

	lx, ly, lz := -0.45, -0.55, -0.7
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	var depth [uwHeight][uwWidth]float64
	var chars [uwHeight][uwWidth]byte
	var colors [uwHeight][uwWidth]uint8

	for _, p := range uwPoints {
		// Normal first: faces turned away from the viewer are skipped.
		nx := p.nx*cs + p.nz*ss
		nz1 := -p.nx*ss + p.nz*cs
		ny := p.ny*ct - nz1*st
		nz := p.ny*st + nz1*ct
		if nz > 0.05 {
			continue
		}

		x := p.x*cs + p.z*ss
		z1 := -p.x*ss + p.z*cs
		y := p.y*ct - z1*st
		z := p.y*st + z1*ct + uwDist

		ooz := 1 / z
		sx := int(uwWidth/2 + uwScale*x*ooz)
		sy := int(uwHeight/2 + uwScale*0.5*y*ooz)
		if sx < 0 || sx >= uwWidth || sy < 0 || sy >= uwHeight || ooz <= depth[sy][sx] {
			continue
		}
		depth[sy][sx] = ooz

		lum := math.Max(0, nx*lx+ny*ly+nz*lz)
		chars[sy][sx] = uwLuminance[int(lum*float64(len(uwLuminance)-1)+0.5)]
		colors[sy][sx] = uwColor(p.hue-theta/(2*math.Pi), 0.3+0.7*lum)
	}

	var b strings.Builder
	b.Grow(uwWidth * uwHeight * 10)
	last := -1
	for y := 0; y < uwHeight; y++ {
		for x := 0; x < uwWidth; x++ {
			ch := chars[y][x]
			if ch == 0 {
				b.WriteByte(' ')
				continue
			}
			if int(colors[y][x]) != last {
				b.WriteString("\033[38;5;")
				b.WriteString(strconv.Itoa(int(colors[y][x])))
				b.WriteByte('m')
				last = int(colors[y][x])
			}
			b.WriteByte(ch)
		}
		if y < uwHeight-1 {
			b.WriteByte('\n')
		}
	}
	b.WriteString("\033[0m")
	return b.String()
}

// uwColor walks a pastel pink -> lavender -> sky blue -> pink loop, scaled by
// brightness, onto the xterm 6x6x6 cube.
func uwColor(t, v float64) uint8 {
	stops := [][3]float64{{1, 0.45, 0.75}, {0.75, 0.55, 1}, {0.45, 0.8, 1}, {1, 0.45, 0.75}}
	t -= math.Floor(t)
	seg := t * float64(len(stops)-1)
	k := int(seg)
	f := seg - float64(k)
	level := func(c int) int {
		val := (stops[k][c]*(1-f) + stops[k+1][c]*f) * v
		return int(math.Round(math.Max(0, math.Min(1, val)) * 5))
	}
	return uint8(16 + 36*level(0) + 6*level(1) + level(2))
}
