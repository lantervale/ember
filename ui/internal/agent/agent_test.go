package agent_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/agent"
)

// TestTheRulesWrittenInGoAreThoseOfTheirSheet holds the rules written in Go to
// the CSS they were written from, kept in testdata until they are typed: the
// same selectors, declarations and media queries, in the same order.
func TestTheRulesWrittenInGoAreThoseOfTheirSheet(t *testing.T) {
	tests := map[string]string{
		"testdata/default.css": agent.Default(),
		"testdata/browser.css": agent.BrowserDefault(),
	}

	for file, inGo := range tests {
		t.Run(file, func(t *testing.T) {
			written, err := os.ReadFile(file)
			require.NoError(t, err)

			want, wantWarnings := css.Parse(file, string(written))
			got, gotWarnings := css.Parse(file, inGo)

			assert.Empty(t, wantWarnings)
			assert.Empty(t, gotWarnings)
			assert.NotEmpty(t, css.SheetText(want))
			assert.Equal(t, css.SheetText(want), css.SheetText(got))
		})
	}
}
