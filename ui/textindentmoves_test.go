package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnIndentMovesFromItsInitialValue(t *testing.T) {
	const sheet = "@keyframes in { from { text-indent: initial } to { text-indent: 20px } }\n" +
		"div { animation: in 100s linear -50s }"

	assert.Equal(t, "10px", computedHyphenation(t, sheet, "text-indent"))
}
