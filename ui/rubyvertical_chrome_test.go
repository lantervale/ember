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

// TestAnAnnotationInVerticalTextStandsAsInChrome lays rubies out in vertical lines: the
// annotation over its base is on the right, whichever way the lines follow each other, and
// by the em box round the line's middle.
func TestAnAnnotationInVerticalTextStandsAsInChrome(t *testing.T) {
	bases := map[string]func() []ui.Arg{
		"text": func() []ui.Arg { return []ui.Arg{ui.Text("X")} },
		"a wide box": func() []ui.Arg {
			return []ui.Arg{html.Span(css.Style("display: inline-block; width: 70px; height: 20px"))}
		},
		"nothing": func() []ui.Arg { return nil },
	}
	lines := map[string]string{
		"vertical-rl":        "writing-mode: vertical-rl",
		"vertical-lr":        "writing-mode: vertical-lr",
		"vertical-rl, lying": "writing-mode: vertical-rl; text-orientation: sideways",
		"vertical-lr, lying": "writing-mode: vertical-lr; text-orientation: sideways",
	}
	for written, line := range lines {
		for name, base := range bases {
			t.Run(written+", "+name, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; padding: 40px; font: 40px Go; }
					rt { font-size: 20px; }
					.apart rt { margin: 0 9px 0 4px; }
				`))
				for _, position := range []string{"over", "under"} {
					for _, class := range []string{"plain", "apart"} {
						if name == "nothing" && position == "under" {
							continue // docs/05-ui/10-missing.md, Ruby
						}
						ruby := html.Ruby(base()...)
						ruby.Append(html.Rt(ui.Text("abc")))
						d.Body().Append(html.Div(
							ui.Class(class),
							css.Style(line+"; ruby-position: "+position),
							ruby,
						))
					}
				}
				uichrome.MatchScaled(t, d, geom.V2(500, 700), 1)
			})
		}
	}
}
