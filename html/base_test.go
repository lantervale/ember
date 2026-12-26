package html_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

// noBackground is background: none as its longhands, which is how internal/agent says it.
// The kit says the two that show: nothing under its base sets the seven others.
const noBackground = "background-image: none; background-color: initial; " +
	"background-repeat: initial; background-position-x: initial; " +
	"background-position-y: initial; background-size: initial; " +
	"background-attachment: initial; background-origin: initial; background-clip: initial"

const kitsNoBackground = "background-color: transparent; background-image: none"

// The kit writes its base with public names only, so its rules stand twice.
func TestTheKitsBaseIsTheLooksWordForWord(t *testing.T) {
	t.Parallel()
	kits := ruleTexts(t, rules.SetOf(kit.Base()).Runs)
	for i, rule := range kits {
		kits[i] = strings.Replace(rule, kitsNoBackground, noBackground, 1)
	}

	assert.Equal(t, ruleTexts(t, rules.SetOf(agent.Base()).Runs), kits)
}

func TestTheOptionsOfAListBoxLookTheSame(t *testing.T) {
	t.Parallel()

	assert.NotEqual(t, listBoxes(), listBoxes(embercss.CSS("option { color: red }")))
	assert.Equal(t, listBoxes(), listBoxes(threeSets()))
	assert.Equal(t, listBoxes(ui.BrowserSheets()), listBoxes(ui.BrowserSheets(), threeSets()))
}

// listBoxes are the computed values of three list boxes, the first in focus, and of
// their options: a chosen one, one chosen and disabled, one in a group.
func listBoxes(options ...ui.DocumentOption) []string {
	doc := usual.Document(options...)
	var parts []*ui.Node
	for _, attribute := range []ui.Arg{
		ui.Attr("id", "plain"),
		ui.Attr("disabled", ""),
		ui.Attr("dir", "rtl"),
	} {
		chosen := html.Option(
			ui.Attr("selected", ""),
			ui.Text("a"),
		)
		off := html.Option(
			ui.Attr("disabled", ""),
			ui.Attr("selected", ""),
			ui.Text("b"),
		)
		inGroup := html.Option(ui.Text("c"))
		group := html.Optgroup("group", inGroup)
		list := html.Select(
			ui.Attr("multiple", ""),
			ui.Attr("size", "4"),
			attribute,
			chosen,
			off,
			group,
		)
		doc.Body().Append(list)
		parts = append(parts, list, chosen, off, group, inGroup)
	}

	doc.Layout(geom.V2(800, 600))
	doc.Focus(parts[0])
	doc.Layout(geom.V2(800, 600))

	looks := make([]string, 0, len(parts))
	for _, part := range parts {
		looks = append(looks, computed(doc, part))
	}

	return looks
}
