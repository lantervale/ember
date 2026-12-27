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

func TestVerticalInitialLettersReachingUnderTheirBaselineMatchChrome(t *testing.T) {
	for _, mode := range []string{"vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr"} {
		for _, opening := range []string{"Down ", "Queens ", "Jumping ", "pages ", "yes "} {
			for _, size := range []string{"2", "3", "4", "3 2"} {
				t.Run(mode+" "+opening+size, func(t *testing.T) {
					d := usual.Document(css.CSS(`
body { margin: 8px; font-size: 16px; }
p { margin: 0; height: 300px; writing-mode: ` + mode + `; }
p::first-letter { initial-letter: ` + size + `; }
`))
					args := []ui.Arg{ui.Text(opening)}
					args = append(args, words(prose+" "+prose)...)
					d.Body().Append(html.P(args...))

					r := uichrome.MatchWithin(t, d, geom.V2(700, 400), float32(uichrome.Tolerance))
					t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
				})
			}
		}
	}
}
