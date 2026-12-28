package fonts //nolint:testpackage // tests unexported internals

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/varfont/varfonttest"
)

func TestATextMeasuredAgainInTheSameFontIsNotShapedAgain(t *testing.T) {
	s := Builtin()
	f := computed.Font{Family: []string{"Go"}, Size: 20, Weight: 400}

	first := s.Advance(f, "office")
	kept := s.advances.kept()
	again := s.Advance(f, "office")
	repeated := s.advances.kept()
	s.Advance(f, "officer")

	assert.Equal(t, first, again)
	assert.Equal(t, 1, kept)
	assert.Equal(t, 1, repeated, "the same text is read, not measured again")
	assert.Equal(t, 2, s.advances.kept(), "another text is measured anew")
}

func TestTheAdvancesKeptLeaveWhenAFaceArrives(t *testing.T) {
	s, featuredTTF := featured(t)
	f := computed.Font{Family: []string{"Varied", "Go"}, Size: 20, Weight: 400}
	before := s.Advance(f, "office")

	loaded(t, s, Descriptors{Family: "Varied", Weight: 400, WeightMax: 400, AutoWeight: true,
		Stretch: 100, StretchMax: 100, AutoStretch: true}, varfonttest.Build(varfonttest.Options{Source: featuredTTF}))
	forgotten := s.advances.kept()
	after := s.Advance(f, "office")

	assert.Equal(t, 0, forgotten, "a face arriving drops what was measured")
	assert.NotEqual(t, before, after, "measured in the face that arrived, which ligates")
	assert.Equal(t, 1, s.advances.kept())
}

func TestTheAdvancesKeptAreBoundedTheOlderHalfLeavingFirst(t *testing.T) {
	key := func(letter string) advanceKey { return advanceKey{text: strings.Repeat(letter, largestBlock)} }
	var two measures
	two.keep(key("a").pack(nil), measured{})
	two.keep(key("b").pack(nil), measured{})
	a := advances{limit: 2 * two.bytes()}

	a.put(key("a"), measured{width: 1})
	a.put(key("b"), measured{width: 2})
	_, hasA := a.get(key("a"))
	a.put(key("c"), measured{width: 3})
	a.put(key("d"), measured{width: 4})
	_, stillA := a.get(key("a"))
	_, hasB := a.get(key("b"))

	assert.True(t, hasA, "read from the older half")
	assert.True(t, stillA, "and so moved to the newer, which outlived the turn")
	assert.False(t, hasB, "the older half left with its turn")
	assert.LessOrEqual(t, a.kept(), 4)
}

func TestASetKeepsNoMeasureWhenToldToKeepNone(t *testing.T) {
	s := Builtin()
	f := computed.Font{Family: []string{"Go"}, Size: 20, Weight: 400}

	s.KeepMeasured(0)
	s.Advance(f, "office")

	assert.Equal(t, 0, s.advances.kept())
}
