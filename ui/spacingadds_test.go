package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnAddedSpacingIsAddedToTheElementsOwn(t *testing.T) {
	for _, property := range []string{"letter-spacing", "word-spacing"} {
		keyframes := "@keyframes wider { from { " + property + ": 100px } to { " + property + ": 200px } }\n"
		added := keyframes + "div { " + property + ": 50px; animation: wider 100s linear -50s; animation-composition: add }"
		accumulated := keyframes +
			"div { " + property + ": 50px; animation: wider 100s linear -50s; animation-composition: accumulate }"

		assert.Equal(t, "200px", computedHyphenation(t, added, property), property)
		assert.Equal(t, "200px", computedHyphenation(t, accumulated, property), property)
	}
}
