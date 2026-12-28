package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Cards that float with white space between them are in the order of the document already:
// paint has nothing to compare.
func TestFloatsStandAheadOnlyOfWhatTheDocumentHasBeforeThem(t *testing.T) {
	floats := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Float = computed.FloatLeft
	}
	placed := func(st *computed.Computed) {
		st.Display = computed.Block
		st.Position = computed.Absolute
	}
	for name, c := range map[string]struct {
		before []*dom.Node
		ahead  bool
	}{
		"nothing":               {before: nil},
		"white space":           {before: []*dom.Node{text("\n")}},
		"an element out of it":  {before: []*dom.Node{el(dom.Div, placed)}, ahead: true},
		"a text and its spaces": {before: []*dom.Node{text("some text ")}, ahead: true},
	} {
		t.Run(name, func(t *testing.T) {
			holder := el(dom.Div, block, c.before...)
			holder.Append(el(dom.Div, floats))

			tr := lay(holder, 200)

			assert.Equal(t, c.ahead, tr.Of[holder].FloatsAhead)
		})
	}
}
