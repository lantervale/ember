//go:build !ios && !js

package wgpu

// simulator reports whether this build runs in the iOS simulator: only an
// iOS build can.
func simulator() bool { return false }
