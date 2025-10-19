package render

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/types"
)

type Renderer struct {
	screen      tcell.Screen
	frameData   chan types.GameFrame
	quit        chan bool
	boardWidth  int
	boardHeight int
}

func NewRenderer(screen tcell.Screen, frameData chan types.GameFrame, quit chan bool) *Renderer {
	return &Renderer{
		screen:      screen,
		frameData:   frameData,
		quit:        quit,
		boardWidth:  types.BoardWidth,
		boardHeight: types.BoardHeight,
	}
}

func (r *Renderer) Run() {
	for {
		select {
		case frame := <-r.frameData:
			r.render(frame)
		case <-r.quit:
			return
		}
	}
}

func (r *Renderer) render(frame types.GameFrame) {
	r.screen.Clear()

	// Draw border
	r.drawBorder()

	// Draw grid
	r.drawGrid()

	// Draw pellet
	if frame.Pellet != nil {
		r.drawPellet(frame.Pellet, frame.PelletChar)
	}

	// Draw portals
	if frame.Portals != nil {
		if frame.Portals.Red != nil {
			r.drawPortal(frame.Portals.Red)
		}
		if frame.Portals.Blue != nil {
			r.drawPortal(frame.Portals.Blue)
		}
	}

	// Draw snake
	for i, pos := range frame.Snake {
		color := tcell.ColorWhite
		if i < len(frame.SnakeColors) {
			color = frame.SnakeColors[i]
		}
		r.drawCell(pos.X, pos.Y, '█', color, tcell.ColorBlack)
	}

	// Draw setup phase instructions or score
	if frame.Phase == types.PhaseSetup {
		// Setup phase - display instructions (account for 2x cell width)
		msg1 := "SETUP PHASE - Place Your Portals"
		x1 := (r.boardWidth*2 - len(msg1)) / 2
		r.drawText(x1, r.boardHeight-4, msg1, tcell.ColorYellow)

		msg2 := "Left-click drag: Blue portal | Right-click drag: Red portal"
		x2 := (r.boardWidth*2 - len(msg2)) / 2
		r.drawText(x2, r.boardHeight, msg2, tcell.ColorWhite)

		msg3 := fmt.Sprintf("Portals placed: %d/2", frame.PortalsPlaced)
		x3 := (r.boardWidth*2 - len(msg3)) / 2
		r.drawText(x3, r.boardHeight+4, msg3, tcell.ColorAqua)
	} else {
		// Running phase - display score
		scoreText := fmt.Sprintf("Score: %d", frame.Score)
		r.drawText(2, 0, scoreText, tcell.ColorWhite)
	}

	// Draw pause indicator
	if frame.Paused {
		pauseText := "PAUSED"
		x := (r.boardWidth*2 - len(pauseText)) / 2
		r.drawText(x, r.boardHeight, pauseText, tcell.ColorYellow)
	}

	// Draw game over
	if frame.GameOver {
		msg := "GAME OVER - Press R to Restart, Q to Quit"
		x := (r.boardWidth*2 - len(msg)) / 2
		y := r.boardHeight
		r.drawText(x, y, msg, tcell.ColorRed)
	}

	// Draw controls help
	helpText := "Left-Click: Blue Portal | Right-Click: Red Portal | P: Pause | C: Clear | Q: Quit"
	screenWidth := r.boardWidth * 2
	if len(helpText) <= screenWidth+2 {
		r.drawText(1, r.boardHeight*2+2, helpText, tcell.ColorDarkGray)
	}

	r.screen.Show()
}

func (r *Renderer) drawBorder() {
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	// With 2x2 cells, the actual screen width/height is doubled
	screenWidth := r.boardWidth * 2
	screenHeight := r.boardHeight * 2

	// Top and bottom
	for x := 0; x <= screenWidth+1; x++ {
		r.screen.SetContent(x, 0, '═', nil, style)
		r.screen.SetContent(x, screenHeight+1, '═', nil, style)
	}

	// Left and right
	for y := 0; y <= screenHeight+1; y++ {
		r.screen.SetContent(0, y, '║', nil, style)
		r.screen.SetContent(screenWidth+1, y, '║', nil, style)
	}

	// Corners
	r.screen.SetContent(0, 0, '╔', nil, style)
	r.screen.SetContent(screenWidth+1, 0, '╗', nil, style)
	r.screen.SetContent(0, screenHeight+1, '╚', nil, style)
	r.screen.SetContent(screenWidth+1, screenHeight+1, '╝', nil, style)
}

func (r *Renderer) drawGrid() {
	style := tcell.StyleDefault.Foreground(tcell.ColorDarkSlateGray)

	// Draw vertical lines (every 2 columns for 2x2 cells)
	for x := 0; x < r.boardWidth; x++ {
		screenX := x*2 + 1 // Convert game coords to screen coords with border offset
		for y := 1; y <= r.boardHeight*2; y++ {
			r.screen.SetContent(screenX, y, '│', nil, style)
		}
	}

	// Draw horizontal lines (every 2 rows for 2x2 cells)
	for y := 0; y < r.boardHeight; y++ {
		screenY := y*2 + 1 // Convert game coords to screen coords with border offset
		for x := 1; x <= r.boardWidth*2; x++ {
			r.screen.SetContent(x, screenY, '─', nil, style)
		}
	}

	// Draw intersections
	for x := 0; x < r.boardWidth; x++ {
		for y := 0; y < r.boardHeight; y++ {
			screenX := x*2 + 1
			screenY := y*2 + 1
			r.screen.SetContent(screenX, screenY, '┼', nil, style)
		}
	}
}

func (r *Renderer) drawPellet(pellet *types.Pellet, char rune) {
	r.drawCell(pellet.Position.X, pellet.Position.Y, char, tcell.ColorYellow, tcell.ColorBlack)
}

func (r *Renderer) drawPortal(portal *types.Portal) {
	var arrow rune
	switch portal.ExitDir {
	case types.DirUp:
		arrow = '↑'
	case types.DirDown:
		arrow = '↓'
	case types.DirLeft:
		arrow = '←'
	case types.DirRight:
		arrow = '→'
	}

	bg := tcell.ColorRed
	if portal.Color == types.ColorBlue {
		bg = tcell.ColorBlue
	}

	r.drawCell(portal.Position.X, portal.Position.Y, arrow, tcell.ColorWhite, bg)
}

func (r *Renderer) drawCell(x, y int, char rune, fg, bg tcell.Color) {
	style := tcell.StyleDefault.Foreground(fg).Background(bg)

	// Convert game coordinates to screen coordinates (2x2 cells)
	// Each game cell occupies 2 terminal columns x 2 terminal rows
	screenX := x*2 + 1 // +1 for border offset
	screenY := y*2 + 1 // +1 for border offset

	// Fill all 4 positions of the 2x2 cell
	r.screen.SetContent(screenX, screenY, char, nil, style)
	r.screen.SetContent(screenX+1, screenY, char, nil, style)
	r.screen.SetContent(screenX, screenY+1, char, nil, style)
	r.screen.SetContent(screenX+1, screenY+1, char, nil, style)
}

func (r *Renderer) drawText(x, y int, text string, color tcell.Color) {
	style := tcell.StyleDefault.Foreground(color)
	for i, ch := range text {
		r.screen.SetContent(x+i, y, ch, nil, style)
	}
}
