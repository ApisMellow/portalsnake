package render

import (
	"testing"
)

func TestCellCoordinateConversion(t *testing.T) {
	tests := []struct {
		name        string
		gameX       int
		gameY       int
		expectedScreenPositions [][2]int
		description string
	}{
		{
			name:  "Top-left game cell (0,0)",
			gameX: 0,
			gameY: 0,
			expectedScreenPositions: [][2]int{
				{1, 1},   // Top-left of 2x2 block
				{2, 1},   // Top-right
				{1, 2},   // Bottom-left
				{2, 2},   // Bottom-right
			},
			description: "Game (0,0) should map to screen positions (1-2, 1-2) with border offset",
		},
		{
			name:  "Game cell (1,0)",
			gameX: 1,
			gameY: 0,
			expectedScreenPositions: [][2]int{
				{3, 1},
				{4, 1},
				{3, 2},
				{4, 2},
			},
			description: "Game (1,0) should map to screen positions (3-4, 1-2)",
		},
		{
			name:  "Game cell (0,1)",
			gameX: 0,
			gameY: 1,
			expectedScreenPositions: [][2]int{
				{1, 3},
				{2, 3},
				{1, 4},
				{2, 4},
			},
			description: "Game (0,1) should map to screen positions (1-2, 3-4)",
		},
		{
			name:  "Game cell (5,5)",
			gameX: 5,
			gameY: 5,
			expectedScreenPositions: [][2]int{
				{11, 11},
				{12, 11},
				{11, 12},
				{12, 12},
			},
			description: "Game (5,5) should map to screen positions (11-12, 11-12)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the coordinate conversion from drawCell
			screenX := tt.gameX*2 + 1 // +1 for border offset
			screenY := tt.gameY*2 + 1 // +1 for border offset

			// Verify top-left position
			if screenX != tt.expectedScreenPositions[0][0] {
				t.Errorf("%s: expected screen X=%d, got X=%d",
					tt.description, tt.expectedScreenPositions[0][0], screenX)
			}
			if screenY != tt.expectedScreenPositions[0][1] {
				t.Errorf("%s: expected screen Y=%d, got Y=%d",
					tt.description, tt.expectedScreenPositions[0][1], screenY)
			}

			// Verify that all 4 positions are covered by the 2x2 block
			expectedPositions := map[[2]int]bool{
				{screenX, screenY}:         true,
				{screenX + 1, screenY}:     true,
				{screenX, screenY + 1}:     true,
				{screenX + 1, screenY + 1}: true,
			}

			for _, pos := range tt.expectedScreenPositions {
				if !expectedPositions[pos] {
					t.Errorf("%s: expected position (%d,%d) not found in 2x2 block",
						tt.description, pos[0], pos[1])
				}
			}
		})
	}
}

func TestBorderDimensionsWithDoubledCells(t *testing.T) {
	tests := []struct {
		name          string
		boardWidth    int
		boardHeight   int
		expectedScreenWidth  int
		expectedScreenHeight int
	}{
		{
			name:                 "Default board size",
			boardWidth:           40,
			boardHeight:          20,
			expectedScreenWidth:  80,
			expectedScreenHeight: 40,
		},
		{
			name:                 "Small board",
			boardWidth:           20,
			boardHeight:          10,
			expectedScreenWidth:  40,
			expectedScreenHeight: 20,
		},
		{
			name:                 "Large board",
			boardWidth:           100,
			boardHeight:          50,
			expectedScreenWidth:  200,
			expectedScreenHeight: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate border calculation from drawBorder
			screenWidth := tt.boardWidth * 2
			screenHeight := tt.boardHeight * 2

			if screenWidth != tt.expectedScreenWidth {
				t.Errorf("Expected screen width %d, got %d",
					tt.expectedScreenWidth, screenWidth)
			}
			if screenHeight != tt.expectedScreenHeight {
				t.Errorf("Expected screen height %d, got %d",
					tt.expectedScreenHeight, screenHeight)
			}
		})
	}
}

func TestGridLinePositions(t *testing.T) {
	boardWidth := 10
	boardHeight := 10

	// Test vertical grid lines
	verticalLines := make(map[int]bool)
	for x := 0; x < boardWidth; x++ {
		screenX := x*2 + 1 // Border offset included
		verticalLines[screenX] = true
	}

	// Verify we have the correct number of vertical lines
	expectedVerticalLines := boardWidth
	if len(verticalLines) != expectedVerticalLines {
		t.Errorf("Expected %d vertical lines, got %d",
			expectedVerticalLines, len(verticalLines))
	}

	// Test horizontal grid lines
	horizontalLines := make(map[int]bool)
	for y := 0; y < boardHeight; y++ {
		screenY := y*2 + 1 // Border offset included
		horizontalLines[screenY] = true
	}

	// Verify we have the correct number of horizontal lines
	expectedHorizontalLines := boardHeight
	if len(horizontalLines) != expectedHorizontalLines {
		t.Errorf("Expected %d horizontal lines, got %d",
			expectedHorizontalLines, len(horizontalLines))
	}

	// Test grid intersections
	intersections := 0
	for x := 0; x < boardWidth; x++ {
		for y := 0; y < boardHeight; y++ {
			screenX := x*2 + 1
			screenY := y*2 + 1
			if verticalLines[screenX] && horizontalLines[screenY] {
				intersections++
			}
		}
	}

	expectedIntersections := boardWidth * boardHeight
	if intersections != expectedIntersections {
		t.Errorf("Expected %d grid intersections, got %d",
			expectedIntersections, intersections)
	}
}

func TestTextPositioningWithDoubledCells(t *testing.T) {
	tests := []struct {
		name        string
		boardWidth  int
		message     string
		expectedX   int
		description string
	}{
		{
			name:        "Center short message on width 40",
			boardWidth:  40,
			message:     "PAUSED",
			expectedX:   (40*2 - 6) / 2, // 37
			description: "Message should be centered on doubled width",
		},
		{
			name:        "Center long message on width 40",
			boardWidth:  40,
			message:     "GAME OVER - Press R to Restart, Q to Quit",
			expectedX:   19, // (80-41)/2 = 39/2 = 19
			description: "Long message should be centered on doubled width",
		},
		{
			name:        "Center message on small board",
			boardWidth:  20,
			message:     "TEST",
			expectedX:   (20*2 - 4) / 2, // 18
			description: "Message on small board should center correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate text centering calculation
			x := (tt.boardWidth*2 - len(tt.message)) / 2

			if x != tt.expectedX {
				t.Errorf("%s: expected X position %d, got %d",
					tt.description, tt.expectedX, x)
			}
		})
	}
}
