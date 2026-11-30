package frames

import (
	"math"
	"strings"
	"time"
)

// The programming-socks character up close, waving hello in front of a
// softly waving pastel flag while hearts drift up and a speech bubble cycles
// through greetings.

const (
	uwWidth  = 80
	uwHeight = 24
	uwFrames = 96
	uwX      = 27 // head sprite origin
	uwY      = 6
)

var Uwu = FrameType{
	GetFrame:  getUwuFrame,
	GetLength: func() int { return uwFrames },
	GetSleep:  func() time.Duration { return 80 * time.Millisecond },
}

func uwRow(parts ...string) string { return strings.Join(parts, "") }

var (
	uwSp = func(n int) string { return strings.Repeat(" ", n) }
	uwRp = strings.Repeat

	uwArt = []string{
		uwRow(uwSp(8), ".-", uwRp("~", 9), "-.*", uwSp(5)),
		uwRow(uwSp(6), ".", uwRp("~", 15), ".", uwSp(4)),
		uwRow(uwSp(5), "/~~~/", uwRp("~", 9), "\\~~~\\", uwSp(3)),
		uwRow(uwSp(4), "|~~~/", uwSp(11), "\\~~~|", uwSp(2)),
		uwRow(uwSp(4), "|~~|", "   ?     ?   ", "|~~|", uwSp(2)),
		uwRow(uwSp(4), "|~~|", "  ,,  w  ,,  ", "|~~|", uwSp(2)),
		uwRow(uwSp(5), "\\~~\\", uwSp(11), "/~~/", uwSp(3)),
		uwRow(uwSp(6), "'~~'", "-._____.-", "'~~'", uwSp(4)),
		uwRow(uwSp(11), "|", uwSp(5), "|", uwSp(9)),
		uwRow(uwSp(6), ".-'`-.", uwSp(5), ".-`'-.", uwSp(4)),
		uwRow(uwSp(5), "/", uwSp(5), "`-._.-'", uwSp(5), "\\", uwSp(3)),
		uwRow(uwSp(4), "|", uwSp(7), "|   |", uwSp(7), "|", uwSp(2)),
	}
	uwPaint = []string{
		uwRow(uwSp(8), "HH", uwRp("h", 9), "HHk", uwSp(5)),
		uwRow(uwSp(6), "H", uwRp("h", 15), "H", uwSp(4)),
		uwRow(uwSp(5), "HhhhH", uwRp("h", 9), "HhhhH", uwSp(3)),
		uwRow(uwSp(4), "HhhhH", uwRp("s", 11), "HhhhH", uwSp(2)),
		uwRow(uwSp(4), "HhhH", "sssesssssesss", "HhhH", uwSp(2)),
		uwRow(uwSp(4), "HhhH", "ssbbssmssbbss", "HhhH", uwSp(2)),
		uwRow(uwSp(5), "HhhH", uwRp("s", 11), "HhhH", uwSp(3)),
		uwRow(uwSp(6), "HhhH", uwRp("s", 9), "HhhH", uwSp(4)),
		uwRow(uwSp(11), "sssssss", uwSp(9)),
		uwRow(uwSp(6), "cccccc", "sssss", "cccccc", uwSp(4)),
		uwRow(uwSp(5), "cccccc", "CCCCCCC", "cccccc", uwSp(3)),
		uwRow(uwSp(4), "cccccccc", "wcccw", "cccccccc", uwSp(2)),
	}
	uwBody      = uwRow(uwSp(4), "|", uwSp(19), "|", uwSp(2))
	uwBodyPaint = uwRow(uwSp(4), uwRp("c", 21), uwSp(2))

	uwGreetings = []string{"hiii!", " uwu ", " owo "}

	uwFlag = []uint8{
		psRGB(0.3, 0.5, 0.7),
		psRGB(0.7, 0.42, 0.55),
		psRGB(0.62, 0.62, 0.66),
		psRGB(0.7, 0.42, 0.55),
		psRGB(0.3, 0.5, 0.7),
	}
)

func getUwuFrame(i int) string {
	i = psWrap(i, uwFrames)
	theta := float64(i) * 2 * math.Pi / uwFrames
	c := newPsCanvas(uwWidth, uwHeight)

	uwDrawFlag(c, theta)
	uwDrawHearts(c, i)

	greeting := (i * len(uwGreetings)) / uwFrames
	blink := i == 22 || i == 23 || i == 74 || i == 75
	art := psFill(uwArt, psEyes(blink, greeting == 1))
	c.sprite(uwX, uwY, art, uwPaint, psPalette)
	for y := uwY + len(uwArt); y < uwHeight; y++ {
		c.sprite(uwX, y, []string{uwBody}, []string{uwBodyPaint}, psPalette)
	}

	uwDrawArm(c, i)
	uwDrawBubble(c, uwGreetings[greeting])
	return c.String()
}

func uwDrawFlag(c *psCanvas, theta float64) {
	for y := 0; y < uwHeight; y++ {
		for x := 0; x < uwWidth; x++ {
			fx := float64(x)
			ripple := math.Sin(fx*0.5 - 4*theta + float64(y)*0.9)
			if ripple < 0.7 {
				continue
			}
			bend := 1.3 * math.Sin(fx*0.12-2*theta)
			stripe := int((float64(y) + bend) * float64(len(uwFlag)) / uwHeight)
			if stripe < 0 {
				stripe = 0
			} else if stripe >= len(uwFlag) {
				stripe = len(uwFlag) - 1
			}
			ch := '-'
			if ripple > 0.93 {
				ch = '~'
			}
			c.set(x, y, ch, uwFlag[stripe])
		}
	}
}

func uwDrawHearts(c *psCanvas, i int) {
	for n := 0; n < 8; n++ {
		speed := 1 + n%2
		offset := n * 37
		rise := float64(psWrap(i*speed+offset, uwFrames)) / uwFrames
		y := uwHeight - 1 - int(rise*(uwHeight+2))
		base := []int{6, 16, 62, 72, 10, 68, 22, 56}[n]
		x := base + int(math.Round(2*math.Sin(rise*4*math.Pi+float64(n))))
		color := psHeart
		if n%3 == 0 {
			color = psPink
		}
		c.text(x, y, "<3", color)
	}
}

// uwDrawArm raises the right arm and waves the hand between two positions.
func uwDrawArm(c *psCanvas, i int) {
	shoulderX, shoulderY := uwX+23, uwY+10
	handX, handY := uwX+28, uwY+4
	if (i/4)%2 == 1 {
		handX, handY = uwX+31, uwY+5
		c.set(handX+2, handY-1, ')', psWhite)
	} else {
		c.set(handX-2, handY-1, '(', psWhite)
	}

	steps := shoulderY - handY
	for s := 1; s < steps; s++ {
		t := float64(s) / float64(steps)
		x := int(math.Round(float64(shoulderX) + t*float64(handX-shoulderX)))
		y := shoulderY - s
		ch := '/'
		if handX-shoulderX < 2 {
			ch = '|'
		}
		c.set(x, y, ch, psHoodie)
		c.set(x+1, y, ch, psHoodieDk)
	}
	c.text(handX, handY, "(o)", psSkin)
}

func uwDrawBubble(c *psCanvas, text string) {
	x, y := uwX-13, uwY-4
	width := len(text) + 4
	c.text(x, y, "."+strings.Repeat("-", width-2)+".", psWhite)
	c.text(x, y+1, "|", psWhite)
	c.text(x+1, y+1, strings.Repeat(" ", width-2), psWhite)
	c.text(x+2, y+1, text, psPink)
	c.text(x+width-1, y+1, "|", psWhite)
	c.text(x, y+2, "'"+strings.Repeat("-", width-2)+"'", psWhite)
	c.text(x+width-2, y+3, "\\", psWhite)
	c.text(x+width-1, y+4, "\\", psWhite)
}
