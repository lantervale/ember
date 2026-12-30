package svg_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func holding(n *ui.Node, held ...*ui.Node) *ui.Node {
	n.Append(held...)

	return n
}

// shownByUses are the paths, with what their styles say, in the copies that the picture of svg has.
func shownByUses(t *testing.T, svg *ui.Node) []string {
	t.Helper()
	drawn := drawnFrom(t, svg)
	copied := regexp.MustCompile(`<defs><\w+ id="[^"]*-of-use-.*</defs>`).FindString(drawn)
	var said []string
	for _, path := range regexp.MustCompile(`<path[^>]*>`).FindAllString(copied, -1) {
		style := regexp.MustCompile(` style="([^"]*)"`).FindStringSubmatch(path)
		if style == nil {
			said = append(said, "")
			continue
		}
		said = append(said, style[1])
	}

	return said
}

// TestARuleReachesWhatAUseShows has the rules that Chrome 158 says of a path of the class ring in an
// element of the id bell, shown by a use, and none of the others: a rule is said of a copy where all it
// names is in the copy.
func TestARuleReachesWhatAUseShows(t *testing.T) {
	const red = "fill: rgba(255,0,0,1)"
	for sheet, reaches := range map[string]bool{
		".icon path { fill: red }":                        false,
		"svg path { fill: red }":                          false,
		":root path { fill: red }":                        false,
		"defs path { fill: red }":                         false,
		".sheet path { fill: red }":                       false,
		"use path { fill: red }":                          false,
		"html #bell path { fill: red }":                   false,
		":not(.x) > #bell path { fill: red }":             false,
		"#bell:nth-child(2) path { fill: red }":           false,
		"path { fill: red }":                              true,
		".ring { fill: red }":                             true,
		"* { fill: red }":                                 true,
		"#bell path { fill: red }":                        true,
		"#bell > path { fill: red }":                      true,
		"path:first-child { fill: red }":                  true,
		"#bell:first-child path { fill: red }":            true,
		"path:not(svg *) { fill: red }":                   true,
		".icon { --ink: red } path { fill: var(--ink) }":  true,
		".sheet { --ink: red } path { fill: var(--ink) }": false,
		":root { --ink: red } path { fill: var(--ink) }":  true,
	} {
		path := func() *ui.Node { return ofSVG("path", "class", "ring", "d", "M0 0h8v8z") }
		for place, page := range map[string]func() (*ui.Node, *ui.Node){
			"a symbol of a hidden sheet": func() (*ui.Node, *ui.Node) {
				symbol := holding(ofSVG("symbol", "id", "bell"), path())

				return holding(ofSVG("svg", "class", "sheet", "style", "display: none"), symbol), nil
			},
			"a symbol of a sheet of no size": func() (*ui.Node, *ui.Node) {
				symbol := holding(ofSVG("symbol", "id", "bell"), path())

				return holding(ofSVG("svg", "class", "sheet", "width", "0", "height", "0"), symbol), nil
			},
			"a group in the defs of its svg": func() (*ui.Node, *ui.Node) {
				return nil, holding(ofSVG("defs"), holding(ofSVG("g", "id", "bell"), path()))
			},
		} {
			t.Run(sheet+" "+place, func(t *testing.T) {
				d := usual.Document(css.CSS(sheet))
				icon := ofSVG("svg", "class", "icon")
				symbols, own := page()
				if symbols != nil {
					d.Body().Append(symbols)
				}
				if own != nil {
					icon.Append(own)
				}
				icon.Append(ofSVG("use", "href", "#bell"))
				d.Body().Append(html.Div(icon))

				d.Layout(geom.V2(200, 200))

				said := shownByUses(t, icon)
				if !reaches {
					assert.NotContains(t, said, red)

					return
				}
				assert.Equal(t, []string{red}, said, drawnFrom(t, icon))
			})
		}
	}
}

// TestAUseInWhatItShowsShowsNothing has a drawing that goes round end, as in Chrome.
func TestAUseInWhatItShowsShowsNothing(t *testing.T) {
	group := func(id, shows string) *ui.Node {
		return holding(ofSVG("g", "id", id), ofSVG("path", "d", "M0 0h8v8z"), ofSVG("use", "href", "#"+shows))
	}
	for _, c := range []struct {
		name string
		held []*ui.Node
		want int
	}{
		{"itself", []*ui.Node{group("a", "a")}, 0},
		{"itself, from outside", []*ui.Node{group("a", "a"), ofSVG("use", "href", "#a")}, 1},
		{"each other", []*ui.Node{group("a", "b"), group("b", "a")}, 2},
		{"one after the other", []*ui.Node{group("a", "b"), group("b", "none")}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			icon := holding(ofSVG("svg", "class", "icon"), c.held...)
			d := usual.Document(css.CSS(".icon path { fill: red }"))
			d.Body().Append(html.Div(icon))

			d.Layout(geom.V2(200, 200))

			assert.Len(t, shownByUses(t, icon), c.want, drawnFrom(t, icon))
		})
	}
}

func TestACopyFollowsWhatItIsWorkedOutFrom(t *testing.T) {
	size := geom.V2(200, 200)
	path := ofSVG("path", "class", "ring", "d", "M0 0h8v8z")
	symbol := holding(ofSVG("symbol", "id", "bell"), path)
	sheet := holding(ofSVG("svg", "style", "display: none"), symbol)
	use := ofSVG("use", "href", "#bell")
	icon := holding(ofSVG("svg", "class", "icon"), use)
	around := html.Div(icon)
	d := usual.Document(css.CSS(`
		.icon { --ink: red; }
		.dark .icon { --ink: blue; }
		.ring { fill: var(--ink); }
		.wide { stroke-width: 10vw; }
	`))
	d.Body().Append(sheet, around)
	shows := func() []string {
		d.Layout(size)

		return shownByUses(t, icon)
	}
	const red, blue = "fill: rgba(255,0,0,1)", "fill: rgba(0,0,255,1)"
	require.Equal(t, []string{red}, shows())

	around.AddClass("dark")
	assert.Equal(t, []string{blue}, shows(), "a variable the icon inherits")
	around.RemoveClass("dark")
	assert.Equal(t, []string{red}, shows())

	path.RemoveClass("ring")
	assert.Empty(t, shows(), "a class in the symbol")
	path.AddClass("ring")
	assert.Equal(t, []string{red}, shows())

	path.AddClass("wide")
	assert.Equal(t, []string{red + "; stroke-width: 20px"}, shows(), "a unit of the viewport")
	size.X = 100
	assert.Equal(t, []string{red + "; stroke-width: 10px"}, shows())
	path.RemoveClass("wide")

	symbol.SetAttr("id", "other")
	assert.Empty(t, shows(), "the symbol has another name")
	use.SetAttr("href", "#other")
	assert.Equal(t, []string{red}, shows())

	added := css.AddSheet(d, ".ring { fill: blue }")
	assert.Equal(t, []string{blue}, shows(), "a sheet more")
	added.Remove()
	assert.Equal(t, []string{red}, shows())

	sheet.Remove()
	assert.Empty(t, shows(), "the sheet is gone")
}

// TestAnAnimatedShapeOfACopyIsSeen has one that comes in from nothing stand as it would be in the end.
func TestAnAnimatedShapeOfACopyIsSeen(t *testing.T) {
	symbol := holding(ofSVG("symbol", "id", "bell"), ofSVG("path", "class", "ring", "d", "M0 0h8v8z"))
	icon := holding(ofSVG("svg"), symbol, ofSVG("use", "href", "#bell"))
	d := usual.Document(css.CSS(`
		.ring { fill: red; opacity: 0; animation: come 1s forwards; }
		@keyframes come { to { opacity: 1; } }
	`))
	d.Body().Append(icon)

	d.Layout(geom.V2(200, 200))

	assert.Equal(t, []string{"fill: rgba(255,0,0,1)"}, shownByUses(t, icon))
}

func TestIconsThatShareACopyFollowTheViewport(t *testing.T) {
	symbol := holding(ofSVG("symbol", "id", "bell"), ofSVG("path", "class", "ring", "d", "M0 0h8v8z"))
	d := usual.Document(css.CSS(".ring { stroke-width: 10vw }"))
	d.Body().Append(holding(ofSVG("svg", "style", "display: none"), symbol))
	var icons []*ui.Node
	for range 3 {
		icon := holding(ofSVG("svg"), ofSVG("use", "href", "#bell"))
		icons = append(icons, icon)
		d.Body().Append(html.Div(icon))
	}
	d.Layout(geom.V2(200, 200))

	d.Layout(geom.V2(100, 200))

	for _, icon := range icons {
		assert.Equal(t, []string{"stroke-width: 10px"}, shownByUses(t, icon))
	}
}

// TestIconsOfOneLookShareACopy has a page of many icons keep one of each look.
func TestIconsOfOneLookShareACopy(t *testing.T) {
	symbol := holding(ofSVG("symbol", "id", "bell"), ofSVG("path", "class", "ring", "d", "M0 0h8v8z"))
	d := usual.Document(css.CSS(".ring { fill: red }"))
	d.Body().Append(holding(ofSVG("svg", "style", "display: none"), symbol))
	copies := map[*dom.Copy]bool{}
	var uses []*ui.Node
	for range 20 {
		use := ofSVG("use", "href", "#bell")
		uses = append(uses, use)
		d.Body().Append(holding(ofSVG("svg"), use))
	}

	d.Layout(geom.V2(200, 200))

	for _, use := range uses {
		copies[dom.CopyOf(use)] = true
	}
	assert.Len(t, copies, 1)
	assert.NotContains(t, copies, nil)
}

// TestUsesThatDoubleAreNoneTooMany has a page whose every group shows the one before it twice be laid
// out at once: 2^40 copies are none a page may ask for.
func TestUsesThatDoubleAreNoneTooMany(t *testing.T) {
	for name, group := range map[string]func(n int) []string{
		"round":  func(int) []string { return nil },
		"alike":  func(int) []string { return nil },
		"unlike": func(n int) []string { return []string{"style", fmt.Sprintf("--step: %d; font-size: %dpx", n, n+1)} },
	} {
		for _, sheet := range []string{"", ".ring { fill: red }", ".ring { fill: red; stroke-width: 1em }"} {
			t.Run(name+" "+sheet, func(t *testing.T) {
				first := holding(ofSVG("g", "id", "g0"), ofSVG("path", "class", "ring"))
				if name == "round" {
					first.Append(ofSVG("use", "href", "#g40"))
				}
				svg := holding(ofSVG("svg"), first)
				for n := range 40 {
					shows := fmt.Sprint("#g", n)
					svg.Append(holding(ofSVG("g", "id", fmt.Sprint("g", n+1)),
						ofSVG("use", "href", shows),
						holding(ofSVG("g", group(n)...), ofSVG("use", "href", shows)),
					))
				}
				d := usual.Document(css.CSS(sheet))
				d.Body().Append(svg)
				start := time.Now()

				d.Layout(geom.V2(200, 200))
				svg.AddClass("other")
				d.Layout(geom.V2(200, 200))

				assert.Less(t, time.Since(start), 5*time.Second)
			})
		}
	}
}

func TestAUseThatShowsAUseIsReached(t *testing.T) {
	symbol := holding(ofSVG("symbol", "id", "bell"), ofSVG("path", "class", "ring", "d", "M0 0h8v8z"))
	sheet := holding(ofSVG("svg", "style", "display: none"), symbol, ofSVG("use", "id", "again", "href", "#bell"))
	icon := holding(ofSVG("svg"), ofSVG("use", "href", "#again"))
	d := usual.Document(css.CSS(".ring { fill: red } .blue { fill: blue }"))
	d.Body().Append(sheet, icon)
	d.Layout(geom.V2(200, 200))
	require.Equal(t, []string{"fill: rgba(255,0,0,1)"}, shownByUses(t, icon), drawnFrom(t, icon))

	symbol.Children()[0].AddClass("blue")
	d.Layout(geom.V2(200, 200))

	assert.Equal(t, []string{"fill: rgba(0,0,255,1)"}, shownByUses(t, icon))
}

// TestACopyFollowsASymbolThatMoves has a symbol change while it goes from one svg to another, each
// changed so often before that a count of their own could be the same.
func TestACopyFollowsASymbolThatMoves(t *testing.T) {
	size := geom.V2(200, 200)
	for before := range 5 {
		for after := range 5 {
			path := ofSVG("path", "d", "M0 0h8v8z", "class", "red")
			symbol := holding(ofSVG("symbol", "id", "bell"), path)
			from := holding(ofSVG("svg", "width", "0", "height", "0"), symbol)
			to := holding(ofSVG("svg", "width", "0", "height", "0"), ofSVG("g"))
			icon := holding(ofSVG("svg"), ofSVG("use", "href", "#bell"))
			d := usual.Document(css.CSS(".red { fill: red } .blue { fill: blue }"))
			d.Body().Append(html.Div(from), html.Div(to), html.Div(icon))
			d.Layout(size)
			for i := range before {
				path.SetAttr("data-n", fmt.Sprint(i))
				d.Layout(size)
			}

			symbol.Remove()
			path.SetAttr("class", "blue")
			for range after {
				to.Append(ofSVG("g"))
			}
			to.Append(symbol)
			d.Layout(size)

			assert.Equal(t, []string{"fill: rgba(0,0,255,1)"}, shownByUses(t, icon), "%d before, %d after", before, after)
		}
	}
}
