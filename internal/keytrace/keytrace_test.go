package keytrace_test

import (
	"testing"

	"github.com/lantervale/ember/internal/keytrace"
)

func TestTheTraceIsOffUnlessAsked(t *testing.T) {
	if keytrace.On() {
		t.Skip("EMBER_TRACE_KEYS is set in this environment")
	}
	keytrace.Printf("never printed %d", 1)
}
