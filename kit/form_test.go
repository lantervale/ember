package kit_test

import (
	"testing"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestAFormLinesItsLabelsAndFieldsUp(t *testing.T) {
	name, volume := kit.TextInput("Ayla"), kit.TextInput("0.6")
	music := kit.Check("On")
	sized := kit.TextInput("", css.Style("width: 90px"))
	rule := kit.Separator(kit.Divider())
	form := kit.Form(kit.Field("Name", name), kit.Field("Volume", volume), rule, kit.Field("Music", music),
		kit.Field("Seed", sized))
	css.SetStyle(form, "width: 320px")
	s := show(t, form)

	nameLabel, musicLabel := kit.FieldLabel(name), kit.FieldLabel(music)
	assert.Equal(t, "Name", nameLabel.Text())
	assert.InDelta(t, s.doc.BorderBox(nameLabel).X+s.doc.BorderBox(nameLabel).W,
		s.doc.BorderBox(musicLabel).X+s.doc.BorderBox(musicLabel).W, 0.01, "one label column")
	assert.Equal(t, s.doc.BorderBox(name).X, s.doc.BorderBox(music).X, "one field column")
	assert.InDelta(t, s.doc.BorderBox(form).X+s.doc.BorderBox(form).W, s.doc.BorderBox(name).X+s.doc.BorderBox(name).W,
		0.01, "fields stretch across their column")
	assert.Equal(t, s.doc.BorderBox(name).W, s.doc.BorderBox(volume).W)
	assert.Equal(t, float32(90), s.doc.BorderBox(sized).W, "a field with a width of its own keeps it")
	assert.InDelta(t, s.doc.BorderBox(form).W, s.doc.BorderBox(rule).W, 0.01, "a separator runs across the form")
	assert.Greater(t, s.doc.BorderBox(rule).Y, s.doc.BorderBox(volume).Y)

	kit.SetLabelWidth(form, 150)
	kit.SetFieldWidth(form, 120)
	s.frames(2)
	assert.GreaterOrEqual(t, s.doc.BorderBox(name).X-s.doc.BorderBox(form).X, float32(150),
		"the label column is at least 150 wide")
	assert.Equal(t, float32(120), s.doc.BorderBox(name).W, "fields take the form's field width")
	assert.Equal(t, float32(90), s.doc.BorderBox(sized).W)

	s.doc.Focus(name)
	s.frames(1)
	s.key(input.KeyTab)
	assert.True(t, s.doc.Focused(volume), "the focus goes row by row")
}

func TestAFormsFieldsAreNamedByTheirLabels(t *testing.T) {
	named := kit.TextInput("", ui.ID("player"))
	s := show(t,
		kit.Form(kit.Field("Name", kit.TextInput("Ayla")), kit.Field("Volume", kit.Slider(60)), kit.Field("Who", named)))
	_, all := s.auto.Snapshot("", "")
	byRole := map[string]automation.Element{}
	for _, e := range all {
		byRole[e.Role+"/"+e.Label] = e
	}
	name, ok := byRole[automation.RoleTextInput+"/Name"]
	assert.True(t, ok, "%v", all)
	assert.Contains(t, name.ID, "name")
	_, ok = byRole[automation.RoleSlider+"/Volume"]
	assert.True(t, ok, "%v", all)
	assert.Equal(t, "player", named.ID(), "a control keeps its own id")
	_, ok = byRole[automation.RoleTextInput+"/Who"]
	assert.True(t, ok, "%v", all)
}

func TestAFormOfNoSaidWidthHasALabelColumn(t *testing.T) {
	name := kit.TextInput("Ayla")
	form := kit.Form(kit.Field("Name", name))
	css.SetStyle(form, "width: 320px")
	show(t, form)

	label := dom.BorderBoxOf(kit.FieldLabel(name))
	field := dom.BorderBoxOf(name)

	assert.InDelta(t, label.Y+label.H/2, field.Y+field.H/2, 1, "the label and its field share a row")
	assert.GreaterOrEqual(t, field.X, label.X+label.W)
}
