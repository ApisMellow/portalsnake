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
