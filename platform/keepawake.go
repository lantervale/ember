package platform

import "github.com/lantervale/ember/world"

// KeepAwake keeps the display awake while it is held and in the World,
// and the program has a window: a game played with a gamepad touches
// neither keyboard nor mouse, and the display would dim and sleep. It is
// an entity:
//
//	awake := platform.NewKeepAwake("Playing")
//	w.AddEntity(awake)
//
// Removing it, SetHeld(false), the last window closing and the program
// ending each give the display back. Nothing is asked of the system in a
// test, a hidden run or a capture.
type KeepAwake struct {
	*world.BasicEntity
	reason string
	held   bool
}

// Awakening is any entity that keeps the display awake.
type Awakening interface {
	world.BasicFace
	GetKeepAwake() *KeepAwake
}

// NewKeepAwake returns a held request, its reason what the system shows
// the user who asks why the display stays on.
func NewKeepAwake(reason string) *KeepAwake {
	return &KeepAwake{
		BasicEntity: world.NewBasic(),
		reason:      reason,
		held:        true,
	}
}

func (a *KeepAwake) GetKeepAwake() *KeepAwake { return a }

// Reason is what the system shows the user who asks why the display stays
// on.
func (a *KeepAwake) Reason() string { return a.reason }

// Held is whether the request keeps the display awake while it is in the
// World.
func (a *KeepAwake) Held() bool { return a.held }

// SetHeld holds the request or lets it go, from the next frame.
func (a *KeepAwake) SetHeld(held bool) { a.held = held }
