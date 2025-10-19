package animation

import (
	"math"
	"time"
	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/types"
)

type Engine struct {
	animFrames   chan types.AnimationFrame
	quit         chan bool
	ticker       *time.Ticker
	rainbowOffset float64
	pelletFrame   int
}

func NewEngine(animFrames chan types.AnimationFrame, quit chan bool) *Engine {
	return &Engine{
		animFrames:    animFrames,
		quit:          quit,
		ticker:        time.NewTicker(50 * time.Millisecond),
		rainbowOffset: 0,
		pelletFrame:   0,
	}
}

func (e *Engine) Run() {
	for {
		select {
		case <-e.ticker.C:
			e.update()
		case <-e.quit:
			e.ticker.Stop()
			return
		}
	}
}

func (e *Engine) update() {
	e.rainbowOffset += 0.05
	if e.rainbowOffset > 1.0 {
		e.rainbowOffset = 0
	}

	e.pelletFrame = (e.pelletFrame + 1) % 4

	frame := types.AnimationFrame{
		RainbowColors: e.generateRainbowColors(30), // Max 30 segments
		PelletChar:    e.getPelletChar(),
	}

	// Non-blocking send
	select {
	case e.animFrames <- frame:
	default:
	}
}

func (e *Engine) generateRainbowColors(count int) []tcell.Color {
	colors := make([]tcell.Color, count)

	for i := 0; i < count; i++ {
		hue := math.Mod(float64(i)*0.1+e.rainbowOffset, 1.0)
		colors[i] = hsvToRGB(hue, 1.0, 1.0)
	}

	return colors
}

func (e *Engine) getPelletChar() rune {
	chars := []rune{'●', '◐', '◑', '◒'}
	return chars[e.pelletFrame]
}

func hsvToRGB(h, s, v float64) tcell.Color {
	h = h * 6.0
	i := int(math.Floor(h))
	f := h - float64(i)

	p := v * (1.0 - s)
	q := v * (1.0 - s*f)
	t := v * (1.0 - s*(1.0-f))

	var r, g, b float64

	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}

	return tcell.NewRGBColor(
		int32(r*255),
		int32(g*255),
		int32(b*255),
	)
}
