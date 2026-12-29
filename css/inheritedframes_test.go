package css_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// widthsByPercent are keyframes that give --u another width each percent.
func widthsByPercent() string {
	const percents = 100

	var frames strings.Builder
	for percent := range percents {
		fmt.Fprintf(&frames, "%d%% { --u: %dpx; }\n", percent, percent+1)
	}

	return "@keyframes widths {\n" + frames.String() + "}\n"
}

// shownCustom is the custom property name as the first element of tag shows it.
func shownCustom(t *testing.T, d *ui.Document, tag, name string) string {
	t.Helper()
	var shown *dom.Node
	dom.Walk(d.HTML(), func(n *dom.Node) bool {
		if shown == nil && dom.TagOf(n).String() == tag {
			shown = n
		}

		return shown == nil
	})
	require.NotNil(t, shown)

	custom, _ := dom.Data(shown).Shown.Customs.Get(name)
	text, _ := custom.Value.(string)

	return text
}

// A parent with a property that does not inherit gives its children a copy of its values
// that no style holds, whose memory a later frame uses again: what is kept for the
// children must not take the new values for the old.
func TestAChildFollowsAnAnimatedCustomPropertyOnEveryFrame(t *testing.T) {
	const frames, collectEvery = 600, 3

	d := usual.Document()
	css.AddSheet(d, widthsByPercent()+`
@property --own { syntax: "<length>"; inherits: false; initial-value: 0px; }
.g { --own: 5px; animation: widths 100s linear infinite; }
.g span { --u: inherit; width: var(--u); }
`)
	d.Body().Append(
		html.Div(
			ui.Class("g"),
			html.Span(ui.Text("x")),
		),
	)
	tr := css.NewTransitions()
	tr.Compute(d.HTML(), d.Sheets())

	for frame := range frames {
		tr.Step(1)
		tr.Compute(d.HTML(), d.Sheets())
		if frame%collectEvery == 0 {
			runtime.GC()
		}

		parent := shownCustom(t, d, "div", "--u")
		child := shownCustom(t, d, "span", "--u")
		require.NotEmpty(t, parent)
		if !assert.Equal(t, parent, child, "frame %d", frame) {
			return
		}
	}
}
