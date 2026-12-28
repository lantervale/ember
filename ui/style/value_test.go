package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

// table is an element that is only its custom properties.
type table map[string]any

func (t table) Custom(name string) (any, bool) {
	value, set := t[name]

	return value, set
}

func (table) Environment(string) (any, bool) { return nil, false }

func (table) Attribute(string) (string, bool) { return "", false }

func (table) SiblingPlace() (int, int) { return 1, 1 }

func TestALateValueIsSettledOnAnElement(t *testing.T) {
	t.Parallel()

	late := &style.Late[int]{
		For: func(el style.Element) (style.Value[int], bool) {
			value, set := el.Custom("--n")
			if !set {
				return style.Value[int]{}, false
			}
			n, isInt := value.(int)
			if !isInt {
				return style.Value[int]{Keyword: style.Inherit}, true
			}

			return style.Value[int]{Specified: n}, true
		},
	}

	settled, ok := late.For(table{"--n": 3})
	assert.True(t, ok)
	assert.Equal(t, 3, settled.Specified)
	assert.Nil(t, settled.Late, "never late again")

	inherited, ok := late.For(table{"--n": "inherit"})
	assert.True(t, ok)
	assert.Equal(t, style.Inherit, inherited.Keyword)

	_, ok = late.For(table{})
	assert.False(t, ok, "invalid on an element without the property")
}

func TestTheKeywordsAreTheCascades(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "revert-layer", style.RevertLayer.String())
	assert.True(t, style.Revert.RollsBack())
	assert.Equal(t, "", style.NoKeyword.String())
}
