package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/css"
)

func TestTheLanguageReadsADocumentsSheets(t *testing.T) {
	t.Parallel()
	const text = `@import "b.css";
@import "c.css" print;
p { background-image: url("p.png") }`
	from := rules.Reading{From: "https://example.org/sheets/a.css"}

	read, warns := rules.CurrentReader().Sheet("a.css", text, from)
	want, wantWarns := css.Parse("a.css", text, css.From(from.From))

	assert.Equal(t, wantWarns, warns)
	assert.Equal(t, css.SheetText(want), css.SheetText(read))
	addresses := []string{"https://example.org/sheets/b.css", "https://example.org/sheets/c.css"}
	assert.Equal(t, addresses, rules.CurrentReader().Imported(read))
}

func TestTheLanguageReadsASheetAsABrowserWhenToldTo(t *testing.T) {
	t.Parallel()
	const text = `@layer base { p { color: red } }`

	_, plain := rules.CurrentReader().Sheet("style", text, rules.Reading{})
	_, browser := rules.CurrentReader().Sheet("style", text, rules.Reading{Browser: true})

	assert.NotEmpty(t, plain)
	assert.Empty(t, browser)
}

func TestTheLanguageReadsRuleByRuleAndWritesBack(t *testing.T) {
	t.Parallel()
	reader := rules.CurrentReader()

	parts, _ := reader.Rules("style", `p{color:red} p:nope(1){color:red}`, rules.Reading{Browser: true})

	require.Len(t, parts, 2)
	assert.False(t, reader.Refused(parts[0]))
	assert.True(t, reader.Refused(parts[1]))
	assert.Equal(t, css.RuleWritten(parts[0]), reader.Written(parts[0]))
	assert.NotEmpty(t, reader.Written(parts[0]))
}
