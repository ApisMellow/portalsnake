# Portal Snake Implementation Plan

> **For Claude:** Use `${SUPERPOWERS_SKILLS_ROOT}/skills/collaboration/executing-plans/SKILL.md` to implement this plan task-by-task.

**Goal:** Build a terminal-based snake game with Portal-style teleportation mechanics where players place bidirectional portals using mouse drag gestures.

**Architecture:** Component-based architecture with Go channels for communication. Seven independent components (GameCoordinator, SnakeEngine, PortalManager, PelletSpawner, AnimationEngine, Renderer, InputHandler) running in separate goroutines, coordinated through channels. GameCoordinator acts as central hub managing game state.

**Tech Stack:** Go 1.21+, tcell v2 for terminal UI and mouse input

---

## Task 1: Project Setup and Core Types

**Files:**
- Create: `/Users/david/dev/PortalSnake/go.mod`
- Create: `/Users/david/dev/PortalSnake/.gitignore`
- Create: `/Users/david/dev/PortalSnake/internal/types/types.go`
- Create: `/Users/david/dev/PortalSnake/README.md`

**Step 1: Initialize Go module**

Run: `cd ~/dev/PortalSnake && go mod init github.com/yourusername/portalsnake`
Expected: `go.mod` created

**Step 2: Add tcell dependency**

Run: `go get github.com/gdamore/tcell/v2@v2.7.0`
Expected: Dependency added to go.mod

**Step 3: Create .gitignore**

```
# Binaries
portalsnake
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output
*.out

# Go workspace file
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo
*~
```

**Step 4: Create core types**

File: `/Users/david/dev/PortalSnake/internal/types/types.go`

```go
package types

import "github.com/gdamore/tcell/v2"

// Position represents a coordinate on the game board
type Position struct {
	X int
	Y int
}

// Direction represents movement direction
type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

// PortalColor represents red or blue portal
type PortalColor int

const (
	ColorRed PortalColor = iota
	ColorBlue
)

// Portal represents a teleportation portal
type Portal struct {
	Position Position
	ExitDir  Direction
	Color    PortalColor
}

// PortalPair holds red and blue portals
type PortalPair struct {
	Red  *Portal
	Blue *Portal
}

// Snake represents the snake state
type Snake struct {
	Segments  []Position
	Direction Direction
	GrowBy    int
}

// Pellet represents food for the snake
type Pellet struct {
	Position Position
}

// CollisionType represents what the snake hit
type CollisionType int

const (
	CollisionNone CollisionType = iota
	CollisionWall
	CollisionSelf
	CollisionPellet
	CollisionPortal
)

// CollisionEvent reports a collision
type CollisionEvent struct {
	Type         CollisionType
	Position     Position
	PortalColor  *PortalColor
}

// MoveCommandType represents types of movement commands
type MoveCommandType int

const (
	MoveForward MoveCommandType = iota
	MoveTeleport
	MoveGrow
)

// MoveCommand tells snake engine how to move
type MoveCommand struct {
	Type       MoveCommandType
	TeleportTo *Position
	NewDir     *Direction
}

// PortalAction represents portal operations
type PortalAction int

const (
	PortalPlace PortalAction = iota
	PortalRemove
	PortalClear
)

// PortalCommand instructs portal manager
type PortalCommand struct {
	Action   PortalAction
	Color    PortalColor
	Position Position
	ExitDir  Direction
}

// GameFrame represents complete state for rendering
type GameFrame struct {
	Snake       []Position
	SnakeColors []tcell.Color
	Portals     *PortalPair
	Pellet      *Pellet
	PelletChar  rune
	Score       int
	GameOver    bool
}

// AnimationFrame contains visual effect data
type AnimationFrame struct {
	RainbowColors []tcell.Color
	PelletChar    rune
}

// InputEvent represents user input
type InputEvent struct {
	Type string // "quit", "pause", "clear_portals"
}

// SpawnRequest asks pellet spawner for new pellet
type SpawnRequest struct {
	AvoidPositions []Position
}

// Constants
const (
	BoardWidth  = 40
	BoardHeight = 20
)
```

**Step 5: Create README**

File: `/Users/david/dev/PortalSnake/README.md`

```markdown
# Portal Snake

A terminal-based snake game with Portal-style teleportation mechanics.

## Features

- Auto-moving snake with rainbow colors
- Place portals using mouse drag gestures (left=blue, right=red)
- Bidirectional teleportation between portal pairs
- Animated spinning pellets
- Classic snake gameplay with portal twist

## Controls

- **Left-click drag**: Place blue portal with exit direction
- **Right-click drag**: Place red portal with exit direction
- **C key**: Clear all portals
- **P key**: Pause game
- **Q key**: Quit game

## Build & Run

```bash
go build -o portalsnake
./portalsnake
```

## Requirements

- Go 1.21+
- Terminal with mouse support
```

**Step 6: Commit project setup**

```bash
git add .
git commit -m "feat: initial project setup with core types"
```

---

## Task 2: Renderer Component (Static State)

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/render/renderer.go`

**Step 1: Create renderer structure**

File: `/Users/david/dev/PortalSnake/internal/render/renderer.go`

```go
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

	// Draw score
	scoreText := fmt.Sprintf("Score: %d", frame.Score)
	r.drawText(2, 0, scoreText, tcell.ColorWhite)

	// Draw game over
	if frame.GameOver {
		msg := "GAME OVER - Press Q to quit"
		x := (r.boardWidth - len(msg)) / 2
		y := r.boardHeight / 2
		r.drawText(x, y, msg, tcell.ColorRed)
	}

	r.screen.Show()
}

func (r *Renderer) drawBorder() {
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	// Top and bottom
	for x := 0; x <= r.boardWidth+1; x++ {
		r.screen.SetContent(x, 0, '═', nil, style)
		r.screen.SetContent(x, r.boardHeight+1, '═', nil, style)
	}

	// Left and right
	for y := 0; y <= r.boardHeight+1; y++ {
		r.screen.SetContent(0, y, '║', nil, style)
		r.screen.SetContent(r.boardWidth+1, y, '║', nil, style)
	}

	// Corners
	r.screen.SetContent(0, 0, '╔', nil, style)
	r.screen.SetContent(r.boardWidth+1, 0, '╗', nil, style)
	r.screen.SetContent(0, r.boardHeight+1, '╚', nil, style)
	r.screen.SetContent(r.boardWidth+1, r.boardHeight+1, '╝', nil, style)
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
	r.screen.SetContent(x+1, y+1, char, nil, style) // +1 for border offset
}

func (r *Renderer) drawText(x, y int, text string, color tcell.Color) {
	style := tcell.StyleDefault.Foreground(color)
	for i, ch := range text {
		r.screen.SetContent(x+i, y, ch, nil, style)
	}
}
```

**Step 2: Commit renderer**

```bash
git add internal/render/
git commit -m "feat: add renderer component"
```

---

## Task 3: Snake Engine Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/snake/engine.go`
- Create: `/Users/david/dev/PortalSnake/internal/snake/engine_test.go`

**Step 1: Write test for snake movement**

File: `/Users/david/dev/PortalSnake/internal/snake/engine_test.go`

```go
package snake

import (
	"testing"
	"github.com/yourusername/portalsnake/internal/types"
)

func TestSnakeMovesForward(t *testing.T) {
	snake := &types.Snake{
		Segments:  []types.Position{{X: 5, Y: 5}, {X: 4, Y: 5}},
		Direction: types.DirRight,
		GrowBy:    0,
	}

	newHead := calculateNewHead(snake)

	expected := types.Position{X: 6, Y: 5}
	if newHead != expected {
		t.Errorf("Expected head at %v, got %v", expected, newHead)
	}
}

func TestSnakeDetectsWallCollision(t *testing.T) {
	collision := checkCollision(types.Position{X: -1, Y: 5}, nil, nil)

	if collision.Type != types.CollisionWall {
		t.Errorf("Expected wall collision, got %v", collision.Type)
	}
}

func TestSnakeDetectsSelfCollision(t *testing.T) {
	snake := &types.Snake{
		Segments: []types.Position{{X: 5, Y: 5}, {X: 4, Y: 5}, {X: 3, Y: 5}},
	}

	collision := checkCollision(types.Position{X: 4, Y: 5}, snake, nil)

	if collision.Type != types.CollisionSelf {
		t.Errorf("Expected self collision, got %v", collision.Type)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd ~/dev/PortalSnake && go test ./internal/snake/... -v`
Expected: FAIL - undefined functions

**Step 3: Implement snake engine**

File: `/Users/david/dev/PortalSnake/internal/snake/engine.go`

```go
package snake

import (
	"github.com/yourusername/portalsnake/internal/types"
)

type Engine struct {
	snake        *types.Snake
	moveCommands chan types.MoveCommand
	collisions   chan types.CollisionEvent
	quit         chan bool
	portals      *types.PortalPair
	pellet       *types.Pellet
}

func NewEngine(moveCommands chan types.MoveCommand, collisions chan types.CollisionEvent, quit chan bool) *Engine {
	return &Engine{
		snake: &types.Snake{
			Segments:  []types.Position{{X: 20, Y: 10}, {X: 19, Y: 10}, {X: 18, Y: 10}},
			Direction: types.DirRight,
			GrowBy:    0,
		},
		moveCommands: moveCommands,
		collisions:   collisions,
		quit:         quit,
	}
}

func (e *Engine) UpdatePortals(portals *types.PortalPair) {
	e.portals = portals
}

func (e *Engine) UpdatePellet(pellet *types.Pellet) {
	e.pellet = pellet
}

func (e *Engine) GetSnake() *types.Snake {
	return e.snake
}

func (e *Engine) Run() {
	for {
		select {
		case cmd := <-e.moveCommands:
			e.processCommand(cmd)
		case <-e.quit:
			return
		}
	}
}

func (e *Engine) processCommand(cmd types.MoveCommand) {
	switch cmd.Type {
	case types.MoveForward:
		e.moveForward()
	case types.MoveTeleport:
		e.teleport(cmd.TeleportTo, cmd.NewDir)
	case types.MoveGrow:
		e.snake.GrowBy++
	}
}

func (e *Engine) moveForward() {
	newHead := calculateNewHead(e.snake)

	// Check collision
	collision := checkCollision(newHead, e.snake, e.pellet)
	if collision.Type != types.CollisionNone {
		e.collisions <- collision
		if collision.Type == types.CollisionWall || collision.Type == types.CollisionSelf {
			return // Don't move if fatal collision
		}
	}

	// Update segments
	e.snake.Segments = append([]types.Position{newHead}, e.snake.Segments...)

	// Handle growth
	if e.snake.GrowBy > 0 {
		e.snake.GrowBy--
	} else {
		// Remove tail
		e.snake.Segments = e.snake.Segments[:len(e.snake.Segments)-1]
	}
}

func (e *Engine) teleport(pos *types.Position, dir *types.Direction) {
	if pos != nil && dir != nil {
		e.snake.Segments[0] = *pos
		e.snake.Direction = *dir
	}
}

func calculateNewHead(snake *types.Snake) types.Position {
	head := snake.Segments[0]
	switch snake.Direction {
	case types.DirUp:
		return types.Position{X: head.X, Y: head.Y - 1}
	case types.DirDown:
		return types.Position{X: head.X, Y: head.Y + 1}
	case types.DirLeft:
		return types.Position{X: head.X - 1, Y: head.Y}
	case types.DirRight:
		return types.Position{X: head.X + 1, Y: head.Y}
	}
	return head
}

func checkCollision(pos types.Position, snake *types.Snake, pellet *types.Pellet) types.CollisionEvent {
	// Wall collision
	if pos.X < 0 || pos.X >= types.BoardWidth || pos.Y < 0 || pos.Y >= types.BoardHeight {
		return types.CollisionEvent{Type: types.CollisionWall, Position: pos}
	}

	// Self collision
	if snake != nil {
		for _, seg := range snake.Segments {
			if seg.X == pos.X && seg.Y == pos.Y {
				return types.CollisionEvent{Type: types.CollisionSelf, Position: pos}
			}
		}
	}

	// Pellet collision
	if pellet != nil && pellet.Position.X == pos.X && pellet.Position.Y == pos.Y {
		return types.CollisionEvent{Type: types.CollisionPellet, Position: pos}
	}

	return types.CollisionEvent{Type: types.CollisionNone, Position: pos}
}
```

**Step 4: Run test to verify it passes**

Run: `cd ~/dev/PortalSnake && go test ./internal/snake/... -v`
Expected: PASS

**Step 5: Commit snake engine**

```bash
git add internal/snake/
git commit -m "feat: add snake engine with movement and collision detection"
```

---

## Task 4: Portal Manager Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/portal/manager.go`
- Create: `/Users/david/dev/PortalSnake/internal/portal/manager_test.go`

**Step 1: Write test for portal placement**

File: `/Users/david/dev/PortalSnake/internal/portal/manager_test.go`

```go
package portal

import (
	"testing"
	"github.com/yourusername/portalsnake/internal/types"
)

func TestPlaceBluePortal(t *testing.T) {
	commands := make(chan types.PortalCommand, 1)
	updates := make(chan *types.PortalPair, 1)
	quit := make(chan bool)

	pm := NewManager(commands, updates, quit)
	go pm.Run()

	commands <- types.PortalCommand{
		Action:   types.PortalPlace,
		Color:    types.ColorBlue,
		Position: types.Position{X: 5, Y: 5},
		ExitDir:  types.DirUp,
	}

	result := <-updates

	if result.Blue == nil {
		t.Fatal("Expected blue portal to be placed")
	}
	if result.Blue.Position.X != 5 || result.Blue.Position.Y != 5 {
		t.Errorf("Expected portal at (5,5), got (%d,%d)", result.Blue.Position.X, result.Blue.Position.Y)
	}
	if result.Blue.ExitDir != types.DirUp {
		t.Errorf("Expected exit direction Up, got %v", result.Blue.ExitDir)
	}

	quit <- true
}

func TestReplaceExistingPortal(t *testing.T) {
	commands := make(chan types.PortalCommand, 2)
	updates := make(chan *types.PortalPair, 2)
	quit := make(chan bool)

	pm := NewManager(commands, updates, quit)
	go pm.Run()

	// Place first blue portal
	commands <- types.PortalCommand{
		Action:   types.PortalPlace,
		Color:    types.ColorBlue,
		Position: types.Position{X: 5, Y: 5},
		ExitDir:  types.DirUp,
	}
	<-updates

	// Place second blue portal (should replace first)
	commands <- types.PortalCommand{
		Action:   types.PortalPlace,
		Color:    types.ColorBlue,
		Position: types.Position{X: 10, Y: 10},
		ExitDir:  types.DirDown,
	}

	result := <-updates

	if result.Blue.Position.X != 10 || result.Blue.Position.Y != 10 {
		t.Errorf("Expected portal replaced at (10,10), got (%d,%d)", result.Blue.Position.X, result.Blue.Position.Y)
	}

	quit <- true
}
```

**Step 2: Run test to verify it fails**

Run: `cd ~/dev/PortalSnake && go test ./internal/portal/... -v`
Expected: FAIL - undefined functions

**Step 3: Implement portal manager**

File: `/Users/david/dev/PortalSnake/internal/portal/manager.go`

```go
package portal

import (
	"github.com/yourusername/portalsnake/internal/types"
)

type Manager struct {
	portals  *types.PortalPair
	commands chan types.PortalCommand
	updates  chan *types.PortalPair
	quit     chan bool
}

func NewManager(commands chan types.PortalCommand, updates chan *types.PortalPair, quit chan bool) *Manager {
	return &Manager{
		portals:  &types.PortalPair{},
		commands: commands,
		updates:  updates,
		quit:     quit,
	}
}

func (m *Manager) Run() {
	for {
		select {
		case cmd := <-m.commands:
			m.processCommand(cmd)
			m.updates <- m.portals
		case <-m.quit:
			return
		}
	}
}

func (m *Manager) processCommand(cmd types.PortalCommand) {
	switch cmd.Action {
	case types.PortalPlace:
		portal := &types.Portal{
			Position: cmd.Position,
			ExitDir:  cmd.ExitDir,
			Color:    cmd.Color,
		}

		if cmd.Color == types.ColorRed {
			m.portals.Red = portal
		} else {
			m.portals.Blue = portal
		}

	case types.PortalClear:
		m.portals.Red = nil
		m.portals.Blue = nil
	}
}

func (m *Manager) GetPortals() *types.PortalPair {
	return m.portals
}
```

**Step 4: Run test to verify it passes**

Run: `cd ~/dev/PortalSnake && go test ./internal/portal/... -v`
Expected: PASS

**Step 5: Commit portal manager**

```bash
git add internal/portal/
git commit -m "feat: add portal manager component"
```

---

## Task 5: Pellet Spawner Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/pellet/spawner.go`
- Create: `/Users/david/dev/PortalSnake/internal/pellet/spawner_test.go`

**Step 1: Write test for pellet spawning**

File: `/Users/david/dev/PortalSnake/internal/pellet/spawner_test.go`

```go
package pellet

import (
	"testing"
	"github.com/yourusername/portalsnake/internal/types"
)

func TestSpawnPelletAvoidsPositions(t *testing.T) {
	requests := make(chan types.SpawnRequest, 1)
	updates := make(chan *types.Pellet, 1)
	quit := make(chan bool)

	spawner := NewSpawner(requests, updates, quit)
	go spawner.Run()

	avoid := []types.Position{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 2, Y: 0},
	}

	requests <- types.SpawnRequest{AvoidPositions: avoid}
	pellet := <-updates

	// Verify pellet not at avoided positions
	for _, pos := range avoid {
		if pellet.Position.X == pos.X && pellet.Position.Y == pos.Y {
			t.Errorf("Pellet spawned at avoided position %v", pos)
		}
	}

	// Verify pellet is within bounds
	if pellet.Position.X < 0 || pellet.Position.X >= types.BoardWidth {
		t.Errorf("Pellet X out of bounds: %d", pellet.Position.X)
	}
	if pellet.Position.Y < 0 || pellet.Position.Y >= types.BoardHeight {
		t.Errorf("Pellet Y out of bounds: %d", pellet.Position.Y)
	}

	quit <- true
}
```

**Step 2: Run test to verify it fails**

Run: `cd ~/dev/PortalSnake && go test ./internal/pellet/... -v`
Expected: FAIL - undefined functions

**Step 3: Implement pellet spawner**

File: `/Users/david/dev/PortalSnake/internal/pellet/spawner.go`

```go
package pellet

import (
	"math/rand"
	"time"
	"github.com/yourusername/portalsnake/internal/types"
)

type Spawner struct {
	requests chan types.SpawnRequest
	updates  chan *types.Pellet
	quit     chan bool
	rng      *rand.Rand
}

func NewSpawner(requests chan types.SpawnRequest, updates chan *types.Pellet, quit chan bool) *Spawner {
	return &Spawner{
		requests: requests,
		updates:  updates,
		quit:     quit,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *Spawner) Run() {
	for {
		select {
		case req := <-s.requests:
			pellet := s.spawnPellet(req.AvoidPositions)
			s.updates <- pellet
		case <-s.quit:
			return
		}
	}
}

func (s *Spawner) spawnPellet(avoid []types.Position) *types.Pellet {
	for {
		pos := types.Position{
			X: s.rng.Intn(types.BoardWidth),
			Y: s.rng.Intn(types.BoardHeight),
		}

		// Check if position is in avoid list
		conflict := false
		for _, avoidPos := range avoid {
			if pos.X == avoidPos.X && pos.Y == avoidPos.Y {
				conflict = true
				break
			}
		}

		if !conflict {
			return &types.Pellet{Position: pos}
		}
	}
}
```

**Step 4: Run test to verify it passes**

Run: `cd ~/dev/PortalSnake && go test ./internal/pellet/... -v`
Expected: PASS

**Step 5: Commit pellet spawner**

```bash
git add internal/pellet/
git commit -m "feat: add pellet spawner component"
```

---

## Task 6: Animation Engine Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/animation/engine.go`

**Step 1: Implement animation engine**

File: `/Users/david/dev/PortalSnake/internal/animation/engine.go`

```go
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
```

**Step 2: Commit animation engine**

```bash
git add internal/animation/
git commit -m "feat: add animation engine with rainbow and pellet spin"
```

---

## Task 7: Input Handler Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/input/handler.go`

**Step 1: Implement input handler**

File: `/Users/david/dev/PortalSnake/internal/input/handler.go`

```go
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
		}
	case tcell.KeyEscape, tcell.KeyCtrlC:
		h.inputEvents <- types.InputEvent{Type: "quit"}
	}
}

func (h *Handler) handleMouseEvent(ev *tcell.EventMouse) {
	x, y := ev.Position()
	buttons := ev.Buttons()

	// Adjust for border offset
	x -= 1
	y -= 1

	// Ignore clicks outside board
	if x < 0 || x >= types.BoardWidth || y < 0 || y >= types.BoardHeight {
		return
	}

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
```

**Step 2: Commit input handler**

```bash
git add internal/input/
git commit -m "feat: add input handler with mouse drag support"
```

---

## Task 8: Game Coordinator Component

**Files:**
- Create: `/Users/david/dev/PortalSnake/internal/coordinator/coordinator.go`

**Step 1: Implement game coordinator**

File: `/Users/david/dev/PortalSnake/internal/coordinator/coordinator.go`

```go
package coordinator

import (
	"time"
	"github.com/yourusername/portalsnake/internal/types"
)

type Coordinator struct {
	// State
	portals      *types.PortalPair
	pellet       *types.Pellet
	score        int
	gameOver     bool
	paused       bool
	latestAnim   types.AnimationFrame

	// External components (to update their state)
	snakeEngine  SnakeEngine

	// Channels
	moveCommands   chan types.MoveCommand
	collisions     chan types.CollisionEvent
	portalCmds     chan types.PortalCommand
	portalUpdates  chan *types.PortalPair
	spawnRequests  chan types.SpawnRequest
	pelletUpdates  chan *types.Pellet
	animFrames     chan types.AnimationFrame
	renderFrames   chan types.GameFrame
	inputEvents    chan types.InputEvent
	quit           chan bool
	done           chan bool

	ticker         *time.Ticker
}

type SnakeEngine interface {
	GetSnake() *types.Snake
	UpdatePortals(*types.PortalPair)
	UpdatePellet(*types.Pellet)
}

func NewCoordinator(
	snakeEngine SnakeEngine,
	moveCommands chan types.MoveCommand,
	collisions chan types.CollisionEvent,
	portalCmds chan types.PortalCommand,
	portalUpdates chan *types.PortalPair,
	spawnRequests chan types.SpawnRequest,
	pelletUpdates chan *types.Pellet,
	animFrames chan types.AnimationFrame,
	renderFrames chan types.GameFrame,
	inputEvents chan types.InputEvent,
	quit chan bool,
) *Coordinator {
	return &Coordinator{
		snakeEngine:    snakeEngine,
		moveCommands:   moveCommands,
		collisions:     collisions,
		portalCmds:     portalCmds,
		portalUpdates:  portalUpdates,
		spawnRequests:  spawnRequests,
		pelletUpdates:  pelletUpdates,
		animFrames:     animFrames,
		renderFrames:   renderFrames,
		inputEvents:    inputEvents,
		quit:           quit,
		done:           make(chan bool),
		ticker:         time.NewTicker(100 * time.Millisecond),
		portals:        &types.PortalPair{},
		latestAnim: types.AnimationFrame{
			RainbowColors: []tcell.Color{},
			PelletChar:    '●',
		},
	}
}

func (c *Coordinator) Run() {
	// Spawn initial pellet
	c.requestPelletSpawn()

	for {
		select {
		case <-c.ticker.C:
			if !c.paused && !c.gameOver {
				c.moveCommands <- types.MoveCommand{Type: types.MoveForward}
			}
			c.sendRenderFrame()

		case collision := <-c.collisions:
			c.handleCollision(collision)

		case portals := <-c.portalUpdates:
			c.portals = portals
			c.snakeEngine.UpdatePortals(portals)

		case pellet := <-c.pelletUpdates:
			c.pellet = pellet
			c.snakeEngine.UpdatePellet(pellet)

		case anim := <-c.animFrames:
			c.latestAnim = anim

		case event := <-c.inputEvents:
			c.handleInput(event)

		case <-c.quit:
			c.ticker.Stop()
			c.done <- true
			return
		}
	}
}

func (c *Coordinator) handleCollision(collision types.CollisionEvent) {
	switch collision.Type {
	case types.CollisionWall, types.CollisionSelf:
		c.gameOver = true

	case types.CollisionPellet:
		c.score++
		c.moveCommands <- types.MoveCommand{Type: types.MoveGrow}
		c.requestPelletSpawn()

	case types.CollisionPortal:
		c.handlePortalCollision(collision)
	}
}

func (c *Coordinator) handlePortalCollision(collision types.CollisionEvent) {
	if c.portals == nil || collision.PortalColor == nil {
		return
	}

	// Determine exit portal
	var exitPortal *types.Portal
	if *collision.PortalColor == types.ColorRed && c.portals.Blue != nil {
		exitPortal = c.portals.Blue
	} else if *collision.PortalColor == types.ColorBlue && c.portals.Red != nil {
		exitPortal = c.portals.Red
	}

	if exitPortal == nil {
		return // No paired portal
	}

	// Teleport snake
	c.moveCommands <- types.MoveCommand{
		Type:       types.MoveTeleport,
		TeleportTo: &exitPortal.Position,
		NewDir:     &exitPortal.ExitDir,
	}
}

func (c *Coordinator) handleInput(event types.InputEvent) {
	switch event.Type {
	case "quit":
		c.quit <- true

	case "pause":
		c.paused = !c.paused

	case "clear_portals":
		c.portalCmds <- types.PortalCommand{Action: types.PortalClear}
	}
}

func (c *Coordinator) requestPelletSpawn() {
	avoid := c.getAvoidPositions()
	c.spawnRequests <- types.SpawnRequest{AvoidPositions: avoid}
}

func (c *Coordinator) getAvoidPositions() []types.Position {
	avoid := make([]types.Position, 0)

	// Add snake segments
	snake := c.snakeEngine.GetSnake()
	avoid = append(avoid, snake.Segments...)

	// Add portals
	if c.portals.Red != nil {
		avoid = append(avoid, c.portals.Red.Position)
	}
	if c.portals.Blue != nil {
		avoid = append(avoid, c.portals.Blue.Position)
	}

	return avoid
}

func (c *Coordinator) sendRenderFrame() {
	snake := c.snakeEngine.GetSnake()

	frame := types.GameFrame{
		Snake:       snake.Segments,
		SnakeColors: c.latestAnim.RainbowColors,
		Portals:     c.portals,
		Pellet:      c.pellet,
		PelletChar:  c.latestAnim.PelletChar,
		Score:       c.score,
		GameOver:    c.gameOver,
	}

	// Non-blocking send
	select {
	case c.renderFrames <- frame:
	default:
	}
}

func (c *Coordinator) Done() chan bool {
	return c.done
}
```

**Step 2: Add missing import to coordinator**

File: `/Users/david/dev/PortalSnake/internal/coordinator/coordinator.go` (add to imports)

```go
import (
	"time"
	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/types"
)
```

**Step 3: Commit game coordinator**

```bash
git add internal/coordinator/
git commit -m "feat: add game coordinator component"
```

---

## Task 9: Main Application Wiring

**Files:**
- Create: `/Users/david/dev/PortalSnake/main.go`

**Step 1: Implement main application**

File: `/Users/david/dev/PortalSnake/main.go`

```go
package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/animation"
	"github.com/yourusername/portalsnake/internal/coordinator"
	"github.com/yourusername/portalsnake/internal/input"
	"github.com/yourusername/portalsnake/internal/pellet"
	"github.com/yourusername/portalsnake/internal/portal"
	"github.com/yourusername/portalsnake/internal/render"
	"github.com/yourusername/portalsnake/internal/snake"
	"github.com/yourusername/portalsnake/internal/types"
)

func main() {
	// Initialize screen
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}
	defer screen.Fini()

	screen.Clear()

	// Create channels
	moveCommands := make(chan types.MoveCommand, 10)
	collisions := make(chan types.CollisionEvent, 10)
	portalCmds := make(chan types.PortalCommand, 10)
	portalUpdates := make(chan *types.PortalPair, 10)
	spawnRequests := make(chan types.SpawnRequest, 10)
	pelletUpdates := make(chan *types.Pellet, 10)
	animFrames := make(chan types.AnimationFrame, 10)
	renderFrames := make(chan types.GameFrame, 10)
	inputEvents := make(chan types.InputEvent, 10)
	quit := make(chan bool, 10)

	// Create components
	snakeEngine := snake.NewEngine(moveCommands, collisions, quit)
	portalMgr := portal.NewManager(portalCmds, portalUpdates, quit)
	pelletSpawner := pellet.NewSpawner(spawnRequests, pelletUpdates, quit)
	animEngine := animation.NewEngine(animFrames, quit)
	renderer := render.NewRenderer(screen, renderFrames, quit)
	inputHandler := input.NewHandler(screen, portalCmds, inputEvents, quit)

	coord := coordinator.NewCoordinator(
		snakeEngine,
		moveCommands,
		collisions,
		portalCmds,
		portalUpdates,
		spawnRequests,
		pelletUpdates,
		animFrames,
		renderFrames,
		inputEvents,
		quit,
	)

	// Launch goroutines
	go snakeEngine.Run()
	go portalMgr.Run()
	go pelletSpawner.Run()
	go animEngine.Run()
	go renderer.Run()
	go inputHandler.Run()
	go coord.Run()

	// Wait for game to end
	<-coord.Done()

	// Cleanup
	for i := 0; i < 7; i++ {
		quit <- true
	}
}
```

**Step 2: Build the application**

Run: `cd ~/dev/PortalSnake && go build -o portalsnake`
Expected: Binary created successfully

**Step 3: Test run the application**

Run: `cd ~/dev/PortalSnake && ./portalsnake`
Expected: Game launches in terminal
Actions: Try left-click drag to place blue portal, right-click drag for red portal, watch snake move, press Q to quit

**Step 4: Commit main application**

```bash
git add main.go
git commit -m "feat: add main application with component wiring"
```

---

## Task 10: Bug Fixes and Polish

**Step 1: Fix portal collision detection in snake engine**

The snake engine needs to check for portal collisions. Update `/Users/david/dev/PortalSnake/internal/snake/engine.go`:

In the `checkCollision` function signature, add portals parameter:

```go
func checkCollision(pos types.Position, snake *types.Snake, pellet *types.Pellet, portals *types.PortalPair) types.CollisionEvent
```

Add portal check before returning CollisionNone:

```go
// Portal collision
if portals != nil {
	if portals.Red != nil && portals.Red.Position.X == pos.X && portals.Red.Position.Y == pos.Y {
		color := types.ColorRed
		return types.CollisionEvent{Type: types.CollisionPortal, Position: pos, PortalColor: &color}
	}
	if portals.Blue != nil && portals.Blue.Position.X == pos.X && portals.Blue.Position.Y == pos.Y {
		color := types.ColorBlue
		return types.CollisionEvent{Type: types.CollisionPortal, Position: pos, PortalColor: &color}
	}
}

return types.CollisionEvent{Type: types.CollisionNone, Position: pos}
```

Update the call to `checkCollision` in `moveForward`:

```go
collision := checkCollision(newHead, e.snake, e.pellet, e.portals)
```

**Step 2: Test portal teleportation**

Run: `cd ~/dev/PortalSnake && go build -o portalsnake && ./portalsnake`
Actions:
1. Place blue portal (left-click drag) in snake's path
2. Place red portal (right-click drag) elsewhere
3. Watch snake teleport when hitting blue portal
4. Verify snake exits from red portal in correct direction

**Step 3: Commit bug fix**

```bash
git add internal/snake/engine.go
git commit -m "fix: add portal collision detection in snake engine"
```

**Step 4: Add pause indicator to renderer**

Update `/Users/david/dev/PortalSnake/internal/render/renderer.go` in the `render` function, after drawing score:

```go
// Draw pause indicator
if frame.Paused {
	pauseText := "PAUSED"
	x := (r.boardWidth - len(pauseText)) / 2
	r.drawText(x, r.boardHeight/2, pauseText, tcell.ColorYellow)
}
```

Add `Paused` field to `GameFrame` in `/Users/david/dev/PortalSnake/internal/types/types.go`:

```go
type GameFrame struct {
	Snake       []Position
	SnakeColors []tcell.Color
	Portals     *PortalPair
	Pellet      *Pellet
	PelletChar  rune
	Score       int
	GameOver    bool
	Paused      bool  // Add this field
}
```

Update coordinator to include paused state in frame in `/Users/david/dev/PortalSnake/internal/coordinator/coordinator.go`, in `sendRenderFrame`:

```go
frame := types.GameFrame{
	Snake:       snake.Segments,
	SnakeColors: c.latestAnim.RainbowColors,
	Portals:     c.portals,
	Pellet:      c.pellet,
	PelletChar:  c.latestAnim.PelletChar,
	Score:       c.score,
	GameOver:    c.gameOver,
	Paused:      c.paused,  // Add this line
}
```

**Step 5: Test pause functionality**

Run: `cd ~/dev/PortalSnake && go build -o portalsnake && ./portalsnake`
Actions:
1. Press P to pause
2. Verify "PAUSED" appears and snake stops moving
3. Press P again to unpause
4. Verify snake resumes

**Step 6: Commit pause indicator**

```bash
git add internal/render/renderer.go internal/types/types.go internal/coordinator/coordinator.go
git commit -m "feat: add pause indicator to game display"
```

**Step 7: Add keyboard controls help text**

Update `/Users/david/dev/PortalSnake/internal/render/renderer.go`, add help text at bottom of board:

In `render` function, after drawing score:

```go
// Draw controls help
helpText := "Left-Click: Blue Portal | Right-Click: Red Portal | P: Pause | C: Clear | Q: Quit"
if len(helpText) <= r.boardWidth+2 {
	r.drawText(1, r.boardHeight+2, helpText, tcell.ColorDarkGray)
}
```

**Step 8: Test and commit help text**

Run: `cd ~/dev/PortalSnake && go build -o portalsnake && ./portalsnake`
Expected: Help text appears at bottom

```bash
git add internal/render/renderer.go
git commit -m "feat: add keyboard controls help text"
```

---

## Task 11: Final Testing and README Update

**Step 1: Comprehensive manual test**

Run: `cd ~/dev/PortalSnake && go build -o portalsnake && ./portalsnake`

Test checklist:
- [ ] Snake moves automatically on start
- [ ] Left-click drag up places blue portal with up arrow
- [ ] Left-click drag down places blue portal with down arrow
- [ ] Left-click drag left places blue portal with left arrow
- [ ] Left-click drag right places blue portal with right arrow
- [ ] Right-click drag places red portal with correct direction
- [ ] Placing second blue portal replaces first blue portal
- [ ] Placing second red portal replaces first red portal
- [ ] Snake teleports when entering blue portal and exits from red portal
- [ ] Snake teleports when entering red portal and exits from blue portal
- [ ] Snake exits portal in correct direction
- [ ] Snake segments follow through portal one-by-one
- [ ] Eating pellet grows snake and increments score
- [ ] New pellet spawns after eating
- [ ] Rainbow colors flow along snake body
- [ ] Pellet spins through animation frames
- [ ] Hitting wall ends game
- [ ] Hitting self ends game
- [ ] P key pauses/unpauses game
- [ ] C key clears all portals
- [ ] Q key quits game
- [ ] Game over message displays correctly

**Step 2: Update README with complete instructions**

File: `/Users/david/dev/PortalSnake/README.md`

```markdown
# Portal Snake

A terminal-based snake game with Portal-style teleportation mechanics. Navigate your rainbow snake through portals that you place with mouse gestures!

## Features

- **Auto-moving snake** with dynamic rainbow colors flowing along its body
- **Mouse-controlled portal placement** with drag gestures
- **Bidirectional portals** - enter either color, exit from the other
- **Animated spinning pellets**
- **Classic snake gameplay** with a portal twist

## Controls

### Mouse Controls
- **Left-click and drag**: Place blue portal
  - Drag direction sets portal exit direction (up/down/left/right)
- **Right-click and drag**: Place red portal
  - Drag direction sets portal exit direction

### Keyboard Controls
- **P**: Pause/unpause game
- **C**: Clear all portals
- **Q** or **ESC**: Quit game

## How to Play

1. Your snake moves automatically in a straight line
2. Place portals by clicking and dragging in the direction you want the snake to exit
3. When the snake enters one portal, it exits from the other portal in the direction you specified
4. Eat pellets to grow your snake and increase your score
5. Avoid hitting walls or yourself!

## Gameplay Tips

- Plan your portal placements ahead of time
- Remember: you can only have one red and one blue portal at a time
- Placing a new portal of the same color replaces the old one
- Use portals to navigate tight spaces and avoid collisions
- The snake exits portals in the direction you dragged when placing them

## Build & Run

### Prerequisites
- Go 1.21 or higher
- Terminal with mouse support (most modern terminals)

### Build
```bash
cd ~/dev/PortalSnake
go build -o portalsnake
```

### Run
```bash
./portalsnake
```

## Technical Architecture

Built with a component-based architecture using Go channels:

- **GameCoordinator**: Central game state management
- **SnakeEngine**: Snake movement and collision detection
- **PortalManager**: Portal placement and teleportation logic
- **PelletSpawner**: Random pellet generation
- **AnimationEngine**: Rainbow and spinning effects (50ms tick)
- **Renderer**: Terminal rendering with tcell
- **InputHandler**: Mouse and keyboard input processing

Each component runs in its own goroutine, communicating via channels.

## Dependencies

- [tcell v2](https://github.com/gdamore/tcell) - Terminal UI and mouse input

## License

MIT License - Feel free to use and modify!
```

**Step 3: Commit updated README**

```bash
git add README.md
git commit -m "docs: update README with complete gameplay instructions"
```

**Step 4: Create final release commit**

```bash
git tag -a v1.0.0 -m "Release v1.0.0 - Portal Snake complete"
git log --oneline
```

Expected: Clean commit history showing feature progression

---

## Completion

The Portal Snake game is now complete!

**What you've built:**
- Fully functional terminal-based snake game
- Mouse-controlled portal placement with drag gestures
- Bidirectional teleportation mechanics
- Rainbow snake with flowing colors
- Animated spinning pellets
- Component-based architecture with Go channels
- Clean separation of concerns across 7 independent components

**Next steps (optional enhancements):**
- Add difficulty levels (faster snake speed)
- Add high score persistence
- Add sound effects (terminal beeps)
- Add obstacles/walls to navigate
- Add power-ups beyond pellets
- Add different game modes

**Test the complete game:**
```bash
cd ~/dev/PortalSnake
go build -o portalsnake
./portalsnake
```

Enjoy your Portal Snake game!
