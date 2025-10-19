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
	collision := checkCollision(types.Position{X: -1, Y: 5}, nil, nil, nil)

	if collision.Type != types.CollisionWall {
		t.Errorf("Expected wall collision, got %v", collision.Type)
	}
}

func TestSnakeDetectsSelfCollision(t *testing.T) {
	snake := &types.Snake{
		Segments: []types.Position{{X: 5, Y: 5}, {X: 4, Y: 5}, {X: 3, Y: 5}},
	}

	collision := checkCollision(types.Position{X: 4, Y: 5}, snake, nil, nil)

	if collision.Type != types.CollisionSelf {
		t.Errorf("Expected self collision, got %v", collision.Type)
	}
}
