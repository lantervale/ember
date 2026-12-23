package css_test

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

func TestARuleWrittenInGoHasItsText(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	control := selector.Tag("select")
	wide := style.Width.Px(120)

	for text, rule := range map[string]style.Ruleset{
		".item { width: 120px; }":                       style.Rule(item, wide),
		".item { width: 33.3333333%; }":                 style.Rule(item, style.Width.Is(style.Percent(33.3333333))),
		".item { width: min-content; }":                 style.Rule(item, style.Width.Is(style.MinContent)),
		".item { width: inherit; }":                     style.Rule(item, style.Width.As(style.Inherit)),
		".item { width: 120px; width: auto; }":          style.Rule(item, wide, style.Width.Is(style.Auto)),
		".item, select:hover::before { width: 120px; }": style.Rule(item, wide).Also(control.Hover().Before()),
		"select:-ember-native { width: 120px; }":        style.Rule(control, wide).While(style.NativeLook),
		"select:-ember-base-select { width: 120px; }":   style.Rule(control, wide).While(style.BaseSelectLook),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, err := css.RuleText(rule)
			require.NoError(t, err)
			assert.Equal(t, text, written)

			typed, warns := css.SheetOf("item", rule)
			require.Empty(t, warns)
			parsed, warns := css.Parse("item.css", written)
			require.Empty(t, warns)
			assert.Equal(t, parsed.String(), typed.String())
		})
	}
}

func TestAValueWithoutATextIsAnErrorNamingItsProperty(t *testing.T) {
	t.Parallel()
	unsaid := rules.NewDeclaration(rules.Parts{Name: "width", Specified: "wide", Read: true})
	rule := style.Rule(selector.Class("item"), unsaid)

	_, err := css.RuleText(rule)
	require.ErrorContains(t, err, "width")

	typed, _ := css.SheetOf("item", rule)
	assert.Contains(t, typed.String(), "/* css: the value of width has no text */")
}

// unsaid are the properties of the default sheet whose values are read once but
// have no text yet; one leaves the list as its longhand gets a writer.
var unsaid = []string{}

// TestTheDefaultSheetIsWrittenFromItsValues writes each value the default sheet
// reads at parse without its source, as a rule written in Go has it: what the
// text says must be that value.
func TestTheDefaultSheetIsWrittenFromItsValues(t *testing.T) {
	t.Parallel()
	sheet, warns := css.Parse("default.css", css.Default+css.BrowserDefault)
	require.Empty(t, warns)

	var missing []string
	said := 0
	for _, rule := range sheet.Rules {
		for _, d := range rule.Declarations() {
			value, read := d.Specified()
			if !read && d.Keyword() == rules.NoKeyword {
				continue
			}

			bare := rules.NewDeclaration(rules.Parts{
				Name:      d.Name(),
				Keyword:   d.Keyword(),
				Specified: value,
				Read:      read,
			})
			text, err := css.RuleText(style.Rule(selector.Any(), bare))
			if err != nil {
				missing = append(missing, d.Name())
				continue
			}

			again, warns := css.Parse("again.css", text)
			require.Empty(t, warns, text)
			readAgain := again.Rules[0].Declarations()[0]
			valueAgain, _ := readAgain.Specified()
			assert.Equal(t, value, valueAgain, text)
			assert.Equal(t, d.Keyword(), readAgain.Keyword(), text)
			said++
		}
	}

	slices.Sort(missing)
	assert.Equal(t, unsaid, slices.Compact(missing))
	assert.Greater(t, said, 100)
}
