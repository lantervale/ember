package shape_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/shape"
)

func TestARunsKeyTellsItFromTheOthers(t *testing.T) {
	type asked struct {
		run           []shape.Glyph
		before, after string
	}
	runs := map[string]asked{
		"two letters":                {run: []shape.Glyph{{ID: 7, Char: 'a'}, {ID: 8, Char: 'b', Cluster: 1}}},
		"other glyphs":               {run: []shape.Glyph{{ID: 7, Char: 'a'}, {ID: 9, Char: 'b', Cluster: 1}}},
		"one cluster":                {run: []shape.Glyph{{ID: 7, Char: 'a'}, {ID: 8, Char: 'b'}}},
		"after a text":               {run: []shape.Glyph{{ID: 7, Char: 'a'}, {ID: 8, Char: 'b', Cluster: 1}}, before: "x"},
		"before a text":              {run: []shape.Glyph{{ID: 7, Char: 'a'}, {ID: 8, Char: 'b', Cluster: 1}}, after: "x"},
		"a missing letter":           {run: []shape.Glyph{{Char: 'ǘ'}}},
		"another":                    {run: []shape.Glyph{{Char: 'ǜ'}}},
		"one above the first 65,536": {run: []shape.Glyph{{Char: 'ǜ' + 0x10000}}},
	}

	names := map[string]string{}
	for name, r := range runs {
		key := string(shape.AppendKey(nil, r.run, r.before, r.after))

		assert.Empty(t, names[key], "%s has the key of another", name)
		names[key] = name
	}
}
