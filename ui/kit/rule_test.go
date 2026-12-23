package kit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/kit"
)

// readRule is a rule of a sheet: its selectors in their canonical text, and its
// declarations as written, one space between words.
type readRule struct {
	selectors    []string
	declarations []string
}

// rulesOf are the rules of a sheet's text, in order.
func rulesOf(t *testing.T, text string) []readRule {
	t.Helper()
	d := ui.NewDocument()
	sheet := embercss.AddSheet(d, text)
	require.Empty(t, d.Warnings())

	var rules []readRule
	for _, written := range sheet.Rules() {
		before, after, _ := strings.Cut(written, "{")
		selectors, err := css.ParseSelectors(before)
		require.NoError(t, err, written)

		var r readRule
		for _, s := range selectors {
			r.selectors = append(r.selectors, s.String())
		}
		for d := range strings.SplitSeq(strings.TrimSuffix(strings.TrimSpace(after), "}"), ";") {
			if words := strings.Fields(d); len(words) > 0 {
				r.declarations = append(r.declarations, strings.Join(words, " "))
			}
		}
		rules = append(rules, r)
	}

	return rules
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
