package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

// The pseudo-classes of shadow trees and custom states, which ui has
// none of, are read as a browser reads them, and match nothing.
func TestShadowTreePseudoClassesAreReadAndMatchNothing(t *testing.T) {
	for src, want := range map[string]string{
		":state(--foo)":                         ":state(--foo)",
		"input[type=\"foo\"]:state(checked)":    "input[type=\"foo\"]:state(checked)",
		"p::part(inner):state(bar)::before":     "p::part(inner):state(bar)::before",
		":has-slotted":                          ":has-slotted",
		":has-slotted(bar)":                     ":has-slotted(bar)",
		":has-slotted(.class, :not(.x))":        ":has-slotted(.class, :not(.x))",
		":has-slotted(foo) + :has-slotted(bar)": ":has-slotted(foo) + :has-slotted(bar)",
		":not(:has-slotted(foo))":               ":not(:has-slotted(foo))",
		":host(:is(.a, .b+.c, .d))":             ":host(:is(.a, .b+.c, .d))",
		":host-context(.dark) p":                ":host-context(.dark) p",
	} {
		sels, err := css.ParseSelectors(src)
		require.NoError(t, err, src)
		require.Len(t, sels, 1, src)
		assert.Equal(t, want, css.SelectorText(sels[0]), src)
	}
	for _, src := range []string{":state(", ":state()", ":state(a b)", ":state(0)", ":has-slotted()", ":has-slotted(0)",
		":has-slotted(div > span)", ":host(.a, .b)", ":host(div .a)", ":host(:not(.a .b))", "my-input::after:state(foo)"} {
		if _, err := css.ParseSelectors(src); err == nil {
			t.Errorf("%q is read", src)
		}
	}
}

func TestAPartMayEndWithAHighlight(t *testing.T) {
	for src, want := range map[string]string{
		"p::part(x)::highlight(foo)": "p::part(x)::highlight(foo)",
		"::part(x)::spelling-error":  "::part(x)::spelling-error",
	} {
		sels, err := css.ParseSelectors(src)
		if err != nil || len(sels) != 1 {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if got := css.SelectorText(sels[0]); got != want {
			t.Errorf("%q is written %q, want %q", src, got, want)
		}
	}
	for _, src := range []string{"::part(x)::highlight(foo):hover", "::part(x)::highlight(foo)::before",
		"::part(x)::highlight"} {
		if _, err := css.ParseSelectors(src); err == nil {
			t.Errorf("%q is read", src)
		}
	}
}

func TestAPartHasNoHostOrSlotOfItsOwn(t *testing.T) {
	for _, src := range []string{"::part(mypart):host", "::part(mypart):host-context(:hover)",
		"::part(mypart):has-slotted"} {
		if _, err := css.ParseSelectors(src); err == nil {
			t.Errorf("%q is read", src)
		}
	}
	if _, err := css.ParseSelectors("p::part(inner):state(--open)"); err != nil {
		t.Errorf("a part keeps its custom states: %v", err)
	}
}
