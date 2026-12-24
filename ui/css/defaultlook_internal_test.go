package css

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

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
	sheet, _ := cascade.SheetOf("page", red)
	tr := &cascade.Transitions{}
	tr.Compute(root, []*rules.Sheet{sheet})

	var agents, authors int
	for _, f := range tr.Element(target).Applying() {
		if f.Agent {
			agents++
			assert.NotSame(t, sheet, f.Sheet)
			continue
		}
		authors++
		assert.Same(t, sheet, f.Sheet)
	}

	assert.Positive(t, agents)
	assert.Equal(t, 1, authors)
}
