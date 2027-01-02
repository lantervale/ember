package desktop //nolint:testpackage // reads the bar plan the darwin glue draws

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/platform/menu"
)

func TestAProgramsAboutTakesThePlaceOfTheStandardOne(t *testing.T) {
	var opened int
	about := menu.NewItem("About this light",
		menu.WithRole(menu.About),
		menu.Action(func() { opened++ }),
	)
	program := menu.New("",
		menu.Submenu("File"),
		menu.Submenu("Help",
			menu.NewItem("Guide"),
			menu.Separator(),
			about,
		),
	)

	bar := macBar("Light", program)

	assert.Equal(t, []string{"Light", "File", "Edit", "Help", "Window"}, titles(bar))
	assert.Equal(t, []string{"Guide"}, titles(bar[3].submenu), "nor the line above it")
	app := bar[0].submenu
	want := []string{"About this light", "-", "Hide Light", "Hide Others", "Show All", "-", "Quit Light"}
	assert.Equal(t, want, titles(app))
	assert.Empty(t, app[0].selector)
	require.Same(t, about, app[0].chosen.item)
	app[0].chosen.item.Activate()
	assert.Equal(t, 1, opened)
}

func TestAnAboutWithNoActionOpensTheStandardPanel(t *testing.T) {
	about := menu.NewItem("About this light", menu.WithRole(menu.About))
	program := menu.New("", menu.Submenu("Help", about))

	app := macBar("Light", program)[0].submenu

	assert.Equal(t, "About this light", app[0].title)
	assert.Equal(t, "orderFrontStandardAboutPanel:", app[0].selector)
}

func TestAProgramWithNoAboutKeepsTheStandardOne(t *testing.T) {
	program := menu.New("", menu.Submenu("Help", menu.Separator(), menu.NewItem("Guide")))

	bar := macBar("Light", program)

	assert.Equal(t, "About Light", bar[0].submenu[0].title)
	assert.Equal(t, "orderFrontStandardAboutPanel:", bar[0].submenu[0].selector)
	assert.Equal(t, []string{"-", "Guide"}, titles(bar[2].submenu), "its menus stay as written")
}

func TestAMenuOfAboutAloneLeavesTheMacBar(t *testing.T) {
	more := menu.Submenu("More", menu.NewItem("About this light", menu.WithRole(menu.About)))
	tests := map[string]struct {
		help *menu.Item
		want []string
	}{
		"in the menu":  {help: menu.Submenu("Help", more.Submenu().Items()...), want: []string{"Light", "Edit", "Window"}},
		"in a submenu": {help: menu.Submenu("Help", more), want: []string{"Light", "Edit", "Window"}},
		"beside another": {
			help: menu.Submenu("Help", menu.NewItem("Guide"), menu.Separator(), more),
			want: []string{"Light", "Edit", "Help", "Window"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			bar := macBar("Light", menu.New("", tt.help))

			assert.Equal(t, tt.want, titles(bar))
			assert.Equal(t, "About this light", bar[0].submenu[0].title)
		})
	}
}

func TestTheAboutOfTheMacBarFollowsItsItem(t *testing.T) {
	about := menu.NewItem("About this light",
		menu.WithRole(menu.About),
		menu.Action(func() {}),
		menu.Disabled(),
	)
	program := menu.New("", menu.Submenu("Help", about))

	assert.True(t, macBar("Light", program)[0].submenu[0].disabled)

	about.SetDisabled(false)
	about.SetTitle("About it")

	entry := macBar("Light", program)[0].submenu[0]
	assert.False(t, entry.disabled)
	assert.Equal(t, "About it", entry.title)
}
