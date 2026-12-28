package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramAlwaysChangesAFormAndItsFields(t *testing.T) {
	apart := style.Gap(style.Px(30))
	wide := style.Width(style.Px(90))
	mine := func(by selector.Subject, set style.Setting) ui.DocumentOption {
		return ui.Styles(style.Sheet("mine", style.Rule(by, set)))
	}
	for name, by := range map[string]selector.Subject{
		"by a class":           selector.Class("mine"),
		"by the plainest rule": selector.Any(),
	} {
		t.Run(name, func(t *testing.T) {
			field := kit.TextInput("Ayla", ui.Class("mine"))
			form := kit.Form(kit.Field("Name", field))
			form.AddClass("mine")

			gaps := usual.Document(kit.Theme(), mine(by, apart))
			gaps.Body().Append(form)
			gaps.Layout(geom.V2(400, 300))
			gap, _ := css.ComputedValue(gaps, form, "row-gap")
			assert.Equal(t, "30px", gap)

			widths := usual.Document(kit.Theme(), mine(by, wide))
			widths.Body().Append(form)
			widths.Layout(geom.V2(400, 300))
			assert.Equal(t, float32(90), dom.BorderBoxOf(field).W, "the field's width")
		})
	}
}

func TestAFieldOutOfAFormKeepsItsWidth(t *testing.T) {
	field := kit.TextInput("Ayla")
	show(t, kit.Column(kit.AlignStart(), kit.Field("Name", field)))

	assert.Equal(t, float32(200), dom.BorderBoxOf(field).W)
}

func TestAChoiceInAFormIsAsWideAsItsItemsUnlessItFills(t *testing.T) {
	items := func() []*ui.Node { return []*ui.Node{kit.Label("one"), kit.Label("two")} }
	plain, filling := kit.Choice(0, items()), kit.Choice(0, items(), kit.Fill())
	form := kit.Form(kit.Field("Plain", plain), kit.Field("Filling", filling))
	css.SetStyle(form, "width: 320px")
	show(t, form)

	right := dom.BorderBoxOf(form).X + dom.BorderBoxOf(form).W
	assert.Less(t, dom.BorderBoxOf(plain).X+dom.BorderBoxOf(plain).W, right-50)
	assert.InDelta(t, right, dom.BorderBoxOf(filling).X+dom.BorderBoxOf(filling).W, 0.01)
}

func TestAHiddenFormOrRowDoesNotShow(t *testing.T) {
	form, row := kit.Form(kit.Field("Name", kit.TextInput(""))), kit.Field("Name", kit.TextInput(""))
	for name, n := range map[string]*ui.Node{"a form": form, "a row": row} {
		t.Run(name, func(t *testing.T) {
			n.SetAttr("hidden", "")
			s := show(t, n)

			assert.Equal(t, "none", computed(s, n, "display"))
		})
	}
}
