package coordinator

import (
	"time"
	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/types"
)

type Coordinator struct {
	// State
	portals       *types.PortalPair
	pellet        *types.Pellet
	score         int
	gameOver      bool
	paused        bool
	shouldQuit    bool
	phase         types.GamePhase
	portalsPlaced int
	latestAnim    types.AnimationFrame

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
	lastSpeed      time.Duration
}

type SnakeEngine interface {
	GetSnake() *types.Snake
	UpdatePortals(*types.PortalPair)
	UpdatePellet(*types.Pellet)
	Reset()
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
	initialSpeed := 200 * time.Millisecond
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
		ticker:         time.NewTicker(initialSpeed),
		lastSpeed:      initialSpeed,
		portals:        &types.PortalPair{},
		phase:          types.PhaseSetup,
		portalsPlaced:  0,
		latestAnim: types.AnimationFrame{
			RainbowColors: []tcell.Color{},
			PelletChar:    '●',
		},
	}
}

func (c *Coordinator) Run() {
	// Don't spawn initial pellet in setup phase - wait until running phase

	for {
		select {
		case <-c.ticker.C:
			if c.shouldQuit {
				c.ticker.Stop()
				c.done <- true
				return
			}
			// Only move snake in running phase
			if c.phase == types.PhaseRunning && !c.paused && !c.gameOver {
				c.moveCommands <- types.MoveCommand{Type: types.MoveForward}
			}
			c.sendRenderFrame()

		case collision := <-c.collisions:
			c.handleCollision(collision)

		case portals := <-c.portalUpdates:
			c.portals = portals
			c.snakeEngine.UpdatePortals(portals)

			// Track portal placement during setup phase
			if c.phase == types.PhaseSetup {
				// Count how many portals are placed
				placed := 0
				if portals.Red != nil {
					placed++
				}
				if portals.Blue != nil {
					placed++
				}
				c.portalsPlaced = placed

				// Transition to running phase when both portals are placed
				if placed == 2 {
					c.phase = types.PhaseRunning
					c.requestPelletSpawn()
				}
			}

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
		c.updateSpeed()

	case types.CollisionPortal:
		c.handlePortalCollision(collision)
	}
}

func (c *Coordinator) updateSpeed() {
	snake := c.snakeEngine.GetSnake()
	length := len(snake.Segments)

	// Calculate speed based on length
	// Start at 200ms, decrease by 5ms per segment, minimum 50ms
	newSpeed := 200*time.Millisecond - time.Duration(length-3)*5*time.Millisecond
	if newSpeed < 50*time.Millisecond {
		newSpeed = 50 * time.Millisecond
	}

	// Only update if speed changed
	if newSpeed != c.lastSpeed {
		c.ticker.Reset(newSpeed)
		c.lastSpeed = newSpeed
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
		c.shouldQuit = true

	case "pause":
		c.paused = !c.paused

	case "clear_portals":
		c.portalCmds <- types.PortalCommand{Action: types.PortalClear}

	case "restart":
		c.restart()
	}
}

func (c *Coordinator) restart() {
	// Reset game state
	c.score = 0
	c.gameOver = false
	c.paused = false
	c.phase = types.PhaseSetup
	c.portalsPlaced = 0

	// Clear portals
	c.portalCmds <- types.PortalCommand{Action: types.PortalClear}

	// Reset snake
	c.snakeEngine.Reset()

	// Reset speed to initial
	initialSpeed := 200 * time.Millisecond
	c.ticker.Reset(initialSpeed)
	c.lastSpeed = initialSpeed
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
		Snake:         snake.Segments,
		SnakeColors:   c.latestAnim.RainbowColors,
		Portals:       c.portals,
		Pellet:        c.pellet,
		PelletChar:    c.latestAnim.PelletChar,
		Score:         c.score,
		GameOver:      c.gameOver,
		Paused:        c.paused,
		Phase:         c.phase,
		PortalsPlaced: c.portalsPlaced,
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
