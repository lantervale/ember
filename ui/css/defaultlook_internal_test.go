package css

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
	"github.com/lantervale/ember/ui/internal/agent"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestTheDefaultLookIsTheOneTheDocumentAsksFor(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		browser, ownFamily bool
		want               *Sheet
	}{
		"a game's":                      {false, false, userAgent()},
		"a browser's":                   {true, false, browserAgent()},
		"a game's of its own family":    {false, true, ownFamilyUserAgent()},
		"a browser's of its own family": {true, true, ownFamilyBrowserAgent()},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Same(t, tt.want, agentLook(tt.browser, tt.ownFamily))
		})
	}
}

func TestTheDefaultLookReadsNoStateAwayFromItsElement(t *testing.T) {
	t.Parallel()
	for _, r := range userAgent().Rules {
		for _, sel := range r.Selectors() {
			selectors.StateReads(sel, func(_ []*selectors.Compound, states dom.State, beside bool) {
				assert.False(t, beside, "%s reads a state beside: every Document would pay for it", sel)
				assert.Zero(t, states&dom.Hover, "%s reads hover above: every Document would pay for it", sel)
			})
		}
	}
}

func TestTheLooksOwnHintsReadNoText(t *testing.T) {
	t.Parallel()
	hinted := map[string]struct {
		element, attribute, value string
	}{
		"a cell's colour":    {"td", "bgcolor", "red"},
		"a table's border":   {"table", "border", "2"},
		"a picture's width":  {"img", "width", "10"},
		"a font's faces":     {"font", "face", "Go, monospace"},
		"a block's lines":    {"p", "align", "center"},
		"a page's picture":   {"body", "background", "a.png"},
		"a list's letters":   {"ol", "type", "A"},
		"a line of a colour": {"hr", "color", "red"},
	}

	for name, tt := range hinted {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			written := []rules.Attribute{{Name: tt.attribute, Value: tt.value}}
			var declared []rules.Declaration
			for _, hint := range agent.Hints() {
				onItself := hint.From != rules.TableAttributes && slices.Contains(hint.Elements, tt.element)
				if onItself && slices.Contains(hint.Attributes, tt.attribute) {
					declared = append(declared, hint.Declares(written)...)
				}
			}

			assert.NotEmpty(t, declared)
			for _, d := range declared {
				assert.Nil(t, d.Source(), d.Name())
			}
		})
	}
}

func TestOnlyADefaultSheetsRuleIsTheAgents(t *testing.T) {
	t.Parallel()
	root, target := dom.NewElement(dom.Div), dom.NewElement(dom.P)
	root.Append(target)
	red := style.Rule(selector.Tag("p"), style.Color(style.Hex("#f00")))
	sheet, _ := SheetOf("page", red)
	tr := &Transitions{}
	tr.Compute(root, []*rules.Sheet{sheet})

	var agents, authors int
	for _, f := range tr.Element(target).applying() {
		if f.agent {
			agents++
			assert.NotSame(t, sheet, f.sheet)
			continue
		}
		authors++
		assert.Same(t, sheet, f.sheet)
	}

	assert.Positive(t, agents)
	assert.Equal(t, 1, authors)
}
