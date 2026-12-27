package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// A sheet that lands remakes the registry of properties; the elements under a
// parent that sets a registered property no child inherits keep the maps the
// earlier registry made for them, and the custom-property pass takes them
// after a flip as before the sheet landed.
func TestThePassTakesTheElementsAfterASheetLandedOnARegisteredPage(t *testing.T) {
	t.Parallel()
	srcs := []string{
		base,
		`@property --np { syntax: "<length>"; inherits: false; initial-value: 0px }`,
		`.section { --np: 5px } .note { margin: var(--gap, 1px) }`,
		narrow + `:root { --gap: 3px }` + closes,
	}
	var sheets []*Sheet
	for _, src := range srcs {
		s, warns := Parse("t.css", src, Browser())
		if len(warns) > 0 {
			t.Fatalf("parse: %s", warnings(warns))
		}
		sheets = append(sheets, s)
	}
	landed, _ := Parse("late.css", `.nobody { color: red }`, Browser())

	page := sheetPage(10)
	tr := NewTransitions()
	tr.SetMedia(smallScreen())
	tr.Compute(page, sheets)
	dom.Data(page).Dirty |= dom.DirtyStyle
	tr.Compute(page, append(sheets, landed))

	took := tr.Recustomed()
	if tr.SetMedia(wideScreen()) {
		dom.Data(page).Dirty |= dom.DirtyStyle
	}
	tr.Compute(page, append(sheets, landed))
	taken := tr.Recustomed() - took
	t.Logf("taken %d of %d", taken, len(elements(page)))
	if taken < 60 {
		t.Errorf("the pass took %d elements after the sheet landed, most of %d expected", taken, len(elements(page)))
	}
}
