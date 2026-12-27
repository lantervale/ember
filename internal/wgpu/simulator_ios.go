//go:build ios

package wgpu

/*
#include <TargetConditionals.h>

#if TARGET_OS_SIMULATOR
static int ember_simulator(void) { return 1; }
#else
static int ember_simulator(void) { return 0; }
#endif
*/
import "C"

// simulator reports whether this build runs in the iOS simulator, whose
// wgpu-native library is its own.
func simulator() bool { return C.ember_simulator() == 1 }
