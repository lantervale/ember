package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A value read after a change anywhere of the page, nothing laid out between, is the one
// the page has then, though the change is below the element or beside it.
func TestAValueReadFollowsAChangeBelowAndBeside(t *testing.T) {
	const values = "{ opacity: 0.5; --v: changed; width: 70px; }"
	cases := map[string]struct {
		rule         string
		change, read int
	}{
		"a child":                         {"p:has(.on)", 1, 0},
		"the next sibling":                {"b:has(+ .on)", 2, 1},
		"the sibling before":              {".on + b", 1, 2},
		"the place among those of a kind": {"b:nth-child(1 of :not(.on))", 1, 2},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document(css.CSS("p, b { opacity: 1; --v: first; width: 10px; }\n" + c.rule + values))
			first, second := html.B(), html.B()
			parent := html.P(first, second)
			doc.Body().Append(parent)
			doc.Layout(geom.V2(400, 300))
			nodes := []*ui.Node{parent, first, second}
			read := func(property string) string {
				value, _ := css.ComputedValue(doc, nodes[c.read], property)

				return value
			}
			for _, property := range []string{"opacity", "--v", "min-width"} {
				read(property)
			}

			nodes[c.change].AddClass("on")
			assert.Equal(t, "changed", read("--v"))
			assert.Equal(t, "0.5", read("opacity"))

			nodes[c.change].RemoveClass("on")
			assert.Equal(t, "1", read("opacity"), "taken back")
			nodes[c.change].AddClass("on")
			assert.Equal(t, "0.5", read("opacity"), "and set again")
		})
	}
}
