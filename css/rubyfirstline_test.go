package css //nolint:testpackage // reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestARubyTakesTheFirstLineOfItsBlockAlone(t *testing.T) {
	annotation := el(dom.Rt, "")
	annotation.Append(dom.NewText("over"))
	ruby := el(dom.Ruby, "")
	ruby.Append(dom.NewText("base"))
	ruby.Append(annotation)
	block := el(dom.Div, "")
	block.Append(ruby)
	s := sheet(t, `
div::first-line { letter-spacing: 3px; ruby-position: under; }
ruby::first-line, rt::first-line { letter-spacing: 9px; }
`)

	Compute(page(block), []*Sheet{s})

	for name, node := range map[string]*dom.Node{"ruby": ruby, "annotation": annotation} {
		line := dom.Data(node).FirstLine()
		if assert.NotNil(t, line, name) {
			assert.Equal(t, float32(3), line.LetterSpacing.Px, name)
			assert.Equal(t, computed.RubyUnder, line.RubyPosition, name)
		}
	}
}

func TestAnAnnotationsOwnFirstLineIsNone(t *testing.T) {
	annotation := el(dom.Rt, "")
	annotation.Append(dom.NewText("over"))
	ruby := el(dom.Ruby, "")
	ruby.Append(dom.NewText("base"))
	ruby.Append(annotation)
	s := sheet(t, "rt::first-line { letter-spacing: 9px; }")

	Compute(page(ruby), []*Sheet{s})

	assert.Nil(t, dom.Data(annotation).FirstLine())
}
