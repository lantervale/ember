package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// Two elements holding the same custom properties settle a late value once between
// them, unless the element itself was asked something.
func TestASettledValueIsKeptUnlessTheElementItselfAnswered(t *testing.T) {
	t.Parallel()
	asks := map[string]struct {
		ask   func(x *ctx)
		kept  bool
		reads []string
	}{
		"nothing":           {ask: func(*ctx) {}, kept: true},
		"a custom property": {ask: func(x *ctx) { x.Custom("--w") }, kept: true, reads: []string{"--w"}},
		"its place":         {ask: func(x *ctx) { x.SiblingPlace() }},
		"an attribute":      {ask: func(x *ctx) { x.Attribute("data-w") }},
		"the environment":   {ask: func(x *ctx) { x.Environment("titlebar-area-width") }},
		"a random number":   {ask: func(x *ctx) { x.RandomNumber("--key") }},
	}

	for asked, c := range asks {
		t.Run(asked, func(t *testing.T) {
			t.Parallel()
			cache := &varsCache{}
			customs := computed.Customs{}.With("--w", computed.Custom{Value: "2px"})
			declaration := &rules.Declaration{}
			settles := 0
			settle := func(x *ctx, _ any) (any, rules.Keyword, bool) {
				settles++
				c.ask(x)

				return settles, rules.NoKeyword, true
			}

			first, firstShared := sharingCustoms(cache, customs).settled(settle, declaration, nil)
			second, secondShared := sharingCustoms(cache, customs).settled(settle, declaration, nil)

			assert.Equal(t, LateEntry{Specified: 1, Ok: true, Reads: c.reads}, first)
			assert.Equal(t, c.kept, firstShared)
			assert.Equal(t, c.kept, secondShared)
			assert.Equal(t, c.kept, first.Specified == second.Specified && first.Ok == second.Ok)
			assert.Equal(t, c.kept, len(cache.subs.entries) == 1)
		})
	}
}

// sharingCustoms is an element that holds customs, its settled values in cache.
func sharingCustoms(cache *varsCache, customs computed.Customs) *ctx {
	style := computed.Blank()
	style.Customs = customs

	return &ctx{
		c:         style,
		node:      dom.NewElement(dom.Div),
		env:       &measures{},
		varsCache: cache,
	}
}
