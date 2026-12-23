package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAHasLeftWithNoSelectorMatchesNothing(t *testing.T) {
	section := dom.NewElement(dom.Section)
	section.Append(dom.NewElement(dom.P))

	for _, text := range []string{"section:has(svg|p)", "section:has(> svg|p, + svg|*)"} {
		t.Run(text, func(t *testing.T) {
			read, err := css.ParseSelectors(text)
			require.NoError(t, err)

			assert.False(t, read[0].Matches(section))
		})
	}
}
