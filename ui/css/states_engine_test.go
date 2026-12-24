package css //nolint:testpackage // reads what a sheet's index says of its states

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestASheetIndexesItsStateReads(t *testing.T) {
	red := style.Color(style.Hex("#f00"))
	link, tab, menu := selector.Tag("a"), selector.Class("tab"), selector.Class("menu")
	own := style.Rule(link.Hover(), red).Also(selector.Class("b").Focus())
	above := style.Rule(menu.Hover().Descendant(selector.Class("item")), red).Also(tab.Active().Next(tab))
	labelled := selector.Tag("label").Descendant(selector.Tag("span"))
	beside := style.Rule(selector.Tag("input").Checked().Later(labelled), red)
	wide := conditions.On(conditions.ColorBits)
	sheet := &rules.Sheet{
		Media: []*conditions.List{conditions.NewList("(color)", conditions.NewQuery(&wide))},
		Rules: []rules.SheetRule{
			{Rule: own},
			{Rule: above},
			{Rule: beside, Media: []int{0}},
		},
	}

	x := indexed(sheet)

	assert.Equal(t, dom.Hover, x.aboveStates)
	assert.Equal(t, dom.Active|dom.Checked, x.besideStates)
	var got []string
	for _, r := range x.reads {
		read := fmt.Sprint(r.on[0].String(), " -> ", r.subject.String(), " rule ", r.rule, " beside ", r.beside)
		got = append(got, read)
	}
	assert.Equal(t, []string{
		".menu:hover -> .item rule 1 beside false",
		".tab:active -> .tab rule 1 beside true",
		"input:checked -> span rule 2 beside true",
	}, got)
}

func TestTheDefaultLookReadsNoStateAwayFromItsElement(t *testing.T) {
	look := indexed(userAgent())

	assert.Zero(t, look.aboveStates&dom.Hover, "hover read above: every Document would pay for it")
	assert.Zero(t, look.besideStates, "a state read beside: every Document would pay for it")
}
