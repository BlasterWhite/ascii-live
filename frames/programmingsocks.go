package frames

import (
	"math"
	"strings"
	"time"
)

// Someone in a hoodie and striped thigh-high socks codes at their desk,
// swinging their legs under it. The code types itself out, the tests pass,
// hearts float up, and the loop starts over.

const (
	pgWidth  = 80
	pgHeight = 24
	pgFrames = 120

	pgTypeEnd = 70 // frame by which the code is fully typed
	pgPrompt  = 74
	pgOK      = 80
	pgPassed  = 84

	pgCX = 60 // character's centre column
)

var ProgrammingSocks = FrameType{
	GetFrame:  getProgrammingSocksFrame,
	GetLength: func() int { return pgFrames },
	GetSleep:  func() time.Duration { return 80 * time.Millisecond },
}

var pgCode = []string{
	"package main",
	"",
	`import "socks"`,
	"",
	"func main() {",
	`    socks.Put("thigh-high")`,
	"    for !compiles() {",
	"        focus++",
	"    }",
	"    ship() // uwu",
	"}",
}

var pgHead = []string{
	"     .~~~~~~~.*    ",
	"   .~~~~~~~~~~~.   ",
	"  (~~/~~~~~~~\\~~)  ",
	"  (~|  ?   ?  |~)  ",
	"  (~|  , w ,  |~)  ",
	"   \\~\\_______/~/   ",
	"  .-'`-.___.-'`-.  ",
}

var pgHeadPaint = []string{
	"     HhhhhhhhHk    ",
	"   HhhhhhhhhhhhH   ",
	"  HhhHhhhhhhhHhhH  ",
	"  HhHssesssessHhH  ",
	"  HhHssbsmsbssHhH  ",
	"   HhHsssssssHhH   ",
	"  ccccccCCCcccccc  ",
}

var (
	pgBorder  = psRGB(0.45, 0.45, 0.58)
	pgKeyword = psRGB(1, 0.55, 0.8)
	pgString  = psRGB(0.7, 0.95, 0.5)
	pgComment = psRGB(0.5, 0.5, 0.6)
	pgIdent   = psRGB(0.85, 0.88, 0.95)
	pgPunct   = psRGB(0.75, 0.65, 1)
	pgGreen   = psRGB(0.4, 1, 0.55)
	pgWood    = psRGB(0.65, 0.45, 0.3)
	pgWoodDk  = psRGB(0.45, 0.3, 0.2)
	pgMetal   = psRGB(0.7, 0.72, 0.78)
	pgFloor   = psRGB(0.35, 0.33, 0.4)

	pgColors = pgHighlight(pgCode)
)

// pgHighlight colours each character of the snippet like an editor would.
func pgHighlight(lines []string) [][]uint8 {
	keywords := map[string]bool{"package": true, "import": true, "func": true, "for": true}
	out := make([][]uint8, len(lines))
	for n, line := range lines {
		colors := make([]uint8, len(line))
		inString := false
		for i := 0; i < len(line); i++ {
			ch := line[i]
			switch {
			case !inString && strings.HasPrefix(line[i:], "//"):
				for ; i < len(line); i++ {
					colors[i] = pgComment
				}
			case ch == '"':
				colors[i] = pgString
				inString = !inString
			case inString:
				colors[i] = pgString
			case ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z':
				end := i
				for end < len(line) && (line[end] >= 'a' && line[end] <= 'z' || line[end] >= 'A' && line[end] <= 'Z') {
					end++
				}
				color := pgIdent
				if keywords[line[i:end]] {
					color = pgKeyword
				}
				for ; i < end; i++ {
					colors[i] = color
				}
				i--
			default:
				colors[i] = pgPunct
			}
		}
		out[n] = colors
	}
	return out
}

// pgEnvelope rises from 0 to 1 after the tests pass and falls back before the
// loop restarts, so the leg swing can grow without a jump at the seam.
func pgEnvelope(i int) float64 {
	switch {
	case i < pgPassed:
		return 0
	case i < pgPassed+6:
		return float64(i-pgPassed) / 6
	case i < pgFrames-8:
		return 1
	default:
		return float64(pgFrames-i) / 8
	}
}

func getProgrammingSocksFrame(i int) string {
	i = psWrap(i, pgFrames)
	theta := float64(i) * 2 * math.Pi / pgFrames
	happy := i >= pgPassed
	c := newPsCanvas(pgWidth, pgHeight)

	pgDrawTerminal(c, i)
	pgDrawDesk(c)
	pgDrawLegs(c, theta, pgEnvelope(i))

	blink := i == 20 || i == 21 || i == 52 || i == 53
	c.sprite(pgCX-9, 1, psFill(pgHead, psEyes(blink, happy)), pgHeadPaint, psPalette)
	pgDrawLaptop(c, i, happy)

	if happy {
		pgDrawHearts(c, i)
	}
	return c.String()
}

func pgDrawTerminal(c *psCanvas, i int) {
	const x0, y0, x1, y1 = 1, 1, 41, 20
	for x := x0; x <= x1; x++ {
		c.set(x, y0, '-', pgBorder)
		c.set(x, y1, '-', pgBorder)
	}
	for y := y0; y <= y1; y++ {
		c.set(x0, y, '|', pgBorder)
		c.set(x1, y, '|', pgBorder)
	}
	for _, p := range [][2]int{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		c.set(p[0], p[1], '+', pgBorder)
	}
	c.text(x0+2, y0, "[ ~/socks ]", pgKeyword)
	c.text(x0+14, y0, " vim main.go ", pgComment)

	total := 0
	for _, line := range pgCode {
		total += len(line)
	}
	typed := total
	if i < pgTypeEnd {
		typed = total * i / pgTypeEnd
	}

	cursorX, cursorY := 0, 0
	for n, line := range pgCode {
		y := y0 + 2 + n
		shown := len(line)
		if typed < shown {
			shown = typed
		}
		for k := 0; k < shown; k++ {
			c.set(x0+2+k, y, rune(line[k]), pgColors[n][k])
		}
		if typed <= len(line) && cursorY == 0 {
			cursorX, cursorY = x0+2+shown, y
		}
		typed -= shown
	}

	promptY := y0 + 2 + len(pgCode) + 1
	if i >= pgPrompt {
		c.text(x0+2, promptY, "$", pgGreen)
		c.text(x0+4, promptY, "go test ./...", pgIdent)
		cursorX, cursorY = x0+18, promptY
	}
	if i >= pgOK {
		c.text(x0+2, promptY+1, "ok   socks   0.42s", pgGreen)
		cursorX, cursorY = x0+2, promptY+2
	}
	if i >= pgPassed {
		banner := "* BUILD PASSED *  <3"
		color := pgGreen
		if (i/3)%2 == 0 {
			color = psHeart
		}
		c.text(x0+(x1-x0-len(banner))/2+1, promptY+3, banner, color)
		cursorY = 0
	}
	if cursorY != 0 && (i/3)%2 == 0 {
		c.set(cursorX, cursorY, '_', pgIdent)
	}
}

func pgDrawDesk(c *psCanvas) {
	for x := 44; x < pgWidth; x++ {
		c.set(x, 10, '=', pgWood)
		c.set(x, 20, '_', pgFloor)
	}
	for y := 11; y < 20; y++ {
		c.set(46, y, '|', pgWoodDk)
		c.set(77, y, '|', pgWoodDk)
	}
}

func pgDrawLaptop(c *psCanvas, i int, happy bool) {
	c.text(pgCX-6, 8, ".-----------.", pgMetal)
	c.text(pgCX-6, 9, "|           |", pgMetal)
	c.text(pgCX-2, 9, "</>", pgKeyword)

	// Sleeves, and hands that peck at the keyboard while typing.
	c.set(pgCX-8, 8, '/', psHoodie)
	c.set(pgCX+8, 8, '\\', psHoodie)
	left, right := 9, 9
	if !happy && i < pgPrompt {
		if i%2 == 0 {
			left = 8
		} else {
			right = 8
		}
	}
	c.set(pgCX-7, left, 'o', psSkin)
	c.set(pgCX+7, right, 'o', psSkin)
}

func pgDrawLegs(c *psCanvas, theta, excited float64) {
	c.text(pgCX-5, 11, "(_________)", psHoodieDk)

	// Seen from the front, the legs take turns swinging outwards (never
	// towards each other, so they cannot cross), and kick up when excited.
	for leg, base := range []int{pgCX - 3, pgCX + 2} {
		outward := -1.0
		if leg == 1 {
			outward = 1
		}
		beat := 0.5 + 0.5*math.Sin(8*theta+float64(leg)*math.Pi)
		swing := outward * (1 + 1.5*excited) * beat
		length := 6 - int(math.Round(2*excited*beat))
		x := base
		for k := 0; k < length; k++ {
			x = base + int(math.Round(swing*float64(k+1)/float64(length)))
			color := psSkin
			if k > 0 {
				color = psPink
				if k%2 == 0 {
					color = psWhite
				}
			}
			c.set(x, 12+k, '#', color)
			c.set(x+1, 12+k, '#', color)
		}
		if leg == 0 {
			c.text(x-1, 12+length, "(__", psPink)
		} else {
			c.text(x, 12+length, "__)", psPink)
		}
	}
}

func pgDrawHearts(c *psCanvas, i int) {
	starts := []int{pgPassed, pgPassed + 7, pgPassed + 14}
	columns := []int{pgCX - 12, pgCX + 10, pgCX + 14}
	for n, start := range starts {
		age := i - start
		if age < 0 || i >= pgFrames-6 {
			continue
		}
		y := 6 - age/3
		if y < 0 {
			continue
		}
		x := columns[n] + int(math.Round(math.Sin(float64(age)*0.6)))
		c.text(x, y, "<3", psHeart)
	}
}
