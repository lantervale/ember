package css //nolint:testpackage // reads the specified forms the package registers

import "testing"

func TestASpecifiedFontSizeAdjustLeavesExHeightUnsaid(t *testing.T) {
	for _, c := range []struct{ written, want string }{
		{"ex-height 0.5", "0.5"},
		{"ex-height from-font", "from-font"},
		{"cap-height 0.8", "cap-height 0.8"},
		{"none", "none"},
	} {
		decls, _ := ParseInline("font-size-adjust: " + c.written)

		got := SpecifiedOf(decls[0])

		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.written, got, c.want)
		}
	}
}
