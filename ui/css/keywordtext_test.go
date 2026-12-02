package css //nolint:testpackage // tests the unexported writer

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAKeywordIsWrittenAsTheOneWordOfItsValue(t *testing.T) {
	get := func(c *style.Computed) *bool { return &c.Isolate }
	write := keywordText(get, map[string]bool{"auto": false, "isolate": true})
	var c style.Computed

	c.Isolate = true

	if got := write(&c); got != "isolate" {
		t.Errorf("%q, want isolate", got)
	}
}

func TestAKeywordOfSeveralWordsIsLeftToItsDeclaredValue(t *testing.T) {
	get := func(c *style.Computed) *bool { return &c.Isolate }
	write := keywordText(get, map[string]bool{"auto": false, "normal": false, "isolate": true})
	var c style.Computed

	if got := write(&c); got != "" {
		t.Errorf("%q, want none of the two words", got)
	}
}
