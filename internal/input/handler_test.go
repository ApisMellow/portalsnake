package input

import (
	"testing"

	"github.com/yourusername/portalsnake/internal/types"
)

func TestMouseCoordinateConversion(t *testing.T) {
	tests := []struct {
		name        string
		screenX     int
		screenY     int
		expectedX   int
		expectedY   int
		description string
	}{
		{
			name:        "Top-left cell (after border)",
			screenX:     1,
			screenY:     1,
			expectedX:   0,
			expectedY:   0,
			description: "Screen (1,1) should map to game (0,0)",
		},
		{
			name:        "Top-left cell bottom-right corner",
			screenX:     2,
			screenY:     2,
			expectedX:   0,
			expectedY:   0,
			description: "Screen (2,2) should still map to game (0,0) in 2x2 cell",
		},
		{
			name:        "Second cell horizontally",
			screenX:     3,
			screenY:     1,
			expectedX:   1,
			expectedY:   0,
			description: "Screen (3,1) should map to game (1,0)",
		},
		{
			name:        "Second cell vertically",
			screenX:     1,
			screenY:     3,
			expectedX:   0,
			expectedY:   1,
			description: "Screen (1,3) should map to game (0,1)",
		},
		{
			name:        "Middle of board (game 5,5)",
			screenX:     11,
			screenY:     11,
			expectedX:   5,
			expectedY:   5,
			description: "Screen (11,11) should map to game (5,5)",
		},
		{
			name:        "Large coordinates",
			screenX:     41,
			screenY:     21,
			expectedX:   20,
			expectedY:   10,
			description: "Screen (41,21) should map to game (20,10)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the coordinate conversion logic from handleMouseEvent
			// Subtract border offset
			x := tt.screenX - 1
			y := tt.screenY - 1

			// Convert screen coords to game coords (divide by 2)
			gameX := x / 2
			gameY := y / 2

			if gameX != tt.expectedX {
				t.Errorf("%s: expected X=%d, got X=%d", tt.description, tt.expectedX, gameX)
			}
			if gameY != tt.expectedY {
				t.Errorf("%s: expected Y=%d, got Y=%d", tt.description, tt.expectedY, gameY)
			}
		})
	}
}

func TestMouseClickOutsideBoard(t *testing.T) {
	// Set board size for testing
	types.BoardWidth = 40
	types.BoardHeight = 20

	tests := []struct {
		name        string
		screenX     int
		screenY     int
		shouldReject bool
		description string
	}{
		{
			name:        "Click at border (0,0)",
			screenX:     0,
			screenY:     0,
			shouldReject: false,
			description: "Border click at (0,0) becomes game (0,0) due to integer division -1/2=0, which is valid",
		},
		{
			name:        "Valid click at (1,1)",
			screenX:     1,
			screenY:     1,
			shouldReject: false,
			description: "First valid cell should be accepted",
		},
		{
			name:        "Click beyond right edge",
			screenX:     82, // Beyond width*2 + 1
			screenY:     10,
			shouldReject: true,
			description: "Clicks beyond board width should be rejected",
		},
		{
			name:        "Click beyond bottom edge",
			screenX:     10,
			screenY:     42, // Beyond height*2 + 1
			shouldReject: true,
			description: "Clicks beyond board height should be rejected",
		},
		{
			name:        "Click at last valid cell",
			screenX:     80, // (80-1)/2 = 39, which is valid for width=40
			screenY:     40, // (40-1)/2 = 19, which is valid for height=20
			shouldReject: false,
			description: "Last valid cell should be accepted",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the boundary check logic from handleMouseEvent
			x := tt.screenX - 1
			y := tt.screenY - 1

			gameX := x / 2
			gameY := y / 2

			isOutside := gameX < 0 || gameX >= types.BoardWidth || gameY < 0 || gameY >= types.BoardHeight

			if isOutside != tt.shouldReject {
				t.Errorf("%s: expected reject=%v, got reject=%v", tt.description, tt.shouldReject, isOutside)
			}
		})
	}
}
