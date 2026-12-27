package cascade //nolint:testpackage // asks the restyler which pseudo-elements a sheet may style

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestADocumentWithoutPseudoElementRulesLooksForNone(t *testing.T) {
	red := style.Color(style.Hex("#f00"))
	quoted := style.Rule(selector.Tag("q").Before(), red)
	plain := style.Rule(selector.Tag("p"), red)
	made, warns := SheetOf("t", quoted, plain)
	require.Empty(t, warns)
	p := with(el(dom.P, ""), dom.NewText("x"))
	root := page(p)
	r := restyler{
		sheets:   []*rules.Sheet{made},
		m:        &matcher{},
		pm:       &matcher{},
		computed: new(int),
	}

	r.run(root, false)

	for _, pseudo := range []string{"before", "after", "marker", "selection"} {
		assert.False(t, r.may(p, pseudo), "only a q is in a bucket of ::before")
	}
	assert.False(t, dom.Data(root).Counts(), "nothing counts in a tree without list numbers, counters or quotes")
}
