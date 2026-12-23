package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/sheettest"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// widthOf is the width size as a typed rule holds it.
func widthOf(size style.Size) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{Name: "width", Specified: size, Read: true})
}

func TestARuleWrittenInGoHasItsText(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	control := selector.Tag("select")
	wide := widthOf(style.Px(120))
	inherited := rules.NewDeclaration(rules.Parts{Name: "width", Keyword: style.Inherit})

	for text, rule := range map[string]style.Ruleset{
		".item { width: 120px; }":                       style.Rule(item, wide),
		".item { width: 33.3333333%; }":                 style.Rule(item, widthOf(style.Percent(33.3333333))),
		".item { width: min-content; }":                 style.Rule(item, widthOf(style.MinContent)),
		".item { width: inherit; }":                     style.Rule(item, inherited),
		".item { width: 120px; width: auto; }":          style.Rule(item, wide, widthOf(style.Auto)),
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

func TestTheDefaultSheetIsWrittenFromItsValues(t *testing.T) {
	t.Parallel()
	sheet, warns := css.Parse("default.css", css.Default()+css.BrowserDefault())
	require.Empty(t, warns)

	said, unsaid := sheettest.WritesItsValues(t, sheet)

	assert.Empty(t, unsaid, "properties whose values have no text")
	assert.Greater(t, said, 100)
}
