package css //nolint:testpackage // tests the unexported writer

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestAKeywordIsWrittenAsTheOneWordOfItsValue(t *testing.T) {
	get := func(c *computed.Computed) *bool { return &c.Isolate }
	write := keywordText(get, map[string]bool{"auto": false, "isolate": true})
	c := computed.Blank()

	c.Isolate = true

	if got := write(c); got != "isolate" {
		t.Errorf("%q, want isolate", got)
	}
}

func TestAKeywordOfSeveralWordsIsLeftToItsDeclaredValue(t *testing.T) {
	get := func(c *computed.Computed) *bool { return &c.Isolate }
	write := keywordText(get, map[string]bool{"auto": false, "normal": false, "isolate": true})
	c := computed.Blank()

	if got := write(c); got != "" {
		t.Errorf("%q, want none of the two words", got)
	}
}
