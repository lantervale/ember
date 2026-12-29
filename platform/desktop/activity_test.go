package desktop //nolint:testpackage // white-box: asks the driver without a window

import (
	"slices"
	"testing"
)

func TestOnlyAScriptedRunAsksNotToBeSlowed(t *testing.T) {
	for scripted, want := range map[bool][]string{true: {"begin", "end"}, false: nil} {
		var asked []string
		d := &driver{
			scripted: scripted,
			activity: func(string) func() {
				asked = append(asked, "begin")
				return func() { asked = append(asked, "end") }
			},
		}

		end := d.unslowed()
		end()

		if !slices.Equal(asked, want) {
			t.Errorf("a run scripted %v asked %v, want %v", scripted, asked, want)
		}
	}
}
