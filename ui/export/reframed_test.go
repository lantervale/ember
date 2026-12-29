package export_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/export"
)

func TestAnExportedControlSaysWhetherThePageFramesIt(t *testing.T) {
	d := usual.Document(embercss.CSS(".framed { background-color: white }"))
	framed, plain := html.Input(), html.Input()
	framed.SetAttr("id", "framed")
	framed.AddClass("framed")
	plain.SetAttr("id", "plain")
	d.Body().Append(framed, plain)
	d.Layout(geom.V2(400, 300))

	var written strings.Builder
	require.NoError(t, export.Write(&written, d))
	page := written.String()

	assert.Regexp(t, `<input[^>]*id="framed"[^>]*data-ember-reframed`, page)
	assert.NotRegexp(t, `<input[^>]*id="plain"[^>]*data-ember-reframed`, page)
	assert.Contains(t, page, "input:not([data-ember-bare], [data-ember-reframed])")
}
