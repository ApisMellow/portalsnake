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
