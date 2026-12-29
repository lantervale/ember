//go:build chrome

package ui_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnElementThatIsMoreThanItsContentsHidesAsInChrome asks for display: contents on
// elements of each kind: those CSS Display 3 calls unusual show nothing then, not even
// what they hold.
func TestAnElementThatIsMoreThanItsContentsHidesAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`.contents { display: contents; }`))
	unusual := []dom.Tag{
		dom.Select, dom.Input, dom.Textarea, dom.Img, dom.Canvas, dom.Iframe, dom.Progress, dom.Meter, dom.Br, dom.Svg,
	}
	usualOnes := []dom.Tag{dom.Div, dom.Span, dom.Button, dom.Option, dom.Legend, dom.Fieldset, dom.Label}
	var nodes []*ui.Node
	for _, tag := range append(unusual, usualOnes...) {
		n := dom.NewElement(tag)
		if tag != dom.Br && tag != dom.Img && tag != dom.Input {
			n.Append(dom.NewText("held"))
		}
		nodes = append(nodes, n)
	}
	for _, name := range []string{"video", "audio", "object", "embed", "wbr", "my-own"} {
		n := dom.NewNamedElement(name)
		if name != "embed" && name != "wbr" {
			n.Append(dom.NewText("held"))
		}
		nodes = append(nodes, n)
	}
	var ids []string
	for _, n := range nodes {
		n.SetAttr("id", n.TagName())
		n.AddClass("contents")
		ids = append(ids, n.ID())
		d.Body().Append(html.Div(n))
	}

	size := geom.V2(400, 900)
	js, err := json.Marshal(ids)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, size, `return `+string(js)+`.map(id => {
		const e = document.getElementById(id);
		const shows = e.parentElement.getBoundingClientRect().height > 0;
		return getComputedStyle(e).display + (shows ? " shows" : " hides");
	});`)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)
	for i, n := range nodes {
		got, _ := css.ComputedValue(d, n, "display")
		if d.BorderBox(n.Parent()).H > 0 {
			got += " shows"
		} else {
			got += " hides"
		}
		assert.Equal(t, want[i], got, ids[i])
	}
}
