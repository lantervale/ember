// A first 2D game: Lantern, a hero with a light who picks up coins in the dark.
// The hero walks with the keys or a pad in a level drawn in Tiled, stopped by its
// walls; Escape or Start opens a pause menu from the kit. The art and the sound
// are made for this example.
//
//	go run ./examples/63-first-2d-game
package main

import "log"

func main() {
	g, err := newGame()
	if err != nil {
		log.Fatal(err)
	}
	g.world.MustRun()
}
