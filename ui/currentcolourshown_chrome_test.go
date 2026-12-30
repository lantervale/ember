//go:build chrome

package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestCurrentcolorInARegisteredColourIsTheOneShownAsInChrome has keyframes move registered
// colours from, to and by currentcolor, on an element whose color is animated by the same
// keyframes, by an animation before or after them, or not at all.
func TestCurrentcolorInARegisteredColourIsTheOneShownAsInChrome(t *testing.T) {
	const page = `
		@property --own { syntax: "<color>"; inherits: false; initial-value: black; }
		@property --handed { syntax: "<color>"; inherits: true; initial-value: black; }
		@property --list { syntax: "<color>#"; inherits: false; initial-value: black; }
		@keyframes blue { to { color: rgb(0, 0, 100); } }
		body { margin: 0; }
		.parent { color: rgb(0, 90, 40); }
		.child { background-color: var(--handed); }
	`
	set := func(value string) string {
		return fmt.Sprintf("--own: %s; --handed: %s; --list: %s, red;", value, value, value)
	}
	red := " color: rgb(200, 0, 0);"
	frames := []string{
		"to { " + set("currentcolor") + red + " }",
		"from { " + set("currentcolor") + " } to { " + set("blue") + red + " }",
		"to { " + set("blue") + red + " }",
		"to {" + red + " }",
		"from, to { " + set("currentcolor") + " }",
	}

	var sheet strings.Builder
	sheet.WriteString(page)
	names := []string{}
	d := usual.Document()
	for f, body := range frames {
		fmt.Fprintf(&sheet, "@keyframes k%d { %s }\n", f, body)
		for _, own := range []string{"", set("currentcolor"), set("rgb(50, 50, 50)")} {
			for _, running := range []string{"MOVES", "MOVES, blue 10s linear -8s paused", "blue 10s linear -8s paused, MOVES"} {
				for _, composition := range []string{"replace", "add"} {
					for _, delay := range []string{"-3s", "-8s"} {
						moves := fmt.Sprintf("k%d 10s linear %s paused", f, delay)
						animation := strings.ReplaceAll(running, "MOVES", moves)
						fmt.Fprintf(
							&sheet,
							".t%d { %s animation: %s; animation-composition: %s; }\n",
							len(names),
							own,
							animation,
							composition,
						)
						parent := html.Div(ui.Class("parent", fmt.Sprint("t", len(names))))
						parent.Append(html.Div(ui.Class("child")))
						d.Body().Append(parent)
						names = append(names, strings.Join([]string{body, own, animation, composition}, " | "))
					}
				}
			}
		}
	}
	css.AddSheet(d, sheet.String())
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	ember.New().AddEntities(win).RunFrames(2)

	props := []string{"color", "--own", "--handed", "--list", "background-color"}
	styles, err := uichrome.Styles(d, geom.V2(800, 600), props)
	require.NoError(t, err)
	for i, parent := range d.Body().Children() {
		for of, n := range []*ui.Node{parent, parent.Children()[0]} {
			want := styles[2+2*i+of]
			for _, p := range props {
				got, _ := css.ComputedValue(d, n, p)
				assert.True(t, sameText(want[p], got), "%s of %d of %s: Chrome has %s, ember %s", p, of, names[i], want[p], got)
			}
		}
	}
}
