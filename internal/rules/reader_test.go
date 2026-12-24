package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/rules"
)

func TestWithoutALanguageATextIsAnEmptySheet(t *testing.T) {
	reader := rules.CurrentReader()
	how := rules.Reading{From: "https://example.org/a.css", Browser: true}

	whole, warns := reader.Sheet("style", "p { color: red }", how)
	assert.Empty(t, whole.Rules)
	assert.Empty(t, warns)

	parts, warns := reader.Rules("style", "p { color: red }", how)
	assert.Empty(t, parts)
	assert.Empty(t, warns)

	joined, warns := reader.Joined("style", "print", []*rules.Sheet{whole})
	assert.Empty(t, joined.Rules)
	assert.Empty(t, warns)

	assert.Empty(t, reader.Imported(whole))
	assert.Same(t, whole, reader.WithImports(whole, nil))
	assert.True(t, reader.Refused(whole))
	assert.Empty(t, reader.Written(whole))

	text, encoding := reader.Decoded([]byte("p {}"), "windows-1252")
	assert.Equal(t, "p {}", text)
	assert.Empty(t, encoding)
}

func TestAReaderIsPluggedAndTakenOut(t *testing.T) {
	without := rules.CurrentReader()
	t.Cleanup(func() { rules.PlugReader(nil) })
	mine := struct{ rules.Reader }{without}

	rules.PlugReader(mine)
	assert.Equal(t, mine, rules.CurrentReader())

	rules.PlugReader(nil)
	assert.Equal(t, without, rules.CurrentReader())
}
