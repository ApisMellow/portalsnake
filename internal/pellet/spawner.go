package pellet

import (
	"math/rand"
	"time"
	"github.com/yourusername/portalsnake/internal/types"
)

type Spawner struct {
	requests chan types.SpawnRequest
	updates  chan *types.Pellet
	quit     chan bool
	rng      *rand.Rand
}

func NewSpawner(requests chan types.SpawnRequest, updates chan *types.Pellet, quit chan bool) *Spawner {
	return &Spawner{
		requests: requests,
		updates:  updates,
		quit:     quit,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *Spawner) Run() {
	for {
		select {
		case req := <-s.requests:
			pellet := s.spawnPellet(req.AvoidPositions)
			s.updates <- pellet
		case <-s.quit:
			return
		}
	}
}

func (s *Spawner) spawnPellet(avoid []types.Position) *types.Pellet {
	for {
		pos := types.Position{
			X: s.rng.Intn(types.BoardWidth),
			Y: s.rng.Intn(types.BoardHeight),
		}

		// Check if position is in avoid list
		conflict := false
		for _, avoidPos := range avoid {
			if pos.X == avoidPos.X && pos.Y == avoidPos.Y {
				conflict = true
				break
			}
		}

		if !conflict {
			return &types.Pellet{Position: pos}
		}
	}
}
