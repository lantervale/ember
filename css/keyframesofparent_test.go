package css_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestKeyframesFollowWhatTheParentHas changes a parent twice under an animation that stands half
// way, and holds the element to one made under that parent at once. What the animation gives
// hides the parent's value on the element itself, so nothing there says that it changed.
func TestKeyframesFollowWhatTheParentHas(t *testing.T) {
	const sheet = `
		.one { %[1]s: %[2]s; }
		.two { %[1]s: %[3]s; }
		.three { %[1]s: %[4]s; }
		@keyframes moves { %[5]s }
		p { animation: moves 1s linear -0.5s paused both; }`

	for _, property := range [][5]string{
		{"font-stretch", "200%", "50%", "150%", "100%"},
		{"font-style", "oblique 20deg", "oblique 4deg", "oblique 40deg", "oblique 10deg"},
		{"font-weight", "900", "100", "300", "500"},
		{"font-size", "40px", "20px", "60px", "10px"},
		{"line-height", "40px", "20px", "60px", "10px"},
		{"letter-spacing", "20px", "4px", "12px", "0px"},
		{"text-indent", "20px", "4px", "12px", "0px"},
		{"margin-left", "20px", "4px", "12px", "0px"},
		{"color", "rgb(200, 0, 0)", "rgb(0, 100, 0)", "rgb(0, 0, 50)", "rgb(100, 100, 100)"},
	} {
		name, from := property[0], property[4]
		for _, frames := range []string{
			fmt.Sprintf("from { %[1]s: %[2]s } to { %[1]s: inherit }", name, from),
			fmt.Sprintf("from { %[1]s: inherit } to { %[1]s: inherit }", name),
			fmt.Sprintf("from { %[1]s: %[2]s } to { %[1]s: unset }", name, from),
			fmt.Sprintf("from { %[1]s: unset } to { %[1]s: unset }", name),
			fmt.Sprintf("from { %[1]s: revert } to { %[1]s: revert-layer }", name),
			fmt.Sprintf("to { %s: %s }", name, from),
			fmt.Sprintf("from { %[1]s: %[2]s; font-size: 10px } to { %[1]s: inherit; font-size: 20px }", name, from),
		} {
			text := fmt.Sprintf(sheet, name, property[1], property[2], property[3], frames)
			under := func(class string) (*ui.Document, *ui.Node, *ui.Node) {
				inside := html.P(ui.Text("words"))
				parent := html.Div(ui.Class(class), inside)
				d := usual.Document(ui.BrowserSheets(), css.CSS(text))
				d.Body().Append(parent)
				d.Layout(geom.V2(300, 200))

				return d, parent, inside
			}

			d, parent, inside := under("one")
			for _, class := range []string{"two", "three", "one"} {
				parent.SetAttr("class", class)
				d.Layout(geom.V2(300, 200))

				fresh, _, wanted := under(class)
				want := valueOf(fresh, wanted, name)
				assert.Equal(t, want, valueOf(d, inside, name), "%s, under %s", frames, class)
			}
		}
	}
}

// TestKeyframesFollowTheParentsOwnAnimation has the parent take its value from an animation too,
// which is there only once the parent's keyframes are worked out.
func TestKeyframesFollowTheParentsOwnAnimation(t *testing.T) {
	for _, property := range [][4]string{
		{"letter-spacing", "4px", "0px", "2px"},
		{"text-indent", "4px", "0px", "2px"},
		{"margin-left", "4px", "0px", "2px"},
		{"font-size", "20px", "0px", "10px"},
		{"font-stretch", "50%", "0%", "25%"},
	} {
		name, above, from, want := property[0], property[1], property[2], property[3]
		d := usual.Document(ui.BrowserSheets(), css.CSS(fmt.Sprintf(`
			@keyframes above { from { %[1]s: %[2]s } to { %[1]s: %[2]s } }
			@keyframes inside { from { %[1]s: %[3]s } to { %[1]s: inherit } }
			div { animation: above 1s linear paused both; }
			p { animation: inside 1s linear -0.5s paused both; }`, name, above, from)))
		inside := html.P(ui.Text("words"))
		d.Body().Append(html.Div(inside))

		d.Layout(geom.V2(300, 200))

		assert.Equal(t, want, valueOf(d, inside, name), name)
	}
}
