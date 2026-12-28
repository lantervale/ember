//go:build chrome

package layout_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/layout"
)

// Chrome writes the two dots a Greek letter gains as a mark of their own where the accent
// lost was one, and ember always writes the joined letter: the same text, once normalized.
func TestCaseChangesByLanguageAsInChrome(t *testing.T) {
	texts := layout.CasedByLanguage()
	doc := usual.Document()
	for _, c := range texts {
		transform := computed.TextTransform{Case: c.Case}
		doc.Body().Append(html.P(
			ui.Attr("lang", c.Lang),
			css.Style("text-transform: "+transform.String()),
			ui.Text(c.Text),
		))
	}

	out, err := uichrome.Eval(doc, geom.V2(600, 800), `return [...document.querySelectorAll("p")].map(p => p.innerText)`)
	require.NoError(t, err)
	var shown []string
	require.NoError(t, json.Unmarshal(out, &shown))

	require.Len(t, shown, len(texts))
	for i, c := range texts {
		chromes := norm.NFC.String(shown[i])
		ours := norm.NFC.String(c.Want)
		assert.Equal(t, chromes, ours, "%s in %q", c.Text, c.Lang)
	}
}
