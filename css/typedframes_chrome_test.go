//go:build chrome

package css_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Chrome runs the text of a sheet written in Go as ember runs the sheet: eased from
// frame to frame, by a frame's own easing, added to what is under it, and for a set
// whose name is no plain word.
func TestTheFramesOfASheetInGoRunAsInChrome(t *testing.T) {
	set := style.Keyframes("two words",
		style.Frame(0, style.Opacity(0), style.Width(style.Px(100))),
		style.Frame(0.5, style.Opacity(1)).Eased(style.Steps(4, style.JumpEnd)),
		style.Frame(1, style.Opacity(0.2), style.Width(style.Px(300))).Composed(style.ComposeAdd),
	)

	texts := map[string]string{}
	drawn := map[string][2]string{}
	for _, share := range []float32{0, 0.2, 0.5, 0.7, 0.9} {
		sheet := running(set, share, set)
		read, warns := cascade.Prepare(sheet)
		require.Empty(t, warns)

		at := strconv.FormatFloat(float64(share), 'f', -1, 32)
		texts[at] = css.SheetText(read)
		opacity, _ := shownBy("opacity", ui.Styles(sheet))
		width, _ := shownBy("width", ui.Styles(sheet))
		drawn[at] = [2]string{opacity, width}
	}
	asked, err := json.Marshal(texts)
	require.NoError(t, err)

	var want map[string][2]string
	ask(t, geom.V2(400, 300), `
const read = {};
for (const [at, text] of Object.entries(`+string(asked)+`)) {
	const sheet = document.createElement("style");
	sheet.textContent = text;
	const box = document.createElement("div");
	box.className = "box";
	document.head.appendChild(sheet);
	document.body.appendChild(box);
	const shown = getComputedStyle(box);
	read[at] = [shown.opacity, shown.width];
	sheet.remove();
	box.remove();
}
return read;`, &want)

	for at, got := range drawn {
		for i, said := range got {
			sameButForRounding(t, want[at][i], said, "at "+at)
		}
	}
}
