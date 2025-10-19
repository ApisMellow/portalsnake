# Portal Snake

A terminal-based snake game with Portal-style teleportation mechanics.

## Features

- Auto-moving snake with rainbow colors
- Place portals using mouse drag gestures (left=blue, right=red)
- Bidirectional teleportation between portal pairs
- Animated spinning pellets
- Classic snake gameplay with portal twist

## Controls

- **Left-click drag**: Place blue portal with exit direction
- **Right-click drag**: Place red portal with exit direction
- **C key**: Clear all portals
- **P key**: Pause game
- **Q key**: Quit game

## Build & Run

```bash
go build -o portalsnake
./portalsnake
```

## Requirements

- Go 1.21+
- Terminal with mouse support
