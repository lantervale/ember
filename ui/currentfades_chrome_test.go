//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// What an element has as currentcolor reads as the colour that fades, stopped half way, just
// where it does in Chrome.
func TestCurrentColourFollowsAFadeAsInChrome(t *testing.T) {
	const faded = "rgb(50, 100, 30)"
	properties := []string{
		"background-color", "border-top-color", "outline-color", "text-decoration-color", "caret-color",
		"-webkit-text-fill-color", "column-rule-color", "text-emphasis-color",
	}
	ways := []string{
		"#ID { %[1]s: currentcolor; animation: HALF; }",
		"#UP { animation: HALF; } #ID { %[1]s: currentcolor; }",
		"#UP { animation: HALF; } #ID { %[1]s: currentcolor; color: rgb(1, 2, 3); }",
		"#UP { animation: HALF; %[1]s: currentcolor; } #ID { %[1]s: inherit; }",
		"#UP { animation: HALF; %[1]s: currentcolor; } #ID { %[1]s: inherit; color: rgb(1, 2, 3); }",
		"#UP { animation: HALF; %[1]s: rgb(4, 5, 6); } #ID { %[1]s: inherit; }",
		"#UP { color: rgb(200, 0, 0); %[1]s: currentcolor; } #ID { %[1]s: inherit; animation: HALF; }",
		"#UP { animation: HALF; } #ID { animation: %[1]s-kept 1s -0.5s paused; }",
		"#UP { animation: HALF; } #ID { animation: %[1]s-kept 1s -0.5s paused; color: rgb(1, 2, 3); }",
	}

	sheet := "@keyframes fades { from { color: rgb(0, 0, 0); } to { color: rgb(100, 200, 60); } }\n"
	d := func() *ui.Document { return usual.Document(ui.BrowserSheets(), css.CSS(sheet)) }
	var nodes []*ui.Node
	var asked [][2]string
	var said []string
	for _, property := range properties {
		sheet += fmt.Sprintf("@keyframes %[1]s-kept { from, to { %[1]s: currentcolor; } }\n", property)
		for _, way := range ways {
			id := fmt.Sprint("e", len(nodes))
			names := strings.NewReplacer("ID", id, "UP", id+"-up", "HALF", "fades 1s linear -0.5s paused")
			rule := names.Replace(fmt.Sprintf(way, property))
			sheet += rule + "\n"
			nodes = append(nodes, html.Div(ui.ID(id+"-up"), html.P(ui.ID(id), ui.Text("text"))))
			asked, said = append(asked, [2]string{id, property}), append(said, rule)
		}
	}
	page := d()
	page.Body().Append(nodes...)

	size := geom.V2(400, 4000)
	list, err := json.Marshal(asked)
	require.NoError(t, err)
	found, err := uichrome.Eval(page, size, fmt.Sprintf(
		`return %s.map(([id, name]) => getComputedStyle(document.getElementById(id)).getPropertyValue(name))`, list))
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))
	require.True(t, slices.Contains(want, faded), "Chrome stops the fade half way")

	page.Layout(size)

	for i, node := range nodes {
		read, _ := css.ComputedValue(page, node.Children()[0], asked[i][1])
		var red, green, blue uint8
		_, err = fmt.Sscanf(read, "#%02x%02x%02x", &red, &green, &blue)
		require.NoError(t, err, "%s: %s", said[i], read)
		assert.Equal(t, want[i], fmt.Sprintf("rgb(%d, %d, %d)", red, green, blue), said[i])
	}
}
