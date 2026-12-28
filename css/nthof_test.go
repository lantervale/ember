package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

func TestNthChildOfASelectorWeighsAsAClassAndItsHeaviest(t *testing.T) {
	for selector, want := range map[string]css.Specificity{
		":nth-child(1 of li)":             {0, 1, 1},
		":nth-child(1 of .a)":             {0, 2, 0},
		":nth-child(1 of li, .a, #b)":     {1, 1, 0},
		":nth-last-child(1 of ul > li)":   {0, 1, 2},
		"li:nth-last-child(1 of :is(#b))": {1, 1, 1},
	} {
		sels, err := css.ParseSelectors(selector)
		require.NoError(t, err, selector)

		assert.Equal(t, want, sels[0].Specificity(), selector)
	}
}
