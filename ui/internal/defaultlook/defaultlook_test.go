package defaultlook_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/internal/defaultlook"
)

func TestADocumentStartsFromTheLookItAsksFor(t *testing.T) {
	t.Parallel()
	family, plain := rulesIn(agent.RootFamily()), rulesIn(agent.Default())
	browsers := rulesIn(agent.BrowserDefault())
	tests := map[string]struct {
		browser, ownFamily bool
		rules              int
	}{
		"a game's":                      {false, false, family + plain},
		"a browser's":                   {true, false, family + plain + browsers},
		"a game's of its own family":    {false, true, plain},
		"a browser's of its own family": {true, true, plain + browsers},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			look := cascade.DefaultLookPlug(cascade.LookAsked{
				Browser:   tt.browser,
				OwnFamily: tt.ownFamily,
			})

			assert.Len(t, look.Rules, tt.rules)
			assert.NotEmpty(t, look.Hints)
			assert.Same(t, look, defaultlook.Of(tt.browser, tt.ownFamily), "one sheet, shared")
		})
	}
}

func rulesIn(runs []rules.Run) int {
	count := 0
	for _, run := range runs {
		count += len(run.Rules)
	}

	return count
}

func TestTheDefaultLookReadsNoStateAwayFromItsElement(t *testing.T) {
	t.Parallel()
	for _, r := range defaultlook.Of(false, false).Rules {
		for _, sel := range r.Selectors() {
			selectors.StateReads(sel, func(_ []*selectors.Compound, states dom.State, beside bool) {
				assert.False(t, beside, "%s reads a state beside: every Document would pay for it", sel)
				assert.Zero(t, states&dom.Hover, "%s reads hover above: every Document would pay for it", sel)
			})
		}
	}
}
