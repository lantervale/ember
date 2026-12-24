package css //nolint:testpackage // tests the unexported grammar and serialisation of contain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestContainTakesNoneAKeywordOrEachContainmentOnce(t *testing.T) {
	valid := []string{"none", "strict", "content", "size", "layout", "style", "paint", "layout size",
		"paint style", "layout style paint", "layout paint style size", "inline-size", "layout inline-size"}
	invalid := []string{"auto", "layout layout", "strict layout", "paint strict", "paint layout style paint",
		"none none", "none strict", "strict strict", "strict none", "strict content", "size layout size",
		"paint content", "size inline-size", "inline-size inline-size"}

	for _, v := range valid {
		assert.NoError(t, validate(computed.PropContain, componentsOf(v)), v)
	}
	for _, v := range invalid {
		assert.Error(t, validate(computed.PropContain, componentsOf(v)), v)
	}
}

func TestContainIsSpecifiedInItsCanonicalOrder(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"none", "none"},
		{"Strict", "strict"},
		{"layout size", "size layout"},
		{"paint style", "style paint"},
		{"layout style paint", "layout style paint"},
		{"layout paint style size", "size layout style paint"},
		{"layout inline-size", "inline-size layout"},
	} {
		assert.Equal(t, c.want, specified(computed.PropContain, componentsOf(c.src)), c.src)
	}
}

func TestContainComputesToItsShortestKeywords(t *testing.T) {
	for _, c := range []struct {
		src, want string
		set       computed.Containment
	}{
		{"none", "none", 0},
		{"strict", "strict", computed.ContainSize | computed.ContainLayout | computed.ContainStyle | computed.ContainPaint},
		{"content", "content", computed.ContainLayout | computed.ContainStyle | computed.ContainPaint},
		{"style layout paint", "content", computed.ContainLayout | computed.ContainStyle | computed.ContainPaint},
		{"size layout paint", "size layout paint", computed.ContainSize | computed.ContainLayout | computed.ContainPaint},
		{"inline-size layout style paint", "inline-size layout style paint",
			computed.ContainInlineSize | computed.ContainLayout | computed.ContainStyle | computed.ContainPaint},
	} {
		tr, _, d, _ := animationPage(t, "div { contain: "+c.src+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropContain)

		assert.Equal(t, c.want, got, c.src)
		assert.Equal(t, c.set, styleOf(d).Contain, c.src)
	}
}
