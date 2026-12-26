//go:build chrome

package css_test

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
	"github.com/lantervale/ember/ui/style"
)

// Chrome works each transform written in Go out as ember does, on a box whose
// percentages differ along its two sides. That it writes their text back the same is
// TestChromeTakesTheGradientsTurnsAndAreasWrittenInGo's.
func TestATransformWrittenInGoIsComputedAsInChrome(t *testing.T) {
	declarations := transformDeclarations()
	texts := make([]string, 0, len(declarations))
	for text := range declarations {
		texts = append(texts, text)
	}
	asked, err := json.Marshal(texts)
	require.NoError(t, err)

	var want map[string]string
	ask(t, geom.V2(400, 300), `
const read = {};
for (const text of `+string(asked)+`) {
	const box = document.createElement("div");
	box.style.cssText = "width: 100px; height: 40px; font-size: 10px; " + text;
	document.body.appendChild(box);
	read[text] = getComputedStyle(box).getPropertyValue(text.split(":")[0]);
}
return read;`, &want)

	for text, declaration := range declarations {
		box := html.Div(
			ui.Styled(style.Width(style.Px(100))),
			ui.Styled(style.Height(style.Px(40))),
			ui.Styled(style.FontSize(style.Px(10))),
			ui.Styled(declaration),
		)
		doc := usual.Document()
		doc.Body().Append(box)
		doc.Layout(geom.V2(400, 300))

		got, _ := css.ComputedValue(doc, box, declaration.Name())
		assert.Equal(t, want[text], got, text)
	}
}

// Chrome takes none of the transforms a sheet drops.
func TestChromeTakesNoTransformASheetDrops(t *testing.T) {
	server, _ := uichrome.Serve(t, usual.Document(), nil, 0)
	session := uichrome.Open(t, server.URL, geom.V2(200, 200), 1)

	for _, text := range []string{
		"transform: rotate(calc(0))",
		"transform: translateX(calc(0))",
		"transform: translate(1px, calc(0))",
		"transform: translateZ(50%)",
		"transform: translateZ(calc(50% + 1px))",
		"transform: translate3d(50%, 1px, 50%)",
		"transform: scaleX(NaN)",
		"transform: matrix(1, 0, 0, 1, infinity, 0)",
		"translate: auto 1px",
		"translate: 1px 1px 50%",
		"rotate: calc(0)",
		"rotate: NaN 0 0 90deg",
		"scale: 1 -infinity",
		"transform-origin: auto 50%",
	} {
		name, value := nameAndValue(t, text)

		assert.False(t, session.Takes(name, value), text)
	}
}
