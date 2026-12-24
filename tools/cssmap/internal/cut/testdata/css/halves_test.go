package css

import "testing"

type helper struct{}

func (helper) tokens() []Token { return oneToken() }

func oneToken() []Token { return []Token{{Text: kwAuto}} }

func TestTokens(t *testing.T) {
	if !oneToken()[0].auto() {
		t.Fail()
	}
}

func TestComputed(t *testing.T) { _ = Computed{} }

func TestPrivate(t *testing.T) { (&ctx{}).run() }

func TestResolvedThroughAHelper(t *testing.T) {
	_ = depth(&ctx{}, helper{}.tokens())
}

func TestExportedOfBoth(t *testing.T) {
	_, _ = Computed{}, Token{}
}

func TestConstants(t *testing.T) { _ = []any{propDepth, kwAuto, Moving} }

func TestSecondName(t *testing.T) { _ = ranked }

func TestAPrivateField(t *testing.T) {
	_ = Computed{}.shared
	_ = Token{}
}
