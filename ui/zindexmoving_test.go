package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestZIndexReadsItsIntegerWhileItMoves(t *testing.T) {
	sheet := "@keyframes z { from { z-index: -2 } to { z-index: 5 } }\n" +
		"div { position: relative; animation: z 100s linear -30s }"

	assert.Equal(t, "0", computedFontPart(t, sheet, "z-index"))
}
