package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func TestAPartOfOneCheckIsReadAndSetAsItsCheck(t *testing.T) {
	for name, part := range map[string]*ui.Node{
		"switch": kit.Switch("Music"),
		"check":  kit.Check("Music"),
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, part)

			s.doc.SetChecked(part, true)
			s.frames(2)

			assert.True(t, s.doc.Checked(part))
			assert.Equal(t, true, s.element(t, "Music").Value, "it is drawn checked")
		})
	}
}

func TestATableIsReadAndSetAsItsGrid(t *testing.T) {
	table := kit.Table(
		[]*ui.Node{kit.TableColumn("Name", kit.Sortable())},
		[]*ui.Node{kit.TableRow("one"), kit.TableRow("two")},
	)
	s := show(t, table)

	s.doc.SetSelected(table, 1)

	assert.Equal(t, 1, s.doc.Selected(table))
	assert.Equal(t, 1, s.doc.Selected(kit.TableGrid(table)))
}

func TestASearchFieldAndARowOfAFormAreReadAndSetAsTheirField(t *testing.T) {
	for name, part := range map[string]*ui.Node{
		"search": kit.SearchField("Search"),
		"field":  kit.Field("Name", kit.TextInput("")),
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t, part)

			s.doc.SetValue(part, "Ada")

			assert.Equal(t, "Ada", s.doc.Value(part))
		})
	}
}

func TestAPartOfTwoChecksIsNeither(t *testing.T) {
	first := kit.Switch("Music")
	second := kit.Switch("Sound")
	both := kit.Row(first, second)
	s := show(t, both)

	s.doc.SetChecked(both, true)

	assert.False(t, s.doc.Checked(both))
	assert.False(t, s.doc.Checked(first))
	assert.False(t, s.doc.Checked(second))
}
