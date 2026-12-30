package cascade //nolint:testpackage // stands for the language as the style attribute's reader

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// countingReader is a language that warns of every text it reads, and counts them.
type countingReader struct{ read []string }

func (c *countingReader) Declared(text string, _ bool) ([]rules.Declaration, []rules.Warning) {
	c.read = append(c.read, text)

	return nil, []rules.Warning{{Msg: text}}
}

func (c *countingReader) Attribute(string, string) []rules.Declaration { return nil }

func (c *countingReader) FieldColour(string) (values.Color, bool) { return values.Color{}, false }

func TestAStyleAttributeIsReadOnceForItsText(t *testing.T) {
	reader := &countingReader{}
	before := StyleReaderPlug
	StyleReaderPlug = reader
	t.Cleanup(func() { StyleReaderPlug = before })
	one, two := attrs(el(dom.Div, "one"), "style", "a"), attrs(el(dom.Div, "two"), "style", "a")
	root := page(one, two)
	tr := NewTransitions()

	warns := tr.Compute(root, nil)

	assert.Equal(t, []string{"a"}, reader.read, "one text, read once")
	assert.Len(t, warns, 2, "its warnings are each element's")

	two.SetAttr("style", "b")
	warns = tr.Compute(root, nil)

	assert.Equal(t, []string{"a", "b"}, reader.read, "only the changed text")
	assert.Len(t, warns, 1, "the warning of the one element restyled")
}
