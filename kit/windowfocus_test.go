package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func TestAModalWindowOpensOnItsFirstField(t *testing.T) {
	for _, c := range []struct {
		name   string
		window func() *ui.Node
	}{
		{"a field after buttons", func() *ui.Node {
			return kit.Window("Name", kit.Toolbar(kit.Button("Save")), kit.TextInput("Ayla", ui.ID("want")), kit.Button("Close"))
		}},
		{"a check", func() *ui.Node {
			return kit.Window("Grid", kit.Button("Reset"), kit.Check("Grid", ui.ID("want")))
		}},
		{"no field", func() *ui.Node {
			return kit.Window("Sure?", kit.Button("Yes", ui.ID("want")), kit.Button("No"))
		}},
		{"autofocus", func() *ui.Node {
			return kit.Window("Name", kit.TextInput("Ayla"), kit.Button("Close", ui.ID("want"), ui.Attr("autofocus", "")))
		}},
		{"a field that is off", func() *ui.Node {
			return kit.Window("Name", kit.TextInput("Ayla", ui.Disabled()), kit.TextInput("Bryn", ui.ID("want")))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.window()
			s := show(t, w)
			s.doc.ShowModal(w)
			s.frames(3)

			focused := s.doc.FocusedElement()

			if assert.NotNil(t, focused) {
				assert.Equal(t, "want", focused.ID())
			}
		})
	}
}

func TestAModalWindowWithNothingButItsLightsHoldsTheFocus(t *testing.T) {
	w := kit.Window("About", kit.Label("ember"))
	s := show(t, w)
	s.doc.ShowModal(w)
	s.frames(3)

	focused := s.doc.FocusedElement()

	assert.NotNil(t, focused, "its close light, the only control")
}
