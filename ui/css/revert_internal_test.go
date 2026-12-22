package css

import "testing"

// revertOf reads revert and revert-layer written alone, whatever the
// whitespace round them, and nothing of a value of several words.
func TestRevertOfReadsTheKeywordAloneWhateverTheWhitespace(t *testing.T) {
	for _, tc := range []struct {
		src, want string
	}{
		{"revert", "revert"},
		{"  revert-layer  ", "revert-layer"},
		{"Revert", "revert"},
		{"revert revert", ""},
		{"1px revert", ""},
		{"", ""},
		{"   ", ""},
	} {
		p := parser{toks: Tokenize(tc.src)}
		var block []Component
		for p.peek().Kind != EOF {
			block = append(block, p.component())
		}
		d := Declaration{Name: "color", Value: block}
		if got := revertOf(&d); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.src, got, tc.want)
		}
	}
}
