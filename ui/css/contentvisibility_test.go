package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestContentVisibilityComputesToItsKeyword(t *testing.T) {
	for _, c := range []struct {
		value string
		want  computed.ContentVisibility
	}{
		{"visible", computed.ContentVisible},
		{"auto", computed.ContentAuto},
		{"Hidden", computed.ContentHidden},
	} {
		tr, _, d, _ := animationPage(t, "div { content-visibility: "+c.value+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropContentVisibility)

		assert.Equal(t, c.want, styleOf(d).ContentVisibility, c.value)
		assert.Equal(t, c.value == "Hidden", got == "hidden", c.value)
	}
	assert.Error(t, validate(computed.PropContentVisibility, componentsOf("none")))
}
