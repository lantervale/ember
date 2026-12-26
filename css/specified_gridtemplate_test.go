package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGridTemplatesAreSpecifiedAsChromeSerializesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"grid-template", "none / none", "none"},
		{"grid-template", "none", "none"},
		{"grid-template", "none / [] 0px", "none / 0px"},
		{"grid-template", "[] 10px [] / [] auto []", "10px / auto"},
		{"grid-template", `[a] "a" 10px []`, `[a] "a" 10px`},
		{"grid-template", `"a" auto`, `"a"`},
		{"grid-template", `"a" [] [] "b"`, `"a" "b"`},
		{"grid-template", `"a" [a] [b] "b"`, `"a" [a b] "b"`},
		{"grid-template", `"a" / 0`, `"a" / 0px`},
		{"grid-template", `"a" 10px [] [b] "b" 20px / 30px`, `"a" 10px [b] "b" 20px / 30px`},
		{"grid-template", `"a" auto [a] "b" auto [b] / 10px`, `"a" [a] "b" [b] / 10px`},
		{"grid-template", "inherit", "inherit"},
		{"grid", "none / none", "none"},
		{"grid", `"a  a" [a] [a] "b b"`, `"a a" [a a] "b b"`},
		{"grid", "100px / dense auto-flow 100px", "100px / auto-flow dense 100px"},
		{"grid", "dense auto-flow 1fr / 100px", "auto-flow dense 1fr / 100px"},
		{"grid", "auto-flow / 10px", "none / 10px"},
		{"grid", "auto-flow auto / 100px 100px", "none / 100px 100px"},
		{"grid", "auto / auto-flow 100px", "auto / auto-flow 100px"},
		{"grid", "auto-flow 1fr / none", "auto-flow 1fr / none"},
		{"grid", "1px / auto-flow", "1px / auto-flow"},
		{"grid", "unset", "unset"},
		{"grid", "Revert", "revert"},
		{"grid-template-rows", "auto  1fr", "auto 1fr"},
		{"grid-template-columns", "0 [a] 10px", "0px [a] 10px"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}
