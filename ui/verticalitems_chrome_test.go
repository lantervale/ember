//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestVerticalItemsShareTheRoomOfTheirContainerAsInChrome has a vertical item longer than the
// window is high in a grid and in a flex column of each height and bound, one that shrinks and
// one that does not, its height its own or a keyword.
func TestVerticalItemsShareTheRoomOfTheirContainerAsInChrome(t *testing.T) {
	containers := []string{
		"display: grid",
		"display: grid; align-items: start",
		"display: grid; grid-template-rows: 150px",
		"display: grid; grid-template-rows: 1fr",
		"display: flex; flex-direction: column",
		"display: flex; flex-direction: column; align-items: start",
	}
	bounds := []string{
		"",
		"height: 90px",
		"height: 300px",
		"max-height: 90px",
		"max-height: 300px",
		"max-height: 500px",
		"max-height: 90px; min-height: 60px",
		"min-height: 300px",
	}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { height: 700px; }
				section > div { ` + container + `; }
				p { margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, bound := range bounds {
				for _, height := range []string{"auto", "fit-content", "max-content"} {
					for _, shrink := range []string{"0", "1"} {
						style := css.Style("height: " + height + "; flex-shrink: " + shrink)
						text := html.P(style, html.Span(ui.Text("words that go on for so long that nothing holds them")))
						d.Body().Append(html.Section(html.Div(css.Style(bound), text)))
					}
				}
			}

			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}

// TestAGridIsAsWideAsItsVerticalItemAsInChrome has a grid as wide as its content, of no height,
// of a set one and of a least one.
func TestAGridIsAsWideAsItsVerticalItemAsInChrome(t *testing.T) {
	containers := []string{
		"display: inline-grid",
		"display: grid; width: min-content",
		"display: grid; width: max-content; grid-template-columns: auto auto",
	}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { height: 400px; }
				section > div { ` + container + `; }
				p { margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, bound := range []string{"", "height: 90px", "height: 300px", "min-height: 300px"} {
				for _, item := range []string{"", "max-height: 60px", "margin: 8px", "height: fit-content"} {
					long := html.P(css.Style(item), html.Span(ui.Text("words that go on for so long that nothing holds them")))
					d.Body().Append(html.Section(html.Div(css.Style(bound), long)))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}

// TestAShareOfNoHeightBoundsVerticalTextAsInChrome has vertical text with a max-height in
// percent in parents of no height, where it is a share of the length the lines have without it.
func TestAShareOfNoHeightBoundsVerticalTextAsInChrome(t *testing.T) {
	parents := []string{
		"display: block",
		"display: flex; flex-direction: column",
		"display: flex; flex-direction: column; align-items: start",
	}
	items := []string{
		"",
		"min-height: min-content",
		"min-height: 150px",
		"height: max-content",
		"width: 70px",
		"float: left",
	}
	for _, parent := range parents {
		t.Run(parent, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { height: 400px; }
				section > div { ` + parent + `; }
				p { margin: 0; max-height: 50%; flex-shrink: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, bound := range []string{"", "height: 300px", "min-height: 300px", "max-height: 160px"} {
				for _, item := range items {
					text := html.P(css.Style(item), html.Span(ui.Text("words that go on for so long that nothing holds them")))
					d.Body().Append(html.Section(html.Div(css.Style(bound), text)))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}

// TestKeywordBoundsOfVerticalItemsAsInChrome has vertical items whose least and greatest
// heights are words, with a child in percent and without, as blocks and as rows of their own,
// in a grid as wide as its content, in a flex column lower than they are and in a row.
func TestKeywordBoundsOfVerticalItemsAsInChrome(t *testing.T) {
	containers := []string{
		"display: grid; height: 300px; width: max-content",
		"display: grid; width: max-content",
		"display: flex; flex-direction: column; max-height: 60px",
		"display: flex; flex-direction: column; height: 60px",
		"display: flex; max-height: 100px; width: fit-content",
	}
	bounds := []string{
		"",
		"min-height: min-content",
		"min-height: max-content",
		"max-height: max-content",
		"max-height: max-content; min-height: min-content",
	}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { display: flow-root; height: 400px; }
				section > div { ` + container + `; }
				article { writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, bound := range bounds {
				for _, share := range []string{"auto", "50%"} {
					for _, kind := range []string{"block", "flex"} {
						item := html.Article(
							css.Style("display: "+kind+"; "+bound),
							html.Div(ui.Text("some words")),
							html.Div(css.Style("height: "+share), ui.Text("a few more words that wrap")),
						)
						d.Body().Append(html.Section(html.Div(item)))
					}
				}
			}

			uichrome.Match(t, d, geom.V2(600, 120))
		})
	}
}
