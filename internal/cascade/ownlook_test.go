package cascade_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// styledUnder styles root under a sheet of the page's, as a browser's Document does.
func styledUnder(t *testing.T, root *dom.Node, text string) *cascade.Transitions {
	t.Helper()
	sheet, _ := css.Parse("page.css", text)
	tr := cascade.NewUsualTransitions()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, []*rules.Sheet{sheet})

	return tr
}

// controls are one of each control that has a look of its own, in an html element.
func controls() (*dom.Node, []*dom.Node) {
	root := dom.NewElement(dom.HTML)
	all := []*dom.Node{
		dom.NewElement(dom.Button), dom.NewElement(dom.Textarea), dom.NewElement(dom.Select),
	}
	for _, kind := range []string{"text", "submit", "checkbox", "range", "color", "search"} {
		input := dom.NewElement(dom.Input)
		input.SetAttr("type", kind)
		all = append(all, input)
	}
	root.Append(all...)

	return root, all
}

func TestAControlThatLosesItsLookIsMatchedOnce(t *testing.T) {
	for name, sheet := range map[string]string{
		"as it is":        "",
		"with a border":   "button, input, select, textarea { border: 1px solid red; background: white; }",
		"appearance none": "button, input, select, textarea { appearance: none; }",
	} {
		root, all := controls()

		tr := styledUnder(t, root, sheet)

		assert.Equal(t, len(all)+1, tr.Matches(), name)
	}
}

// TestALookLeftOutIsAsIfItWasNeverMatched styles controls at random, with what the look
// leaves out taken from the first match, and with a second match that never sees it.
func TestALookLeftOutIsAsIfItWasNeverMatched(t *testing.T) {
	t.Cleanup(func() { cascade.SetMatchedAgain(false) })

	for seed := range uint64(400) {
		text := randomControlSheet(rand.New(rand.NewPCG(seed, 1835)))
		once := stylesOfControls(t, text, false)
		again := stylesOfControls(t, text, true)

		for i := range once {
			require.Equal(t, again[i], once[i], "seed %d, control %d of\n%s", seed, i, text)
		}
	}
}

func stylesOfControls(t *testing.T, sheet string, again bool) []*computed.Computed {
	t.Helper()
	cascade.SetMatchedAgain(again)
	root, all := controls()
	for i, n := range all {
		n.AddClass(fmt.Sprint("c", i%3))
		if i%4 == 0 {
			n.SetAttr("style", "border-color: revert; --own: 1px")
		}
	}

	styledUnder(t, root, sheet)

	styles := make([]*computed.Computed, len(all))
	for i, n := range all {
		styles[i] = dom.Data(n).Style
	}

	return styles
}

func randomControlSheet(r *rand.Rand) string {
	selectors := []string{
		"button", "input", "select, textarea", ".c0", ".c1", "*", "input[type]", ":root > *",
		"button:-ember-native", "input:-ember-plain, .c2", ".c1:-ember-native, .c1",
	}
	declarations := []string{
		"border: 1px solid red", "border: revert", "border: var(--b)", "border-radius: 4px", "background: white",
		"background-color: var(--none)", "appearance: none", "appearance: auto", "appearance: var(--a)", "all: unset",
		"all: revert", "padding: 3px !important", "padding: revert-layer", "--b: 2px dashed blue", "--a: none",
		"box-shadow: 0 0 2px red", "color: inherit", "writing-mode: vertical-rl", "border-inline-width: 5px",
		"font: 20px serif", "border-width: 7px !important", "--b: revert",
	}

	var b strings.Builder
	for range 2 + r.IntN(6) {
		b.WriteString(selectors[r.IntN(len(selectors))] + " { ")
		for range 1 + r.IntN(3) {
			b.WriteString(declarations[r.IntN(len(declarations))] + "; ")
		}
		b.WriteString("}\n")
	}

	return b.String()
}
