package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestAComputedMathFunctionIsWrittenAsChromeSimplifiesIt(t *testing.T) {
	for _, c := range []struct{ declaration, want string }{
		{"flex-basis: min(1in)", "96px"},
		{"flex-basis: clamp(1px, 2px, 3px)", "2px"},
		{"flex-basis: min(1px + 1%)", "calc(1% + 1px)"},
		{"flex-basis: calc(1% - 1px)", "calc(1% - 1px)"},
		{"flex-basis: hypot(0% + 3px, 0% + 4px)", "calc(5px)"},
		{"flex-basis: abs(10%)", "abs(10%)"},
		{"flex-basis: calc(10px + abs(10%))", "calc(10px + abs(10%))"},
		{"flex-basis: min(1px + 1%, 50px)", "min(1% + 1px, 50px)"},
		{"flex-basis: max(10%, 5px)", "max(10%, 5px)"},
		{"flex-basis: round(up, 10%, 5px)", "round(up, 10%, 5px)"},
		{"flex-basis: calc(2 * min(10%, 30px) + 10px)", "calc(10px + 2 * min(10%, 30px))"},
		{"flex-grow: calc(1.5 + 1)", "2.5"},
		{"flex-basis: 10%", "10%"},
		{"flex-basis: calc(0px)", "0px"},
		{"z-index: calc(2.5 / 2)", "1"},
		{"z-index: calc(-3 / 2)", "-1"},
		{"order: min(0.6)", "1"},
		{"opacity: calc(log(0))", "0"},
		{"opacity: calc(round(1, 0))", "0"},
		{"flex-grow: calc(sign(-0))", "0"},
		{"flex-grow: calc(round(1, 0))", "calc(round(1, 0))"},
		{"flex-basis: calc(min(10%, 20%) * 2)", "20%"},
		{"flex-basis: calc(sign(10%) * 100px)", "calc(sign(10%) * 100px)"},
	} {
		decls, warns := ParseInline(c.declaration, Browser())
		require.Empty(t, warns, c.declaration)
		require.Len(t, decls, 1, c.declaration)
		x := readBackOn(readOf(&ctx{c: computed.Blank()}))

		got := x.computedText(decls[0].Name(), items(sourceOf(&decls[0]).value))

		assert.Equal(t, c.want, got, c.declaration)
	}
}
