//go:build chrome

package kit_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

// A copy of a sorted table header and of a glowing panel says the arrow's place and
// the shadow in words Chrome takes and writes the same.
func TestChromeKeepsTheStyleOfACopiedKit(t *testing.T) {
	title := html.Th(ui.Attr("aria-sort", "ascending"), ui.Text("Name"))
	cell := html.Tr(html.Td(ui.Text("Ember")))
	d := usual.Document(kit.Theme(), css.CSS("* { user-select: text; }"))
	d.Body().Append(
		kit.Table([]*ui.Node{title}, []*ui.Node{cell}),
		kit.Panel(ui.Class("kit-glow"), ui.Text("Glow")),
	)
	d.Layout(geom.V2(400, 400))
	require.True(t, d.SelectAll())

	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)
	copied, err := json.Marshal(d.SelectionHTML())
	require.NoError(t, err)
	var pasted struct{ Arrow, Glow string }
	session.Eval(`(html => {
		const page = new DOMParser().parseFromString(html, "text/html");
		return {
			arrow: page.querySelector("th").style.backgroundPosition,
			glow: page.querySelector(".kit-glow").style.boxShadow,
		};
	})(`+string(copied)+`)`, &pasted)

	assert.Equal(t, "right 10px center", pasted.Arrow)
	assert.Equal(t, "rgba(0, 0, 0, 0.45) 0px 0px 12px 4px", pasted.Glow)
	assert.Contains(t, d.SelectionHTML(), pasted.Glow)
}
