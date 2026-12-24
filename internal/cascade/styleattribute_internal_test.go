package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAStyleAttributeSaysNothingWithoutTheLanguage(t *testing.T) {
	t.Parallel()
	const text = "color: red; nothing: 1"

	declared, warnings := noStyleReader{}.Declared(text, true)
	assert.Empty(t, declared)
	assert.Empty(t, warnings)

	declared, warnings = StyleReaderPlug.Declared(text, true)
	assert.Len(t, declared, 1)
	assert.Len(t, warnings, 1)
}
