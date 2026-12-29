package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAScriptAnswersForItsStyle asks for the style of a script, which has none in the page:
// what its rules and its parent give it, as Chrome's getComputedStyle does.
func TestAScriptAnswersForItsStyle(t *testing.T) {
	d := usual.Document(
		ui.BrowserSheets(),
		css.CSS(`
			.box { color: rgb(255 0 0); }
			script { width: 10px; }
			script.wide { width: 20px; }
			.shown { display: block; }
		`),
	)
	script := dom.NewElementNS("http://www.w3.org/1999/xhtml", "script")
	ui.Text("run()").Apply(script)
	box := ui.Element("x-box", ui.Class("box"), script)
	d.Body().Append(box)
	d.Layout(geom.V2(400, 300))
	asked := func(name string) string {
		value, _ := css.ComputedValue(d, script, name)

		return value
	}

	assert.Equal(t, "none", asked("display"))
	assert.Equal(t, "#ff0000", asked("color"), "from its parent")
	assert.Equal(t, "10px", asked("width"))

	script.AddClass("wide")
	assert.Equal(t, "20px", asked("width"), "after a change, with no frame between")

	script.AddClass("shown")
	assert.Equal(t, "block", asked("display"), "what the page says, though it is not drawn")

	box.RemoveClass("box")
	assert.NotEqual(t, "#ff0000", asked("color"))

	d.Layout(geom.V2(400, 300))
	assert.Zero(t, d.BorderBox(script))
}
