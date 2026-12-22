package desktop

import "C"

import (
	"github.com/go-gl/glfw/v3.3/glfw"

	"github.com/lantervale/ember/internal/keytrace"
)

// wakeLoop wakes the loop out of its sleep. What AppKit hands the program
// off the loop's own events, a menu item chosen, a panel answered, a
// notification clicked, a file opened, calls it: AppKit may run them
// after the event that caused them was handled, or on a thread of its
// own, and a loop drawing on demand would otherwise wait for the next
// event to take them.
//
//nolint:gochecknoglobals // replaced by the tests, which run no GLFW
var wakeLoop = glfw.PostEmptyEvent

//export emberWakeLoop
func emberWakeLoop() { wakeLoop() }

//export emberTraceKey
func emberTraceKey(line *C.char) { keytrace.Printf("%s", C.GoString(line)) }
