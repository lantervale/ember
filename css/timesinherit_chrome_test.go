//go:build chrome

package css_test

import (
	"encoding/json"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A child given inherit on one transition or animation longhand, or on the
// shorthand, reads each longhand as Chrome does: the inherited one from its
// parent, the others its own or initial (#1161).
func TestATimeLonghandInheritsOnItsOwnAsInChrome(t *testing.T) {
	const parentStyle = "transition: width 2s; animation: spin 3s"
	children := []string{
		"transition: inherit",
		"transition-property: inherit",
		"transition-duration: inherit",
		"transition-property: width, height; transition-duration: inherit",
		"animation-duration: inherit",
		"animation-name: inherit",
		"animation: inherit",
	}
	longhands := []string{"transition-property", "transition-duration", "animation-name", "animation-duration"}
	list, _ := json.Marshal(children)
	names, _ := json.Marshal(longhands)
	var want [][]string
	ask(t, geom.V2(400, 300), `
return `+string(list)+`.map(d => {
	const p = document.createElement("div");
	p.style.cssText = "`+parentStyle+`";
	const e = document.createElement("div");
	e.style.cssText = d;
	p.appendChild(e);
	document.body.appendChild(p);
	const cs = getComputedStyle(e);
	return `+string(names)+`.map(x => cs.getPropertyValue(x));
});`, &want)

	d := usual.Document()
	for _, declared := range children {
		child := html.Div(css.Style(declared))
		d.Body().Append(html.Div(css.Style(parentStyle), child))
	}
	d.Layout(geom.V2(400, 300))

	for i, parent := range d.Body().Children() {
		child := parent.Children()[0]
		for k, name := range longhands {
			got, _ := css.ComputedValue(d, child, name)
			if got != want[i][k] {
				t.Errorf("%s: %s reads %q, Chrome's %q", children[i], name, got, want[i][k])
			}
		}
	}
}
