package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithoutADefaultLookElementsStartFromNoRule(t *testing.T) {
	t.Parallel()

	assert.Empty(t, noLook(false, false).Rules)
	assert.Empty(t, noLook(true, true).Rules)
}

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
