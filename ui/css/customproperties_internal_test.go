package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

// customsDeclared are the custom properties of an element that declares written
// over the parent's, worked out with no context: only answers and a reading.
func customsDeclared(t *testing.T, written string, parent map[string]string) (computed.Customs, *reading) {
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

	at := &reading{}
	read := reader{reading: at, on: answered{customs: parent}}

	return read.declaredCustoms(customs, font, inherited), at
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

func TestACycleNamesThePropertiesInIt(t *testing.T) {
	t.Parallel()

	_, at := customsDeclared(t, "--a: var(--b); --b: var(--a); --c: var(--a)", nil)

	assert.True(t, at.cyclic["--a"])
	assert.True(t, at.cyclic["--b"])
	assert.False(t, at.cyclic["--c"], "it reads the cycle and is not in it")
}

func TestAnAnimatedCustomIsReadInPlaceOfTheDeclaredOne(t *testing.T) {
	t.Parallel()

	_, at := customsDeclared(t, "--a: 1px", nil)
	read := reader{reading: at, on: answered{}}

	read.overrideCustom(override{custom: "--a", value: "6px"})
	moved, set := read.lookup("--a")
	assert.True(t, set)
	assert.Equal(t, "6px", join(trim(moved)))

	read.overrideCustom(override{custom: "--a", unset: true})
	_, set = read.lookup("--a")
	assert.False(t, set)
}
