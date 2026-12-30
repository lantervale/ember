package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestAHasOfAnUndeclaredPrefixIsRefused(t *testing.T) {
	for _, text := range []string{"section:has(svg|p)", "section:has(> svg|p, + svg|*)"} {
		t.Run(text, func(t *testing.T) {
			_, err := css.ParseSelectors(text)

			assert.Error(t, err)
		})
	}
}
