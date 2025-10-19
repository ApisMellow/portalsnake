package portal

import (
	"github.com/yourusername/portalsnake/internal/types"
)

type Manager struct {
	portals  *types.PortalPair
	commands chan types.PortalCommand
	updates  chan *types.PortalPair
	quit     chan bool
}

func NewManager(commands chan types.PortalCommand, updates chan *types.PortalPair, quit chan bool) *Manager {
	return &Manager{
		portals:  &types.PortalPair{},
		commands: commands,
		updates:  updates,
		quit:     quit,
	}
}

func (m *Manager) Run() {
	for {
		select {
		case cmd := <-m.commands:
			m.processCommand(cmd)
			m.updates <- m.portals
		case <-m.quit:
			return
		}
	}
}

func (m *Manager) processCommand(cmd types.PortalCommand) {
	switch cmd.Action {
	case types.PortalPlace:
		portal := &types.Portal{
			Position: cmd.Position,
			ExitDir:  cmd.ExitDir,
			Color:    cmd.Color,
		}

		if cmd.Color == types.ColorRed {
			m.portals.Red = portal
		} else {
			m.portals.Blue = portal
		}

	case types.PortalClear:
		m.portals.Red = nil
		m.portals.Blue = nil
	}
}

func (m *Manager) GetPortals() *types.PortalPair {
	return m.portals
}
