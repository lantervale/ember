package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASpecifiedTextTransformIsWrittenInChromesOrder(t *testing.T) {
	assert.Equal(t, "capitalize full-width full-size-kana",
		Specified("text-transform", componentsOf("full-size-kana full-width capitalize")))
	assert.Equal(t, "none", Specified("text-transform", componentsOf("NONE")))
}
