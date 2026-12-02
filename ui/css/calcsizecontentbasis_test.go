package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/css"
)

func TestOnlyAFlexBasisTakesACalcSizeOfContent(t *testing.T) {
	_, warns := css.ParseInline("flex-basis: calc-size(content, size + 15px)", css.Browser())
	assert.Empty(t, warns, "flex-basis takes content as its basis")

	_, warns = css.ParseInline("width: calc-size(content, size + 15px)", css.Browser())
	assert.NotEmpty(t, warns, "width doesn't")
}
