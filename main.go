package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/yourusername/portalsnake/internal/animation"
	"github.com/yourusername/portalsnake/internal/coordinator"
	"github.com/yourusername/portalsnake/internal/input"
	"github.com/yourusername/portalsnake/internal/pellet"
	"github.com/yourusername/portalsnake/internal/portal"
	"github.com/yourusername/portalsnake/internal/render"
	"github.com/yourusername/portalsnake/internal/snake"
	"github.com/yourusername/portalsnake/internal/types"
)

func main() {
	// Initialize screen
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}
	defer screen.Fini()

	screen.Clear()

	// Initialize board size based on terminal dimensions
	termWidth, termHeight := screen.Size()
	types.InitBoard(termWidth-2, termHeight-2) // Subtract 2 for borders

	// Create channels
	moveCommands := make(chan types.MoveCommand, 10)
	collisions := make(chan types.CollisionEvent, 10)
	portalCmds := make(chan types.PortalCommand, 10)
	portalUpdates := make(chan *types.PortalPair, 10)
	spawnRequests := make(chan types.SpawnRequest, 10)
	pelletUpdates := make(chan *types.Pellet, 10)
	animFrames := make(chan types.AnimationFrame, 10)
	renderFrames := make(chan types.GameFrame, 10)
	inputEvents := make(chan types.InputEvent, 10)
	quit := make(chan bool, 10)

	// Create components
	snakeEngine := snake.NewEngine(moveCommands, collisions, quit)
	portalMgr := portal.NewManager(portalCmds, portalUpdates, quit)
	pelletSpawner := pellet.NewSpawner(spawnRequests, pelletUpdates, quit)
	animEngine := animation.NewEngine(animFrames, quit)
	renderer := render.NewRenderer(screen, renderFrames, quit)
	inputHandler := input.NewHandler(screen, portalCmds, inputEvents, quit)

	coord := coordinator.NewCoordinator(
		snakeEngine,
		moveCommands,
		collisions,
		portalCmds,
		portalUpdates,
		spawnRequests,
		pelletUpdates,
		animFrames,
		renderFrames,
		inputEvents,
		quit,
	)

	// Launch goroutines
	go snakeEngine.Run()
	go portalMgr.Run()
	go pelletSpawner.Run()
	go animEngine.Run()
	go renderer.Run()
	go inputHandler.Run()
	go coord.Run()

	// Wait for game to end
	<-coord.Done()

	// Cleanup - close quit channel to signal all goroutines
	close(quit)
}
