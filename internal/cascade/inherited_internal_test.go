package cascade

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// inheritedChanged reads what children inherit: the text group, the
// custom properties and the currentcolor flags of inherited colours;
// not the box or the look.
func TestInheritedChangedReadsWhatChildrenInherit(t *testing.T) {
	r := &restyler{}
	n := dom.NewElement(dom.Div)
	a := initialStyle()
	b := a.Clone()
	b.Margin.Top = computed.Px(7)
	b.Opacity = 0.5
	if r.inheritedChanged(n, a, b) {
		t.Error("a margin and an opacity are not inherited")
	}
	b = a.Clone()
	b.Color = color.Color{R: 1, A: 1}
	if !r.inheritedChanged(n, a, b) {
		t.Error("the colour is inherited")
	}
	b = a.Clone()
	b.Customs = computed.NewCustoms(map[string]any{"--x": "1"}, nil)
	if !r.inheritedChanged(n, a, b) {
		t.Error("a custom property is inherited")
	}
	b = a.Clone()
	b.CurrentColor |= computed.CaretCurrent
	if !r.inheritedChanged(n, a, b) {
		t.Error("a caret colour of currentcolor is inherited")
	}
	b = a.Clone()
	b.CurrentColor |= computed.BorderTopCurrent
	if r.inheritedChanged(n, a, b) {
		t.Error("a border colour of currentcolor is not inherited")
	}
}

// A longhand a sheet sets to inherit counts as inherited.
func TestInheritedChangedReadsALonghandASheetInherits(t *testing.T) {
	inheriting := style.Rule(selector.Class("x"), style.BorderTopWidth(style.Inherit))
	sheet, warns := SheetOf("t", inheriting)
	require.Empty(t, warns)

	r := &restyler{sheets: []*rules.Sheet{sheet}}
	n := dom.NewElement(dom.Div)
	a := initialStyle()
	b := a.Clone()
	b.BorderWidth.Top = 7
	if !r.inheritedChanged(n, a, b) {
		t.Error("the border width a sheet inherits is read")
	}
	b = a.Clone()
	b.BorderWidth.Left = 7
	if r.inheritedChanged(n, a, b) {
		t.Error("the border width no sheet inherits is not")
	}
}
