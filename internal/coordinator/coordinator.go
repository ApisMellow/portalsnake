package coordinator

import (
	"time"
	"github.com/gdamore/tcell/v2"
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
		Paused:      c.paused,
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
