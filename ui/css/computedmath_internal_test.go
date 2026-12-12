package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/style"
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
	} {
		decls, warns := ParseInline(c.declaration, Browser())
		require.Empty(t, warns, c.declaration)
		require.Len(t, decls, 1, c.declaration)
		x := &ctx{c: &style.Computed{}}

		got := x.computedText(decls[0].Name, items(decls[0].Value))

		assert.Equal(t, c.want, got, c.declaration)
	}
}
