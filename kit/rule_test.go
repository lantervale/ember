package kit_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/kit"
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

// variableRead is a sheet's reading of a variable, with or without a fallback.
var variableRead = regexp.MustCompile(`var\((--[a-z-]+)[^)]*\)`)

// standIns is text with a value of its own in place of each variable it reads, so a
// shorthand made of one splits into its longhands and still says which it reads.
func standIns(t *testing.T, text string) string {
	t.Helper()
	values := map[string]string{
		"--panel-color":              "#010101",
		"--border-color":             "#020202",
		"--light-text":               "#030303",
		"--muted-color":              "#040404",
		"--accent-color":             "#050505",
		"--hover-color":              "#060606",
		"--active-color":             "#070707",
		"--window-color":             "#080808",
		"--window-bar":               "#090909",
		"--window-edge":              "#0a0a0a",
		"--button-color":             "#0b0b0b",
		"--disabled-color":           "#0c0c0c",
		"--button-text-shadow-color": "#202020",
		"--field-color":              "#212121",
		"--field-hover-border-color": "#222222",
		"--disabled-border-color":    "#232323",
		"--track-color":              "#242424",
		"--selected-color":           "#252525",
		"--selected-text-color":      "#303030",
		"--button-selected-color":    "#313131",
		"--well-color":               "#262626",
		"--switch-color":             "#121212",
		"--switch-knob-color":        "#131313",
		"--row-stripe-color":         "#0d0d0d",
		"--row-hover-color":          "#0e0e0e",
		"--row-selected-color":       "#0f0f0f",
		"--row-selected-text-color":  "#101010",
		"--row-dimmed-text-color":    "#111111",
		"--font-size":                "1001px",
		"--label-width":              "1002px",
		"--field-width":              "1003px",
	}

	return variableRead.ReplaceAllStringFunc(text, func(read string) string {
		name := variableRead.FindStringSubmatch(read)[1]
		require.Contains(t, values, name)

		return values[name]
	})
}

// rulesOf are the rules of a sheet's text, in order.
func rulesOf(t *testing.T, text string) []readRule {
	t.Helper()
	sheet, warns := css.Parse("look.css", standIns(t, text))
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
	if strings.HasPrefix(d.Name(), "--") {
		return []setting{variableSetting(t, d)}
	}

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

// variableSetting is d, which gives a variable of the palette its colour or its size,
// however its text spells it.
func variableSetting(t *testing.T, d style.Declaration) setting {
	t.Helper()
	text, err := css.RuleText(style.Rule(selector.Any(), d))
	require.NoError(t, err)
	_, value, _ := strings.Cut(strings.TrimSuffix(text, "; }"), d.Name()+":")

	property := "color"
	if strings.Contains(value, "px") {
		property = "width"
	}

	given, warns := css.ParseInline(property + ":" + value)
	require.Empty(t, warns)
	require.Len(t, given, 1)
	specified, read := given[0].SpecifiedFor(property)
	require.True(t, read, value)

	return setting{property: d.Name(), value: specified}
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

// textOf is rulesets as CSS text, in order.
func textOf(t *testing.T, rulesets []style.Ruleset) string {
	t.Helper()
	var written strings.Builder
	for _, ruleset := range rulesets {
		text, err := css.RuleText(ruleset)
		require.NoError(t, err)
		written.WriteString(text + "\n")
	}

	return written.String()
}

// TestTheRulesWrittenInGoAreThoseOfTheirSheet holds each look written in Go to
// the CSS it was written from, kept in testdata/look.
func TestTheRulesWrittenInGoAreThoseOfTheirSheet(t *testing.T) {
	sheets, err := filepath.Glob("testdata/look/*.css")
	require.NoError(t, err)

	inGo := kit.Looks()
	assert.Len(t, inGo, len(sheets), "a sheet for each look")

	for _, sheet := range sheets {
		name := strings.TrimSuffix(filepath.Base(sheet), ".css")
		t.Run(name, func(t *testing.T) {
			written, failed := os.ReadFile(sheet)
			require.NoError(t, failed)
			require.Contains(t, inGo, name)

			want := rulesOf(t, string(written))
			assert.NotEmpty(t, want)
			assert.Equal(t, want, rulesOf(t, textOf(t, inGo[name])))
		})
	}
}
