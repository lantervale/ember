//go:build chrome

package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
)

// TestAnAnimationOfNoTimeShowsWhatChromeShows has animations of 0 seconds of every count, direction and
// fill, begun at once, before the page was, and later.
func TestAnAnimationOfNoTimeShowsWhatChromeShows(t *testing.T) {
	for _, count := range []string{"0", "0.5", "1", "1.5", "2", "3", "infinite"} {
		t.Run(count, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				@keyframes grow { from { width: 20px; } to { width: 100px; } }
				body { margin: 0; }
				div { width: 7px; height: 2px; }
			`))
			for _, direction := range []string{"normal", "reverse", "alternate", "alternate-reverse"} {
				for _, fill := range []string{"none", "forwards", "backwards", "both"} {
					for _, delay := range []string{"0s", "-1s", "100s"} {
						animation := fmt.Sprintf("animation: grow 0s linear %s %s %s %s", delay, count, direction, fill)
						d.Body().Append(html.Div(css.Style(animation)))
					}
				}
			}

			uichrome.Match(t, d, geom.V2(300, 400))
		})
	}
}
