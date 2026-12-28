//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// A gradient of the element's colour reads, stopped half way through a fade of it, as it does
// in Chrome: on the element that fades, under it, in a keyframe and by a transition.
func TestAGradientOfCurrentColourFollowsAFadeAsInChrome(t *testing.T) {
	gradients := map[string]string{
		"background-image":    "linear-gradient(currentcolor, white)",
		"border-image-source": "linear-gradient(color-mix(in srgb, currentcolor, red), currentcolor 3em)",
		"mask-image":          "radial-gradient(currentcolor 1em, rgb(from currentcolor g r b))",
	}
	ways := []string{
		"#ID { NAME: VALUE; animation: HALF; }",
		"#UP { animation: HALF; } #ID { NAME: VALUE; }",
		"#UP { animation: HALF; } #ID { animation: ID-kept 1s -0.5s paused; }",
		"#ID { animation: HALF, ID-kept 1s -0.5s paused; }",
		"#UP { NAME: VALUE; animation: HALF; } #ID { NAME: inherit; }",
		"#ID { NAME: VALUE; color: rgb(0, 0, 0); TURN: color HALFWAY; } .on #ID { color: rgb(100, 200, 60); }",
		"#ID { NAME: VALUE; color: rgb(0, 0, 0); TURN: all HALFWAY; } .on #ID { color: rgb(100, 200, 60); }",
		"#UP { color: rgb(0, 0, 0); TURN: color HALFWAY; } .on #UP { color: rgb(100, 200, 60); } #ID { NAME: VALUE; }",
	}
	sheet := "@keyframes fades { from { color: rgb(0, 0, 0); } to { color: rgb(100, 200, 60); } }\n"
	page := html.Div(ui.ID("page"))
	var asked [][2]string
	var said []string
	for name, value := range gradients {
		for _, way := range ways {
			id := fmt.Sprint("e", len(asked))
			rule := strings.NewReplacer(
				"ID", id,
				"UP", id+"-up",
				"NAME", name,
				"VALUE", value,
				"HALFWAY", "1000s linear -500s",
				"HALF", "fades 1s linear -0.5s paused",
				"TURN", "transition",
			).Replace(way)
			sheet += rule + "\n@keyframes " + id + "-kept { from, to { " + name + ": " + value + "; } }\n"
			page.Append(html.Div(ui.ID(id+"-up"), html.P(ui.ID(id), ui.Text("text"))))
			asked, said = append(asked, [2]string{id, name}), append(said, rule)
		}
	}
	l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(sheet)}, page)

	list, err := json.Marshal(asked)
	require.NoError(t, err)
	found, err := uichrome.Eval(l.doc, geom.V2(400, 2000), fmt.Sprintf(`
		const asked = %s, read = (id) => getComputedStyle(document.getElementById(id));
		for (const [id] of asked) read(id).color;
		document.getElementById("page").classList.add("on");
		for (const [id] of asked) read(id).color;
		document.getAnimations().forEach((one) => one.pause());
		return asked.map(([id, name]) => read(id).getPropertyValue(name));`, list))
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))

	l.frames(3)
	page.AddClass("on")
	l.frames(2)

	for i, node := range page.Children() {
		got, _ := css.ComputedValue(l.doc, node.Children()[0], asked[i][1])
		assert.Contains(t, want[i], "rgb(50, 100, 30)", "Chrome stops half way: %s", said[i])
		assert.Equal(t, inDecimals(want[i]), inDecimals(got), said[i])
	}
}

// inDecimals is a value with its hexadecimal colours as Chrome writes them, and its fractions
// to three places: a frame or two of a long transition pass between the two readings.
func inDecimals(value string) string {
	value = regexp.MustCompile(`#[0-9a-f]{6}`).ReplaceAllStringFunc(value, func(hex string) string {
		var red, green, blue uint8
		_, _ = fmt.Sscanf(hex, "#%02x%02x%02x", &red, &green, &blue)

		return fmt.Sprintf("rgb(%d, %d, %d)", red, green, blue)
	})

	return regexp.MustCompile(`0\.\d+`).ReplaceAllStringFunc(value, func(fraction string) string {
		number, _ := strconv.ParseFloat(fraction, 64)

		return fmt.Sprintf("%.3f", number)
	})
}
