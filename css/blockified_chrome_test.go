//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
)

// Chrome writes the blockified display of a positioned, floated or item box and of
// its ::before, and the declared one where nothing blockifies.
func TestABlockifiedDisplayReadsAsChromeWrites(t *testing.T) {
	d, named := blockifiedPage()
	keys := []string{"abs", "fixed", "float", "flex", "grid", "relative", "cell", "item-inline", "item-inline-grid",
		"item-cell", "item-inline-table", "pseudo-abs", "pseudo-float"}
	classes, _ := json.Marshal(keys)
	raw, err := uichrome.Eval(d, geom.V2(400, 300), fmt.Sprintf(`
return Object.fromEntries(%s.map(c => {
	const e = document.querySelector("." + c);
	return [c, [getComputedStyle(e).display, getComputedStyle(e, "::before").display]];
}));`, classes))
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][2]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		element, _ := css.ComputedValue(d, named[key], "display")
		before, _ := css.ComputedPseudoValue(d, named[key], "before", "display")
		if element != want[key][0] {
			t.Errorf(".%s display: ember %q, Chrome %q", key, element, want[key][0])
		}
		if before != want[key][1] {
			t.Errorf(".%s::before display: ember %q, Chrome %q", key, before, want[key][1])
		}
	}
}
