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

// GamePhase represents the current phase of the game
type GamePhase int

const (
	PhaseSetup GamePhase = iota
	PhaseRunning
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
	Snake         []Position
	SnakeColors   []tcell.Color
	Portals       *PortalPair
	Pellet        *Pellet
	PelletChar    rune
	Score         int
	GameOver      bool
	Paused        bool
	Phase         GamePhase
	PortalsPlaced int
}

// AnimationFrame contains visual effect data
type AnimationFrame struct {
	RainbowColors []tcell.Color
	PelletChar    rune
}

// InputEvent represents user input
type InputEvent struct {
	Type string // "quit", "pause", "clear_portals", "restart"
}

// SpawnRequest asks pellet spawner for new pellet
type SpawnRequest struct {
	AvoidPositions []Position
}

// Board dimensions (initialized dynamically based on terminal size)
var (
	BoardWidth  int = 40
	BoardHeight int = 20
)

// InitBoard sets the board dimensions based on terminal size
func InitBoard(width, height int) {
	// Cap at reasonable maximums for performance
	if width > 200 {
		width = 200
	}
	if height > 100 {
		height = 100
	}

	// Ensure minimum sizes
	if width < 20 {
		width = 20
	}
	if height < 10 {
		height = 10
	}

	BoardWidth = width
	BoardHeight = height
}
