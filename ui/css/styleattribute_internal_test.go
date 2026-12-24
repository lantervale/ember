package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAStyleAttributeSaysNothingWithoutTheLanguage(t *testing.T) {
	t.Parallel()
	const text = "color: red; nothing: 1"

	declared, warnings := noStyleReader{}.declared(text, true)
	assert.Empty(t, declared)
	assert.Empty(t, warnings)

	declared, warnings = styleReaderPlug.declared(text, true)
	assert.Len(t, declared, 1)
	assert.Len(t, warnings, 1)
}
