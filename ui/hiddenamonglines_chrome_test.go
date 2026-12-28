//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAHiddenElementAmongLinesIsNotThere stands hidden elements among words, in a block that
// holds other blocks, floats and placed elements too.
func TestAHiddenElementAmongLinesIsNotThere(t *testing.T) {
	const sheet = `
		.page { width: 300px; font: 16px/20px "Go"; }
		.word, .box { background: #eee; }
		.box { display: inline-block; width: 30px; height: 14px; }
		.block { height: 6px; }
		.float { float: left; width: 20px; height: 10px; }
		.out { position: absolute; width: 5px; height: 5px; }
		.gone { display: none; }
	`
	shapes := []string{
		"word gone word block", "block word gone word", "word gone gone word block word", "gone word block",
		"word gone block", "word block gone", "box gone box block", "word gone box gone word block",
		"word gone float word block", "float gone word block", "word gone out word block", "out gone word block word",
		"block gone block", "word gone word",
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var asked []*ui.Node
	for _, shape := range shapes {
		page := html.Div(ui.Class("page"))
		names, asked = append(names, shape), append(asked, page)
		for i, kind := range strings.Fields(shape) {
			made := html.Div(ui.Class(kind))
			if kind == "word" {
				made = html.Span(ui.Class(kind), ui.Text("word "))
			}
			page.Append(made)
			names, asked = append(names, fmt.Sprintf("%s, %d", shape, i)), append(asked, made)
		}
		d.Body().Append(page)
	}
	size := geom.V2(400, 1000)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page, .page > *")].map(n => {
		const at = n.getBoundingClientRect();
		return [at.x, at.y, at.width, at.height];
	});`)
	require.NoError(t, err)
	var want [][4]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	require.Len(t, want, len(asked))
	for i, n := range asked {
		at := d.BorderBox(n)
		got := [4]float32{at.X, at.Y, at.W, at.H}
		assert.InDeltaSlice(t, want[i][:], got[:], 0.1, names[i])
	}
}
