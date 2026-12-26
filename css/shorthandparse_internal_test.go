package css

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

func TestAShorthandReadsEachLonghandAtParse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		shorthand string
		longhand  string
		share     string
	}{
		{"margin: 1em 2px", "margin-top", "1em"},
		{"margin: 1em 2px", "margin-left", "2px"},
		{"border: 3px dashed red", "border-left-style", "dashed"},
		{"border: 3px dashed red", "border-image-outset", "0"},
		{"background: red repeat-x", "background-repeat", "repeat-x"},
		{"animation: slide 2s", "animation-duration", "2s"},
		{"text-decoration: underline", "text-decoration-line", "underline"},
		{"grid-template: 1fr / 2fr", "grid-template-columns", "2fr"},
	}

	for _, c := range cases {
		declarations, _ := ParseInline(c.shorthand)
		require.NotEmpty(t, declarations, c.shorthand)

		share, read := declarations[0].SpecifiedFor(c.longhand)

		assert.True(t, read, "%s of %s", c.longhand, c.shorthand)
		assert.Equal(t, readAtParse(t, c.longhand+": "+c.share), share, "%s of %s", c.longhand, c.shorthand)
	}
}

func TestAShorthandTheElementSettlesReadsNothingAtParse(t *testing.T) {
	t.Parallel()

	for _, shorthand := range []string{"margin: inherit", "margin: var(--space)"} {
		declarations, _ := ParseInline(shorthand)
		require.NotEmpty(t, declarations, shorthand)

		_, read := declarations[0].SpecifiedFor("margin-left")

		assert.False(t, read, shorthand)
	}
}

func TestALogicalShorthandReadsWhatTheOtherSidesPlace(t *testing.T) {
	t.Parallel()
	readType := func(longhand string) reflect.Type {
		specified, _ := languageProps[longhand].read(componentsOf(properties.Known[longhand].Initial))
		return reflect.TypeOf(specified)
	}
	flows := []properties.Flow{{}, {RTL: true}}
	for _, mode := range []computed.WritingMode{computed.VerticalRL, computed.VerticalLR, computed.SidewaysLR} {
		flows = append(flows, properties.Flow{Mode: mode}, properties.Flow{Mode: mode, RTL: true})
	}

	for shorthand := range properties.FlowShorthands {
		for _, longhand := range properties.Shorthands[shorthand] {
			for _, on := range flows {
				from := on.Written(longhand)

				assert.Equal(t, readType(longhand), readType(from), "%s takes the share of %s", longhand, from)
			}
		}
	}
}
