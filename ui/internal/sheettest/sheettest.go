// Package sheettest holds the check a sheet's typed values are written back
// with, for the tests of the sheets ember ships.
package sheettest

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// WritesItsValues writes each value sheet reads at parse from that value alone,
// as a rule written in Go has it, and holds the text to say the same value. It
// is how many it wrote, and the properties whose values have no text, each once.
func WritesItsValues(t *testing.T, sheet *css.Sheet) (int, []string) {
	t.Helper()
	said := 0
	var unsaid []string
	for _, rule := range sheet.Rules {
		for _, declaration := range rule.Declarations() {
			value, read := declaration.Specified()
			if !read && declaration.Keyword() == rules.NoKeyword {
				continue
			}

			text, err := css.RuleText(style.Rule(selector.Any(), withoutSource(&declaration)))
			if err != nil {
				unsaid = append(unsaid, declaration.Name())
				continue
			}

			again, warns := css.Parse("again.css", text)
			require.Empty(t, warns, text)
			written := again.Rules[0].Declarations()[0]
			valueAgain, _ := written.Specified()
			assert.Equal(t, value, valueAgain, text)
			assert.Equal(t, declaration.Keyword(), written.Keyword(), text)
			said++
		}
	}
	slices.Sort(unsaid)

	return said, slices.Compact(unsaid)
}

// withoutSource is d with its value alone, not the text it was read from.
func withoutSource(d *rules.Declaration) rules.Declaration {
	value, read := d.Specified()

	return rules.NewDeclaration(rules.Parts{
		Name:      d.Name(),
		Keyword:   d.Keyword(),
		Specified: value,
		Read:      read,
	})
}
