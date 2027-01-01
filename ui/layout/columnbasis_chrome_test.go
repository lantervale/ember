//go:build chrome

package layout_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAColumnIsAsHighAsItsItemsBeforeTheyGrowAsInChrome holds flex columns of no height of their
// own, whose item has a basis that is not its height: the column is as high as that basis makes it,
// within the limits of the item and not under what it holds.
func TestAColumnIsAsHighAsItsItemsBeforeTheyGrowAsInChrome(t *testing.T) {
	flexes := []string{
		"1",
		"1 1 0px",
		"1 1 10px",
		"0 0 10px",
		"0 1 10px",
		"1 0 10px",
		"1 1 50%",
		"1 1 content",
		"1 1 auto",
		"1 1 80px",
		"0 0 80px",
	}
	sizes := []string{
		"height: 50px",
		"height: 50px; min-height: 0",
		"height: 50px; max-height: 30px",
		"height: 50px; min-height: 60px",
		"height: 50px; padding: 4px",
		"height: 50px; overflow: hidden",
		"height: 50%",
		"height: auto",
		"height: auto; min-height: 0",
		"height: auto; max-height: 15px",
		"height: auto; margin: 3px 0",
	}

	for _, wrap := range []string{"nowrap", "wrap"} {
		for _, held := range []int{0, 20, 70} {
			t.Run(fmt.Sprintf("%s/%d", wrap, held), func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; }
					.room { height: 200px; }
					.column { display: flex; flex-direction: column; width: 100px; row-gap: 2px; }
					.held { width: 10px; }
					.next { height: 7px; }
				`))
				for _, size := range sizes {
					for _, flex := range flexes {
						inner := html.Div(ui.Class("held"), css.Style(fmt.Sprintf("height: %dpx", held)))
						item := html.Div(css.Style("flex: "+flex+"; "+size), inner)
						next := html.Div(ui.Class("next"))
						column := html.Div(ui.Class("column"), css.Style("flex-wrap: "+wrap), item, next)
						d.Body().Append(html.Div(ui.Class("room"), column))
					}
				}

				r := uichrome.Match(t, d, geom.V2(800, 600))
				t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			})
		}
	}
}
