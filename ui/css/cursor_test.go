package css //nolint:testpackage // validates through the package's grammar table

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
)

func TestACursorIsImagesWithTheirHotSpotsThenAKeyword(t *testing.T) {
	for _, src := range []string{
		"auto", "default", "none", "context-menu", "help", "pointer", "progress", "wait", "cell", "crosshair", "text",
		"vertical-text", "alias", "copy", "move", "no-drop", "not-allowed", "grab", "grabbing", "e-resize", "n-resize",
		"ne-resize", "nw-resize", "s-resize", "se-resize", "sw-resize", "w-resize", "ew-resize", "ns-resize",
		"nesw-resize", "nwse-resize", "col-resize", "row-resize", "all-scroll", "zoom-in", "zoom-out", "POINTER",
		`url("https://example.com/"), alias`,
		`url("https://example.com/") 1 calc(2 + 0), copy`,
		`url("https://example.com/"), url("https://example.com/") 3 -4, move`,
		`url("https://example.com/") 1 2, url("https://example.com/2"), url("https://example.com/3") 3 4, crosshair`,
		`image-set("https://example.com/" 1x) 5 6, grab`,
		`image-set("https://example.com/" 1x, "https://example.com/highres" 2x) 5 6, grab`,
		`image-set(url("https://example.com/") 0.3x, url("https://example.com/5x") 5x) 6 5, ` +
			`url("https://example.com/") 1 2, pointer`,
		`light-dark(url("https://example.com/light"), url("https://example.com/dark")), pointer`,
		`light-dark(url("https://example.com/light"), url("https://example.com/dark")) 5 6, grab`,
		`light-dark(image-set("https://example.com/" 1x), url("https://example.com/")) 5 6, grab`,
	} {
		if err := validate("cursor", componentsOf(src)); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
	for _, src := range []string{
		"en-resize", "auto pointer",
		`url("https://example.com/") alias`,
		`1 2 url("https://example.com/"), copy`,
		`url("https://example.com/"), url("https://example.com/") 3, move`,
		`url("https://example.com/") 1px 2px, copy`,
		`url("https://example.com/"), url("https://example.com/") 3% 4%, move`,
		`url("https://example.com/") 1 2 3, pointer`,
		`url("https://example.com/") x y, pointer`,
		`url("https://example.com/"), url("https://example.com/")`,
		"linear-gradient(red), pointer",
		"light-dark(linear-gradient(red), none), pointer",
		`light-dark(url("https://example.com/"), linear-gradient(red)), pointer`,
		"image-set(linear-gradient(red) 1x), pointer",
	} {
		if err := validate("cursor", componentsOf(src)); err == nil {
			t.Errorf("%s: accepted", src)
		}
	}
}

func TestTheCursorShownIsTheListsKeyword(t *testing.T) {
	p := el(dom.P, "")
	root := page(p)
	all := []*Sheet{userAgent(), sheet(t, `p { cursor: url("https://example.com/") 1 2, grab }`)}
	r := restyler{sheets: all, m: &matcher{}, pm: &matcher{}, computed: new(int)}
	r.run(root, false)

	if got := styleOf(p).Cursor; got != "grab" {
		t.Errorf("the cursor is %q, want grab", got)
	}
}
