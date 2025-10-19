package input

import (
	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/types"
)

type Handler struct {
	screen       tcell.Screen
	portalCmds   chan types.PortalCommand
	inputEvents  chan types.InputEvent
	quit         chan bool

	dragStart    *types.Position
	dragButton   tcell.ButtonMask
	isDragging   bool
}

func NewHandler(screen tcell.Screen, portalCmds chan types.PortalCommand, inputEvents chan types.InputEvent, quit chan bool) *Handler {
	return &Handler{
		screen:      screen,
		portalCmds:  portalCmds,
		inputEvents: inputEvents,
		quit:        quit,
	}
}

func (h *Handler) Run() {
	h.screen.EnableMouse()

	for {
		select {
		case <-h.quit:
			return
		default:
			ev := h.screen.PollEvent()
			if ev == nil {
				return
			}
			h.handleEvent(ev)
		}
	}
}

func (h *Handler) handleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		h.handleKeyEvent(ev)
	case *tcell.EventMouse:
		h.handleMouseEvent(ev)
	}
}

func (h *Handler) handleKeyEvent(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q', 'Q':
			h.inputEvents <- types.InputEvent{Type: "quit"}
		case 'p', 'P':
			h.inputEvents <- types.InputEvent{Type: "pause"}
		case 'c', 'C':
			h.inputEvents <- types.InputEvent{Type: "clear_portals"}
		case 'r', 'R':
			h.inputEvents <- types.InputEvent{Type: "restart"}
		}
	case tcell.KeyEscape, tcell.KeyCtrlC:
		h.inputEvents <- types.InputEvent{Type: "quit"}
	}
}

func (h *Handler) handleMouseEvent(ev *tcell.EventMouse) {
	x, y := ev.Position()
	buttons := ev.Buttons()

	// Adjust for border offset and convert from screen coords to game coords
	// Screen uses 2x2 cells, so divide by 2
	x -= 1
	y -= 1

	// Convert screen coordinates to game coordinates
	gameX := x / 2
	gameY := y / 2

	// Ignore clicks outside board
	if gameX < 0 || gameX >= types.BoardWidth || gameY < 0 || gameY >= types.BoardHeight {
		return
	}

	// Use game coordinates for the rest of the function
	x = gameX
	y = gameY

	// Mouse button pressed
	if buttons&(tcell.Button1|tcell.Button2) != 0 && !h.isDragging {
		h.dragStart = &types.Position{X: x, Y: y}
		h.dragButton = buttons
		h.isDragging = true
	}

	// Mouse button released
	if buttons == 0 && h.isDragging {
		h.completeDrag(x, y)
		h.isDragging = false
		h.dragStart = nil
	}
}

func (h *Handler) completeDrag(endX, endY int) {
	if h.dragStart == nil {
		return
	}

	// Calculate drag direction
	dx := endX - h.dragStart.X
	dy := endY - h.dragStart.Y

	var exitDir types.Direction
	if abs(dx) > abs(dy) {
		if dx < 0 {
			exitDir = types.DirLeft
		} else {
			exitDir = types.DirRight
		}
	} else {
		if dy < 0 {
			exitDir = types.DirUp
		} else {
			exitDir = types.DirDown
		}
	}

	// Determine portal color from button
	color := types.ColorBlue
	if h.dragButton&tcell.Button2 != 0 { // Right button
		color = types.ColorRed
	}

	h.portalCmds <- types.PortalCommand{
		Action:   types.PortalPlace,
		Color:    color,
		Position: *h.dragStart,
		ExitDir:  exitDir,
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
