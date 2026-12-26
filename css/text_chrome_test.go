//go:build chrome

package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestTextPropertiesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.caps { font-variant: small-caps; }
.mix { font-variant: slashed-zero all-petite-caps tabular-nums oldstyle-nums no-contextual common-ligatures; }
.none { font-variant: none; }
.asian { font-variant: ruby jis90 full-width; }
.pos { font-variant-position: super; font-variant-alternates: historical-forms; }
.font { font: italic small-caps bold 12px/1.5 Go; }
.reset { font-variant: tabular-nums; font: 14px Go; }
.longs { font-variant-caps: unicase; font-variant-numeric: ordinal diagonal-fractions proportional-nums; }
.back { font-variant: normal; }
.breaks { word-break: break-all; line-break: anywhere; tab-size: 3; }
.keep { word-break: keep-all; line-break: strict; tab-size: 2em; }
.word { word-break: break-word; line-break: loose; tab-size: 0; }
`))
	d.Body().Append(
		html.Div(ui.Class("caps"), ui.Text("small caps"), html.Span(ui.Text("inherited"))),
		html.Div(ui.Class("mix"), ui.Text("mixed")),
		html.Div(ui.Class("none"), ui.Text("none")),
		html.Div(ui.Class("asian"), ui.Text("east asian")),
		html.Div(ui.Class("pos"), ui.Text("position")),
		html.Div(ui.Class("font"), ui.Text("font shorthand")),
		html.Div(ui.Class("reset"), ui.Text("reset by font")),
		html.Div(ui.Class("longs"), ui.Text("longhands"), html.Span(ui.Class("back"), ui.Text("back to normal"))),
		html.Div(ui.Class("breaks"), ui.Text("breaks"), html.Span(ui.Text("inherited"))),
		html.Div(ui.Class("keep"), ui.Text("keeps"), html.Span(css.Style("font-size: 20px"), ui.Text("ems inherited"))),
		html.Div(ui.Class("word"), ui.Text("break-word")),
	)
	matchChrome(t, d)
}

func TestFeatureSettingsAndKerningMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.on { font-feature-settings: "smcp", "liga" 0, "salt" 2, "kern" off, "tnum" on; font-kerning: none; }
.back { font-feature-settings: normal; font-kerning: normal; }
.font { font-feature-settings: "smcp"; font-kerning: none; font: 14px Go; }
.twice { font-feature-settings: "liga" 0, "liga"; }
`))
	d.Body().Append(
		html.Div(ui.Class("on"), ui.Text("on"), html.Span(ui.Text("inherited")),
			html.Span(ui.Class("back"), ui.Text("back to normal"))),
		html.Div(ui.Class("font"), ui.Text("after the font shorthand")),
		html.Div(ui.Class("twice"), ui.Text("twice")),
	)
	matchChrome(t, d)
}
