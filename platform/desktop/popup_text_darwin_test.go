//go:build darwin

package desktop //nolint:testpackage // reads the NSMenu the glue builds

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/lantervale/ember/clock"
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
	inWindow(t, func(h *glfw.Window) {
		entries, _ := popEntries(items)
		titles = popUpTitles(h.GetCocoaWindow(), entries, text, geom.V2(40, 30))
	})

	return titles
}

// inWindow runs f on the main thread with a window never shown.
func inWindow(t *testing.T, f func(h *glfw.Window)) {
	t.Helper()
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
		f(h)
	})
	if failed != nil {
		t.Skipf("no window here: %v", failed)
	}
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

func TestAMenuOverTextTakesWhateverAPageSelects(t *testing.T) {
	items := []*menu.Item{menu.NewItem("Copy")}

	broken := menuOver(t, items, "caf\xe9")
	assert.Contains(t, broken[0], "caf\uFFFD", "bytes that are no UTF-8 show as the replacement character")

	cut := menuOver(t, items, "\x00seren\x00dipity")
	assert.Contains(t, cut[0], "serendipity", "a NUL neither cuts the text nor shows")

	assert.Equal(t, []string{"Copy"}, menuOver(t, items, "\x00 \x00"), "nothing left: the program's items alone")
}

func TestAMenuOverALongTextSharesItWholeAndReadsItsStart(t *testing.T) {
	const long = 2_000_000
	var shown, shared int
	inWindow(t, func(h *glfw.Window) {
		text := strings.Repeat("é", long)
		_ = popUpTitles(h.GetCocoaWindow(), nil, text, geom.Vec2{})
		shown, shared = selectedLengths()
	})

	assert.Equal(t, longestShown, shown, "Look Up and Translate read its start")
	assert.Equal(t, long, shared, "Share and Services have it all")
}

func TestAMenuOverALongTextOpensAboutAsFastAsOverAShortOne(t *testing.T) {
	var short, long time.Duration
	inWindow(t, func(h *glfw.Window) {
		window := h.GetCocoaWindow()
		_ = popUpTitles(window, nil, "warm up", geom.Vec2{})
		short = quickestMenu(window, 50_000)
		long = quickestMenu(window, 2_000_000)
	})

	assert.Less(t, long, 5*short, "laid out whole it takes twenty times as long")
}

// quickestMenu is the shortest of three times a menu took over a text of
// length characters.
func quickestMenu(window unsafe.Pointer, length int) time.Duration {
	text := strings.Repeat("é", length)
	var times []time.Duration
	for range 3 {
		start := clock.Now()
		_ = popUpTitles(window, nil, text, geom.Vec2{})
		times = append(times, clock.Since(start))
	}

	return slices.Min(times)
}

func TestTheTextOfAMenuIsNoPartOfTheWindowForVoiceOver(t *testing.T) {
	var before, after int
	inWindow(t, func(h *glfw.Window) {
		window := h.GetCocoaWindow()
		before = accessibleChildren(window)
		_ = popUpTitles(window, nil, "serendipity", geom.Vec2{})
		after = accessibleChildren(window)
	})

	assert.Equal(t, before, after)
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
