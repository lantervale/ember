// Package keytrace prints, under EMBER_TRACE_KEYS, each stage a key goes
// through on its way to a text field, with the time to the millisecond:
// for a shortcut that acts late.
package keytrace

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// on reports whether EMBER_TRACE_KEYS asks for the trace.
//
//nolint:gochecknoglobals // read once from the environment
var on = sync.OnceValue(func() bool { return os.Getenv("EMBER_TRACE_KEYS") != "" })

// On reports whether keys are traced.
func On() bool { return on() }

// Printf prints a line of the trace when keys are traced.
func Printf(format string, args ...any) {
	if !on() {
		return
	}
	stamp := time.Now().Format("15:04:05.000")
	line := fmt.Sprintf(format, args...)
	fmt.Fprintf(os.Stderr, "keys %s %s\n", stamp, line)
}
