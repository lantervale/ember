package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestPreservedSpacesEndingTheContentTakeRoom(t *testing.T) {
	pre := func(st *computed.Computed) { st.Display, st.WhiteSpace = computed.Block, computed.Pre }
	sizes := map[string]geom.Vec2{
		"HH   ":     geom.V2(50, 10),
		"   ":       geom.V2(30, 10),
		"HH\n   ":   geom.V2(30, 20),
		"HH\n   \n": geom.V2(30, 20),
	}
	for s, want := range sizes {
		p := el(dom.Pre, pre, text(s))
		f := el(dom.Div, func(st *computed.Computed) { st.Display, st.Float = computed.Block, computed.FloatLeft }, p)
		tr := lay(el(dom.Div, block, f), 400)
		assert.Equal(t, want, tr.Of[p].Size, "%q", s)
	}
}

func TestSpacesThatWrapOrCollapseStillHangAtTheContentsEnd(t *testing.T) {
	cases := []struct {
		ws   computed.WhiteSpace
		want string
	}{
		{computed.Normal, "HH"},
		{computed.PreWrap, "HH   "},
		{computed.PreLine, "HH"},
		{computed.NoWrapSpace, "HH"},
	}
	for _, c := range cases {
		p := el(dom.P, func(st *computed.Computed) { st.Display, st.WhiteSpace = computed.Block, c.ws }, text("HH   "))
		f := el(dom.Div, func(st *computed.Computed) { st.Display, st.Float = computed.Block, computed.FloatLeft }, p)
		tr := lay(el(dom.Div, block, f), 400)
		assert.Equal(t, []string{c.want}, lines(tr.Of[p]), "white-space %v", c.ws)
	}
}
