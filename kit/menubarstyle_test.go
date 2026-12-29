package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestTheTitleWhoseMenuIsOpenIsLit(t *testing.T) {
	menu := kit.Menu(kit.MenuItem("Save"))
	title := kit.MenuBarItem("File", menu)
	s := show(t, kit.MenuBar(title))
	atRest := computed(s, title, "background-color")

	title.SetAttr("aria-expanded", "true")
	menu.SetAttr("open", "")
	s.frames(1)

	assert.NotEqual(t, atRest, computed(s, title, "background-color"))
	assert.Equal(t, "#ffce76", computed(s, title, "color"))
	assert.Equal(t, "#f7efdd", computed(s, menu, "color"), "its menu keeps its own text")
}

func TestAHiddenMenuBarTakesNoRoom(t *testing.T) {
	bar := kit.MenuBar(kit.MenuBarItem("File", kit.Menu()))
	bar.SetAttr("hidden", "")
	show(t, bar)

	assert.Zero(t, dom.BorderBoxOf(bar))
}

func TestAProgramAlwaysChangesATitleUnderThePointer(t *testing.T) {
	paint := style.BackgroundColor(style.RGB(0, 0, 255))

	for name, by := range map[string]selector.Subject{
		"by a class":           selector.Class("mine"),
		"by the plainest rule": selector.Any(),
	} {
		t.Run(name, func(t *testing.T) {
			title := kit.MenuBarItem("File", kit.Menu())
			title.AddClass("mine")
			mine := style.Sheet("mine", style.Rule(by, paint))
			d := usual.Document(kit.Theme(), ui.Styles(mine))
			d.Body().Append(kit.MenuBar(title))
			uitest.Pin(d, title, dom.Hover)
			d.Layout(geom.V2(300, 300))

			value, _ := css.ComputedValue(d, title, "background-color")

			assert.Equal(t, "#0000ff", value)
		})
	}
}
