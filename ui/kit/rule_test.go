package kit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// readRule is a rule of a sheet: its selectors in their canonical text, and what
// it sets, in order.
type readRule struct {
	selectors []string
	settings  []setting
}

// setting is a property and its value: what the parser reads of it, a longhand at
// a time, or its text where only an element settles it.
type setting struct {
	property string
	value    any
}

// rulesOf are the rules of a sheet's text, in order.
func rulesOf(t *testing.T, text string) []readRule {
	t.Helper()
	sheet, warns := css.Parse("look.css", text)
	require.Empty(t, warns)

	rules := make([]readRule, 0, len(sheet.Rules))
	for _, written := range sheet.Rules {
		var r readRule
		for _, s := range written.Selectors() {
			r.selectors = append(r.selectors, s.String())
		}
		for _, d := range written.Declarations() {
			r.settings = append(r.settings, settingsOf(t, d)...)
		}
		rules = append(rules, r)
	}

	return rules
}

// settingsOf is what d sets: padding and its four sides say the same.
func settingsOf(t *testing.T, d style.Declaration) []setting {
	t.Helper()
	longhands := css.LonghandsOf(d.Name())
	if len(longhands) == 0 {
		longhands = []string{d.Name()}
	}

	if d.Keyword() == style.Initial {
		return firstSettings(t, d)
	}

	settings := make([]setting, 0, len(longhands))
	for _, name := range longhands {
		value, read := d.SpecifiedFor(name)
		if !read {
			return []setting{writtenSetting(t, d)}
		}
		settings = append(settings, setting{property: name, value: value})
	}

	return settings
}

// firstSettings is what d sets, the initial value of a property of a border's
// picture, which a border's text writes out.
func firstSettings(t *testing.T, d style.Declaration) []setting {
	t.Helper()
	border, warns := css.ParseInline("border: 0")
	require.Empty(t, warns)

	for _, written := range border {
		value, read := written.SpecifiedFor(d.Name())
		if read {
			return []setting{{property: d.Name(), value: value}}
		}
	}

	return []setting{writtenSetting(t, d)}
}

// writtenSetting is d with its value as its text says it.
func writtenSetting(t *testing.T, d style.Declaration) setting {
	t.Helper()
	text, err := css.RuleText(style.Rule(selector.Any(), d))
	require.NoError(t, err)

	return setting{property: d.Name(), value: text}
}

// TestTheRulesWrittenInGoAreThoseOfTheirSheet holds each look written in Go to
// the CSS it was written from, kept in testdata/look until the look is typed.
func TestTheRulesWrittenInGoAreThoseOfTheirSheet(t *testing.T) {
	sheets, err := filepath.Glob("testdata/look/*.css")
	require.NoError(t, err)

	inGo := kit.LooksInGo()
	assert.Len(t, inGo, len(sheets), "a sheet for each look")

	for _, sheet := range sheets {
		name := strings.TrimSuffix(filepath.Base(sheet), ".css")
		t.Run(name, func(t *testing.T) {
			written, failed := os.ReadFile(sheet)
			require.NoError(t, failed)
			require.Contains(t, inGo, name)

			want := rulesOf(t, string(written))
			assert.NotEmpty(t, want)
			assert.Equal(t, want, rulesOf(t, inGo[name]))
		})
	}
}
