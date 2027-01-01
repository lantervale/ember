package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

func TestAStyleAttributeIsAWarningWithoutTheLanguage(t *testing.T) {
	t.Parallel()
	const text = "color: red; nothing: 1"

	declared, warnings := noStyleReader{}.Declared(text, true)
	assert.Empty(t, declared)
	require.Len(t, warnings, 1)
	assert.ErrorContains(t, warnings[0], "github.com/lantervale/ember/css")

	declared, warnings = StyleReaderPlug.Declared(text, true)
	assert.Len(t, declared, 1)
	assert.Len(t, warnings, 1)
}

// Not parallel: it takes the language out and puts it back.
func TestAProgramWithoutTheLanguageIsToldOfEachStyleAttribute(t *testing.T) { //nolint:paralleltest // see above
	plugged := StyleReaderPlug
	t.Cleanup(func() { StyleReaderPlug = plugged })
	StyleReaderPlug = noStyleReader{}
	item := dom.NewElement(dom.Div)
	item.SetAttr("id", "item")
	item.SetAttr("style", "width: 40px")

	warnings := Compute(item, nil, nil)

	require.Len(t, warnings, 1)
	assert.ErrorContains(t, warnings[0], "style attribute:1:1: it is CSS text")
}
