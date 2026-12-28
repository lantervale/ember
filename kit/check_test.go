package kit_test

import (
	"testing"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACheckIsAToggleNamedByItsText(t *testing.T) {
	c := kit.Check("Solid", ui.Checked(true))
	s := show(t, c)
	e := s.element(t, "Solid")
	assert.Equal(t, automation.RoleToggle, e.Role)
	assert.Equal(t, true, e.Value)
	assert.ElementsMatch(t, []string{automation.ActPress, automation.ActSet}, e.Acts)
}

func TestClickingTheBoxOrItsTextTogglesIt(t *testing.T) {
	c := kit.Check("Solid")
	s := show(t, c)
	changes := watch[ui.Changed](s)
	box := kit.CheckBox(c)
	require.NotNil(t, box)
	s.click(box)
	assert.True(t, s.doc.Checked(box))
	s.clickAt(geom.V2(s.doc.BorderBox(c).X+s.doc.BorderBox(c).W-4, s.doc.BorderBox(c).Center().Y))
	assert.False(t, s.doc.Checked(box), "the text is its label")
	assert.Len(t, *changes, 2)
	assert.Same(t, box, (*changes)[0].Node)
}

func TestSpaceTogglesAFocusedCheck(t *testing.T) {
	c := kit.Check("Solid")
	s := show(t, c)
	s.doc.Focus(kit.CheckBox(c))
	s.frames(1)
	s.key(input.KeySpace)
	assert.True(t, s.doc.Checked(kit.CheckBox(c)))
}

func TestADisabledCheckNeverToggles(t *testing.T) {
	c := kit.Check("Solid", ui.Disabled())
	s := show(t, c)
	s.click(c)
	assert.False(t, s.doc.Checked(kit.CheckBox(c)))
	assert.False(t, s.element(t, "Solid").Enabled)
}

func TestACheckIsEmberUIsSixteenPointBoxAndItsText(t *testing.T) {
	c := kit.Check("Solid")
	l := kit.Label("Solid")
	show(t, c, l)
	box := dom.BorderBoxOf(kit.CheckBox(c))
	assert.Equal(t, float32(16), box.W)
	assert.Equal(t, float32(16), box.H)
	assert.InDelta(t, 16+8+dom.BorderBoxOf(l).W, dom.BorderBoxOf(c).W, 0.5, "the box, 8 points, then the text")
}
