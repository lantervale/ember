//go:build !darwin && !windows

package desktop

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

// canPopUp is false: Linux has no menu of the system's own ember can pop
// up, and the program draws its own.
const canPopUp = false

func (n *native) popUp([]popEntry, geom.Vec2, string) int { return -1 }

func heldNow(input.Key) bool { return false }

func buttonDownNow(input.MouseButton) bool { return false }
