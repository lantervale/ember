//go:build chrome

package ui_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestSheetsChangedWhileADocumentShowsLayOutAsChromes changes one
// Document's sheets step by step, as a page's scripts do, and lays it
// out against a Chrome given the sheets as they then stand: a rule
// added later wins or loses by order and specificity as Chrome's, and a
// sheet removed leaves the look before it.
func TestSheetsChangedWhileADocumentShowsLayOutAsChromes(t *testing.T) {
	for name, opts := range map[string][]ui.DocumentOption{"a game's sheet": nil,
		"a browser's sheet": {ui.BrowserSheets()}} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(append(opts, css.CSS(`
				.card { width: 200px; height: 20px; padding: 4px; margin: 2px 0; border: 1px solid #335; }
				#first { width: 150px; }
				.row { display: flex; width: 300px; }
				.row > div { flex: 1; height: 12px; }`))...)
			d.Body().Append(
				html.Div(ui.ID("first"), ui.Class("card")),
				html.Div(ui.Class("card", "wide")),
				html.Div(ui.Class("row"), html.Div(), html.Div(ui.Class("big")), html.Div()),
			)
			size := geom.V2(800, 600)
			step := func(name string) {
				t.Run(name, func(t *testing.T) {
					r := uichrome.Match(t, d, size)
					t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
				})
			}
			step("as made")
			base := d.StyleSheets()[0]

			later := css.AddSheet(d, `.card { width: 260px; } div.wide { height: 44px; } #first { margin-left: 30px; }`)
			step("a sheet added after: the same specificity wins by order, a weaker one loses")

			early := css.InsertSheet(d, base, `.card { width: 90px; padding: 9px; } #first.card { width: 111px; }
				.big { flex: 3 !important; }`)
			step("a sheet inserted before: it loses by order, wins by specificity and importance")

			require.NoError(t, css.InsertRule(later, 0, `.wide { height: 70px; width: 120px; }`))
			require.NoError(t, css.InsertRule(later, 4,
				`@media (min-width: 700px) { .row > div { height: 30px; } .card { width: 240px; } }`))
			require.NoError(t, css.InsertRule(later, 5, `@media (min-width: 900px) { .row { width: 10px; } }`))
			step("rules inserted first and last in a sheet")

			require.NoError(t, later.DeleteRule(1))
			step("a rule deleted")

			css.Replace(early, `.row { width: 400px; } .card { height: 5px; }`)
			step("a sheet replaced")

			css.SetMedia(later, "(max-width: 500px)")
			step("a sheet under a media that does not hold")
			size = geom.V2(480, 600)
			step("the window resized under it")
			size = geom.V2(800, 600)
			css.SetMedia(later, "")

			early.SetDisabled(true)
			step("a sheet disabled")
			early.SetDisabled(false)

			later.Remove()
			early.Remove()
			step("the sheets removed: the look before them")
			assert.Empty(t, d.Warnings())
		})
	}
}

// TestNestedRulesInsertedAndDeletedLayOutAsChromes inserts and deletes
// style rules holding nested rules and @scope rules, as a page's
// scripts do, and lays the page out against Chrome at each step.
func TestNestedRulesInsertedAndDeletedLayOutAsChromes(t *testing.T) {
	for name, opts := range map[string][]ui.DocumentOption{"a game's sheet": nil,
		"a browser's sheet": {ui.BrowserSheets()}} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(append(opts, css.CSS(`
				.card { width: 200px; height: 20px; border: 1px solid #335;
					.in { height: 6px; width: 50px; } &.wide { width: 300px; } }`))...)
			d.Body().Append(
				html.Div(ui.Class("card"), html.Div(ui.Class("in")), html.Div(ui.Class("in", "deep"), html.Div(ui.Class("in")))),
				html.Div(ui.Class("card", "wide"), html.Div(ui.Class("in"))),
			)
			step := func(name string) {
				t.Run(name, func(t *testing.T) {
					r := uichrome.Match(t, d, geom.V2(800, 600))
					t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
				})
			}
			step("as made")
			s := css.AddSheet(d, `.card { > .in { width: 70px; } }`)
			step("a sheet of a nested rule added")
			require.NoError(t, css.InsertRule(
				s,
				0,
				`@scope (.card) to (.deep) { .in { height: 9px; } :scope { height: 50px; } }`,
			))
			require.NoError(t, css.InsertRule(s, 2,
				`.card { @media (min-width: 700px) { padding: 3px; .in { width: 90px; } } height: 30px; }`))
			step("an @scope and a rule nesting an @media inserted")
			require.NoError(t, s.DeleteRule(1))
			step("the nested rule deleted")
			require.NoError(t, s.DeleteRule(0))
			step("the @scope deleted")
			assert.Empty(t, d.Warnings())
		})
	}
}

// TestImportedSheetsExportAsChromeLaysThemOut writes a Document whose
// sheet imports others as one page, each imported sheet in its import's
// layer and media, and lays it out against Chrome.
func TestImportedSheetsExportAsChromeLaysThemOut(t *testing.T) {
	sheets := map[string]string{
		"https://site.test/a.css": `@import "b.css"; .card { width: 50px; } @layer inner { .card { height: 30px; } }`,
		"https://site.test/b.css": `.card { width: 70px; padding: 3px; } .wide { width: 300px; }`,
		"https://site.test/c.css": `.card { margin: 5px; } .wide { width: 200px; }`,
	}
	fetch := func(url, _ string) ([]byte, error) { return []byte(sheets[url]), nil }
	d := usual.Document(ui.BrowserSheets(), css.FetchSheets(fetch), css.CSS(`@layer base;
@import url(a.css) layer(theme) (min-width: 700px);
@import url(c.css) layer;
@layer base { .card { width: 10px; height: 10px; } }
.wide { height: 12px; }`, ui.From("https://site.test/index.css")))
	d.Body().Append(html.Div(ui.Class("card")), html.Div(ui.Class("card", "wide")))
	for _, size := range []geom.Vec2{geom.V2(800, 600), geom.V2(600, 600)} {
		require.Eventually(t, func() bool {
			d.Layout(size)
			return d.SheetsLoading() == 0
		}, 5*time.Second, time.Millisecond)
		r := uichrome.Match(t, d, size)
		t.Logf("%v: %d boxes, max delta %.3f pt", size, r.Boxes, r.MaxDelta)
	}
	assert.Empty(t, d.Warnings())
}
