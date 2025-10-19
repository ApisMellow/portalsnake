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
	// Center snake in the dynamic board
	centerX := types.BoardWidth / 2
	centerY := types.BoardHeight / 2

	return &Engine{
		snake: &types.Snake{
			Segments:  []types.Position{{X: centerX, Y: centerY}, {X: centerX - 1, Y: centerY}, {X: centerX - 2, Y: centerY}},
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

func (e *Engine) Reset() {
	// Reset snake to center position with initial length
	centerX := types.BoardWidth / 2
	centerY := types.BoardHeight / 2

	e.snake = &types.Snake{
		Segments:  []types.Position{{X: centerX, Y: centerY}, {X: centerX - 1, Y: centerY}, {X: centerX - 2, Y: centerY}},
		Direction: types.DirRight,
		GrowBy:    0,
	}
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
	collision := checkCollision(newHead, e.snake, e.pellet, e.portals)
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

func checkCollision(pos types.Position, snake *types.Snake, pellet *types.Pellet, portals *types.PortalPair) types.CollisionEvent {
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
}
