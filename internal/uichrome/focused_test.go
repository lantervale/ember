//go:build chrome

package uichrome_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// The focus a script gives is seen in the styles read: what StylesFocused is for.
func TestAnElementAScriptFocusesIsReadFocused(t *testing.T) {
	fsys := fstest.MapFS{"t.css": {Data: []byte(`
.lb { color: rgb(1, 2, 3); }
.lb:focus { color: rgb(4, 5, 6); }
`)}}
	d := usual.Document(embercss.Stylesheet(fsys, "t.css"))
	d.Body().Append(html.Div(ui.Class("lb"), ui.Attr("tabindex", "0"), ui.Text("lb")))
	d.Layout(geom.V2(400, 300))

	styles := uichrome.StylesFocused(t, d, geom.V2(400, 300), []string{"color"}, `document.querySelector(".lb").focus();`)

	require.Len(t, styles, 3, "html, body and the div")
	assert.Equal(t, "rgb(4, 5, 6)", styles[2]["color"])
}
