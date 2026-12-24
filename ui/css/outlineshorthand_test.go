package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/css"
)

func TestAnOutlineIsWrittenColourFirst(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "red solid 2px", css.ShorthandOf("outline", []string{"red", "solid", "2px"}))
	assert.Equal(t, "currentcolor solid 2px", css.ShorthandOf("outline", []string{"currentcolor", "solid", "2px"}))
}
