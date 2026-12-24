package css //nolint:testpackage // uses the package's unexported test helpers (el, page, sheet, styleOf)

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAppRegionDragHoldsWhatIsInItUntilNoDragTakesItBack(t *testing.T) {
	inner, back, deep := el(dom.Span, "inner"), el(dom.Div, "back"), el(dom.Span, "deep")
	back.Append(deep)
	bar := el(dom.Div, "bar")
	bar.Append(inner, back)
	plain := el(dom.Div, "plain")
	root := page(bar, plain)
	cascade.Compute(root, []*Sheet{sheet(t, `#bar { app-region: drag } #back { app-region: no-drag }`)})
	if styleOf(bar).AppRegion != computed.AppRegionDrag || styleOf(inner).AppRegion != computed.AppRegionDrag {
		t.Error("drag, and what is in it with it")
	}
	if styleOf(back).AppRegion != computed.AppRegionNoDrag || styleOf(deep).AppRegion != computed.AppRegionNoDrag {
		t.Error("no-drag takes its box out, and what is in it")
	}
	if styleOf(plain).AppRegion != computed.AppRegionNone {
		t.Error("none is the initial value")
	}
}

func TestAppRegionIsReadPlainAndAsWebkits(t *testing.T) {
	_, warns := Parse("t.css", "p { app-region: drag; app-region: no-drag; app-region: none }")
	if len(warns) != 0 {
		t.Errorf("app-region: %s", warnings(warns))
	}
	if _, warns = Parse("t.css", "p { app-region: move }"); len(warns) != 1 {
		t.Errorf("app-region: move gave %d warnings, want 1", len(warns))
	}
	s, warns := Parse("t.css", "p { -webkit-app-region: drag }", Browser())
	if len(warns) != 0 || len(s.Rules) != 1 || s.Rules[0].Declarations()[0].Name() != "app-region" {
		t.Errorf("-webkit-app-region: %s", warnings(warns))
	}
}
