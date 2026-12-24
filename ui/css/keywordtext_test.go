package css //nolint:testpackage // tests the unexported writer

import "testing"

func TestAKeywordIsWrittenAsTheOneWordOfItsValue(t *testing.T) {
	write := keywordMoving(map[string]bool{"auto": false, "isolate": true})

	if got := write(true); got != "isolate" {
		t.Errorf("%q, want isolate", got)
	}
}

func TestAKeywordOfSeveralWordsIsLeftToItsDeclaredValue(t *testing.T) {
	write := keywordMoving(map[string]bool{"auto": false, "normal": false, "isolate": true})

	if got := write(false); got != "" {
		t.Errorf("%q, want none of the two words", got)
	}
	if got := write("isolate"); got != "" {
		t.Errorf("%q, want nothing for a value of another type", got)
	}
}
