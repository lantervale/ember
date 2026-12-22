//go:build darwin

package desktop //nolint:testpackage // reads the NSMenu the glue builds

import (
	"slices"
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform/menu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// menuOver is the titles of the menu of items built over text in a window
// never shown, a separator's empty.
func menuOver(t *testing.T, items []*menu.Item, text string) []string {
	t.Helper()
	var titles []string
	var failed error
	main(func() {
		if failed = glfw.Init(); failed != nil {
			return
		}
		glfw.WindowHint(glfw.Visible, glfw.False)
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
		var h *glfw.Window
		h, failed = glfw.CreateWindow(200, 100, "menu", nil, nil)
		if failed != nil {
			return
		}
		defer h.Destroy()
		entries, _ := popEntries(items)
		titles = popUpTitles(h.GetCocoaWindow(), entries, text, geom.V2(40, 30))
	})
	if failed != nil {
		t.Skipf("no window here: %v", failed)
	}

	return titles
}

func TestAMenuOverSelectedTextHoldsTheSystemsItemsRoundItsOwn(t *testing.T) {
	items := []*menu.Item{menu.NewItem("Copy"), menu.NewItem("Search")}

	titles := menuOver(t, items, "serendipity")

	own := slices.Index(titles, "Copy")
	require.Positive(t, own, "the system's items on the word come first: %q", titles)
	assert.Contains(t, titles[0], "serendipity", "Look Up names the word, in the user's language")
	assert.Empty(t, titles[own-1], "a separator, then the program's items")
	assert.Equal(t, "Search", titles[own+1], "the program's items stay together, in their order")
	require.Len(t, titles, own+4, "then a separator and Share: %q", titles)
	assert.Empty(t, titles[own+2])
	assert.NotEmpty(t, titles[own+3])
	assert.Equal(t, 1, count(titles, "Copy"), "none of the text view's own Cut, Copy and Paste")
}

func TestAMenuOverNoTextHoldsTheProgramsItemsAlone(t *testing.T) {
	items := []*menu.Item{menu.NewItem("Reload")}

	assert.Equal(t, []string{"Reload"}, menuOver(t, items, ""))
	assert.Equal(t, []string{"Reload"}, menuOver(t, items, " \n\t"), "nothing to look up in spaces")
}

func TestAMenuOverSelectedTextMayHoldTheSystemsItemsAlone(t *testing.T) {
	titles := menuOver(t, nil, "serendipity")

	require.NotEmpty(t, titles)
	assert.NotEmpty(t, titles[0])
	assert.NotEmpty(t, titles[len(titles)-1], "no separator at the end: %q", titles)
	for i := 1; i < len(titles); i++ {
		assert.False(t, titles[i] == "" && titles[i-1] == "", "nor two in a row: %q", titles)
	}
}

func count(titles []string, title string) int {
	n := 0
	for _, t := range titles {
		if t == title {
			n++
		}
	}

	return n
}
