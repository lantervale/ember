package main

import "github.com/lantervale/ember/input"

// Act is what the player means to do, whatever button says it.
type Act int

const (
	Left Act = iota
	Right
	Up
	Down
	Pause
)

func (a Act) String() string {
	return [...]string{"left", "right", "up", "down", "pause"}[a]
}

func newControls() *input.Actions[Act] {
	return input.NewActions(
		input.Bind(Left, input.KeyLeft, input.KeyA, input.GamepadLeftStickLeft, input.GamepadLeft),
		input.Bind(Right, input.KeyRight, input.KeyD, input.GamepadLeftStickRight, input.GamepadRight),
		input.Bind(Up, input.KeyUp, input.KeyW, input.GamepadLeftStickUp, input.GamepadUp),
		input.Bind(Down, input.KeyDown, input.KeyS, input.GamepadLeftStickDown, input.GamepadDown),
		input.Bind(Pause, input.KeyEscape, input.GamepadStart),
	)
}
