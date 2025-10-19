package coordinator

import (
	"testing"
	"time"

	"github.com/yourusername/portalsnake/internal/types"
)

// Mock SnakeEngine for testing
type mockSnakeEngine struct {
	snake *types.Snake
}

func (m *mockSnakeEngine) GetSnake() *types.Snake {
	return m.snake
}

func (m *mockSnakeEngine) UpdatePortals(*types.PortalPair) {}
func (m *mockSnakeEngine) UpdatePellet(*types.Pellet)      {}
func (m *mockSnakeEngine) Reset()                          {}

func TestUpdateSpeed(t *testing.T) {
	tests := []struct {
		name           string
		snakeLength    int
		expectedSpeed  time.Duration
		description    string
	}{
		{
			name:          "Initial snake length (3 segments)",
			snakeLength:   3,
			expectedSpeed: 200 * time.Millisecond,
			description:   "Should start at 200ms for initial length",
		},
		{
			name:          "Snake with 5 segments",
			snakeLength:   5,
			expectedSpeed: 190 * time.Millisecond,
			description:   "Should decrease by 5ms per segment: 200 - (5-3)*5 = 190ms",
		},
		{
			name:          "Snake with 10 segments",
			snakeLength:   10,
			expectedSpeed: 165 * time.Millisecond,
			description:   "Should be 200 - (10-3)*5 = 165ms",
		},
		{
			name:          "Snake with 20 segments",
			snakeLength:   20,
			expectedSpeed: 115 * time.Millisecond,
			description:   "Should be 200 - (20-3)*5 = 115ms",
		},
		{
			name:          "Very long snake (33+ segments)",
			snakeLength:   35,
			expectedSpeed: 50 * time.Millisecond,
			description:   "Should cap at minimum 50ms",
		},
		{
			name:          "Extremely long snake",
			snakeLength:   100,
			expectedSpeed: 50 * time.Millisecond,
			description:   "Should remain at minimum 50ms cap",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock snake with specified length
			segments := make([]types.Position, tt.snakeLength)
			for i := 0; i < tt.snakeLength; i++ {
				segments[i] = types.Position{X: i, Y: 0}
			}

			mockEngine := &mockSnakeEngine{
				snake: &types.Snake{
					Segments:  segments,
					Direction: types.DirRight,
					GrowBy:    0,
				},
			}

			// Create coordinator with mock engine
			coord := &Coordinator{
				snakeEngine: mockEngine,
				ticker:      time.NewTicker(200 * time.Millisecond),
				lastSpeed:   200 * time.Millisecond,
			}

			// Call updateSpeed
			coord.updateSpeed()

			// Verify the speed was updated correctly
			if coord.lastSpeed != tt.expectedSpeed {
				t.Errorf("%s: expected speed %v, got %v",
					tt.description, tt.expectedSpeed, coord.lastSpeed)
			}
		})
	}
}

func TestSpeedResetsOnRestart(t *testing.T) {
	mockEngine := &mockSnakeEngine{
		snake: &types.Snake{
			Segments:  []types.Position{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}},
			Direction: types.DirRight,
			GrowBy:    0,
		},
	}

	// Create channels
	portalCmds := make(chan types.PortalCommand, 10)

	coord := &Coordinator{
		snakeEngine:   mockEngine,
		ticker:        time.NewTicker(100 * time.Millisecond),
		lastSpeed:     100 * time.Millisecond,
		portalCmds:    portalCmds,
		score:         10,
		gameOver:      true,
		paused:        true,
		phase:         types.PhaseRunning,
		portalsPlaced: 2,
	}

	// Call restart
	coord.restart()

	// Verify speed was reset to initial 200ms
	expectedSpeed := 200 * time.Millisecond
	if coord.lastSpeed != expectedSpeed {
		t.Errorf("Expected speed to be reset to %v, got %v", expectedSpeed, coord.lastSpeed)
	}

	// Verify other state was reset
	if coord.score != 0 {
		t.Errorf("Expected score to be 0, got %d", coord.score)
	}
	if coord.gameOver {
		t.Error("Expected gameOver to be false")
	}
	if coord.paused {
		t.Error("Expected paused to be false")
	}
	if coord.phase != types.PhaseSetup {
		t.Errorf("Expected phase to be PhaseSetup, got %v", coord.phase)
	}
	if coord.portalsPlaced != 0 {
		t.Errorf("Expected portalsPlaced to be 0, got %d", coord.portalsPlaced)
	}
}
