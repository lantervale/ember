package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// customsDeclared are the custom properties of an element that declares written
// over the parent's, worked out with no context: only answers.
func customsDeclared(t *testing.T, written string, parent map[string]string) (computed.Customs, fontReads) {
	t.Helper()

	declarations, warnings := ParseInline(written)
	require.Empty(t, warnings)
	var customs []*Declaration
	var font fontDeclarations
	for i := range declarations {
		d := &declarations[i]
		switch d.Name() {
		case propFontSize:
			font.size = d
		case propLineHeight:
			font.lineHeight = d
		default:
			customs = append(customs, d)
		}
	}
	inherited := computed.Customs{}
	for name, text := range parent {
		inherited = inherited.With(name, computed.Custom{Value: text})
	}

	return declaredCustoms(answered{customs: parent}, customs, font, inherited)
}

func TestDeclaredCustomsNeedNoContext(t *testing.T) {
	t.Parallel()

	parent := map[string]string{"--kept": "1px", "--changed": "2px"}
	cases := map[string]struct {
		written string
		want    map[string]string
	}{
		"none": {"", map[string]string{"--kept": "1px", "--changed": "2px"}},
		"one more": {
			"--own: 3px",
			map[string]string{"--kept": "1px", "--changed": "2px", "--own": "3px"},
		},
		"one changed": {"--changed: 4px", map[string]string{"--kept": "1px", "--changed": "4px"}},
		"through another": {
			"--changed: var(--own); --own: 5px",
			map[string]string{"--kept": "1px", "--changed": "5px", "--own": "5px"},
		},
		"initial takes it away": {"--changed: initial", map[string]string{"--kept": "1px"}},
		"inherit keeps it": {
			"--changed: inherit",
			map[string]string{"--kept": "1px", "--changed": "2px"},
		},
		"a cycle takes both away": {
			"--changed: var(--own); --own: var(--changed)",
			map[string]string{"--kept": "1px"},
		},
		"nothing to stand for": {"--changed: var(--none)", map[string]string{"--kept": "1px"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			customs, _ := customsDeclared(t, tc.written, parent)

			got := map[string]string{}
			for name, custom := range customs.All() {
				got[name] = customValueText(custom.Value)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestACycleTakesWhatReadsItAwayButItsFallback(t *testing.T) {
	t.Parallel()

	customs, font := customsDeclared(t, "--a: var(--b); --b: var(--a); --c: var(--a); --d: var(--a, 3px)", nil)

	for _, name := range []string{"--a", "--b", "--c"} {
		_, set := customs.Get(name)
		assert.False(t, set, name)
	}
	kept, set := customs.Get("--d")
	assert.True(t, set, "it reads the cycle and is not in it")
	assert.Equal(t, "3px", customValueText(kept.Value))
	assert.Equal(t, fontReads{}, font, "the font is in no cycle")
}

func TestAnAnimatedCustomIsReadInPlaceOfTheDeclaredOne(t *testing.T) {
	t.Parallel()

	declarations, warnings := ParseInline("--a: 1px; --b: 2px")
	require.Empty(t, warnings)
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), env: &measures{}}
	x.over = []override{
		{index: -1, custom: "--a", value: "6px"},
		{index: -1, custom: "--b", unset: true},
	}

	x.customs(cascaded{custom: []*Declaration{&declarations[0], &declarations[1]}})

	moved, set := customOf(x, "--a").value, customOf(x, "--a").has
	assert.True(t, set)
	assert.Equal(t, "6px", join(trim(moved)))
	assert.False(t, customOf(x, "--b").has)
}
