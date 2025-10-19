# Portal Snake Bugfix Plan

## Overview
This plan addresses three critical issues:
1. Quit functionality not working (requires Ctrl-C instead of 'q')
2. No restart mechanism after game over
3. Grid size too small - should use standard terminal dimensions
4. Initial portal placement before movement starts

## Issues Identified

### Issue 1: Quit Functionality
**Location:** `internal/coordinator/coordinator.go:158`
**Problem:** When quit event is received, it sends to `c.quit` channel, which causes infinite loop because the channel send blocks waiting for main to drain it, but main is waiting on `coord.Done()`.
**Root Cause:** Circular dependency - coordinator tries to send quit signal but main is blocked waiting for coordinator to finish.

### Issue 2: No Restart Mechanism
**Problem:** When `gameOver` is set to true, game stops accepting movement but provides no way to restart.
**Missing:** No 'r' key handler to reset game state and restart.

### Issue 3: Grid Size Hardcoded
**Location:** `internal/types/types.go:135-136`
**Problem:** BoardWidth and BoardHeight are constants (40x20), too small for modern terminals.
**Solution:** Make dynamic based on terminal size, targeting ~80x24 for standard terminal.

### Issue 4: No Initial Portal Setup Phase
**Problem:** Game starts immediately with snake moving, giving user no time to place portals and learn controls.
**Missing:** Setup phase where user places both portals before movement begins.

## Implementation Plan

### Task 1: Fix Quit Functionality
**File:** `internal/coordinator/coordinator.go`
**Changes:**
- In `handleInput` function, instead of sending to `c.quit` channel, set a local quit flag
- On next tick in main loop, check quit flag and break cleanly
- Ensure `c.done <- true` is called before return

**File:** `main.go`
**Changes:**
- After `<-coord.Done()`, close quit channel instead of sending values
- This allows all goroutines to receive quit signal simultaneously

### Task 2: Add Restart Functionality
**File:** `internal/types/types.go`
**Changes:**
- Add "restart" to InputEvent type comment

**File:** `internal/input/handler.go`
**Changes:**
- Add 'r'/'R' key handler that sends restart event

**File:** `internal/coordinator/coordinator.go`
**Changes:**
- Add `restart()` method that:
  - Resets score to 0
  - Sets gameOver to false
  - Sets paused to false
  - Clears portals
  - Respawns pellet
  - Resets snake to initial state (requires new method on snake engine)
- Handle "restart" input event by calling `restart()`
- Display "Press R to Restart" message when game over

**File:** `internal/snake/engine.go`
**Changes:**
- Add `Reset()` method that recreates snake at starting position with length 3

**File:** `internal/render/renderer.go`
**Changes:**
- Update game over display to show "Press R to Restart, Q to Quit"

### Task 3: Dynamic Grid Sizing
**File:** `internal/types/types.go`
**Changes:**
- Remove `BoardWidth` and `BoardHeight` constants
- Add `var BoardWidth int` and `var BoardHeight int`
- Add `InitBoard(width, height int)` function to set these values

**File:** `main.go`
**Changes:**
- After screen initialization, get terminal dimensions with `screen.Size()`
- Calculate usable board size (subtract 2 for borders on each dimension)
- Call `types.InitBoard(width-2, height-2)` with terminal dimensions
- Cap maximum size at reasonable values (e.g., 200x100) for performance

**Files affected by dynamic board:**
- `internal/pellet/spawner.go` - already uses types.BoardWidth/BoardHeight
- `internal/snake/engine.go` - already uses types.BoardWidth/BoardHeight
- `internal/render/renderer.go` - already uses types.BoardWidth/BoardHeight
- All should work with dynamic values once initialized

### Task 4: Initial Portal Placement Phase
**File:** `internal/types/types.go`
**Changes:**
- Add `GamePhase` type: `const (PhaseSetup GamePhase = iota, PhaseRunning)`
- Add `Phase GamePhase` field to `GameFrame`

**File:** `internal/coordinator/coordinator.go`
**Changes:**
- Add `phase` field to Coordinator struct, initialize to `PhaseSetup`
- Add `portalsPlaced` counter (0-2)
- In `Run()`, don't spawn initial pellet in setup phase
- In ticker handler, only send move commands when `phase == PhaseRunning`
- When portal update received during setup:
  - Increment portalsPlaced counter
  - When portalsPlaced == 2, transition to `PhaseRunning` and spawn pellet
- Allow portal clearing during setup (resets counter to 0)
- Add phase to render frames

**File:** `internal/render/renderer.go`
**Changes:**
- When rendering setup phase, display:
  - "Setup Phase - Place Your Portals"
  - "Left-click drag: Blue portal"
  - "Right-click drag: Red portal"
  - "Portals placed: X/2"
- Don't display score during setup

**File:** `internal/coordinator/coordinator.go` (restart method)
**Changes:**
- When restarting, set phase back to `PhaseSetup`
- Reset portalsPlaced to 0

## Testing Checklist

### Quit Functionality
- [ ] Press 'q' during game - should quit cleanly
- [ ] Press 'Q' during game - should quit cleanly
- [ ] Press ESC during game - should quit cleanly
- [ ] Press Ctrl-C during game - should quit cleanly
- [ ] Verify no error messages or goroutine leaks on quit

### Restart Functionality
- [ ] Play until game over
- [ ] Press 'r' - game should restart with score 0
- [ ] Press 'R' after game over - should also restart
- [ ] Verify snake position resets to center
- [ ] Verify portals are cleared
- [ ] Verify new pellet spawns
- [ ] Restart during setup phase should work

### Grid Sizing
- [ ] Launch in default terminal - verify grid uses most of terminal
- [ ] Resize terminal and relaunch - verify grid adapts
- [ ] Grid should have 2-cell border on all sides
- [ ] Snake should spawn in center of new larger grid
- [ ] Collisions work at new boundaries

### Initial Portal Placement
- [ ] Launch game - snake should not move
- [ ] Display shows "Setup Phase" instructions
- [ ] Place blue portal - counter shows 1/2, snake still not moving
- [ ] Place red portal - counter shows 2/2, game starts
- [ ] Clear portals during setup - counter resets to 0/2
- [ ] Restart during running phase returns to setup
- [ ] Setup phase displays controls clearly

## Files Modified Summary

1. `internal/types/types.go` - Add dynamic board sizing, game phase, restart event
2. `internal/coordinator/coordinator.go` - Fix quit, add restart, add setup phase
3. `internal/input/handler.go` - Add restart key handler
4. `internal/snake/engine.go` - Add Reset() method
5. `internal/render/renderer.go` - Update displays for restart and setup phase
6. `main.go` - Fix quit handling, initialize dynamic board size

## Execution Notes

- Implement in order: Quit fix first (critical), then grid sizing, then setup phase, then restart
- Test each feature independently before moving to next
- Run full test suite after each task
- Verify no goroutine leaks with each change
