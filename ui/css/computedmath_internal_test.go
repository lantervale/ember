package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestAComputedMathFunctionIsWrittenAsChromeSimplifiesIt(t *testing.T) {
	for _, c := range []struct{ declaration, want string }{
		{"width: min(1in)", "96px"},
		{"width: clamp(1px, 2px, 3px)", "2px"},
		{"width: min(1px + 1%)", "calc(1% + 1px)"},
		{"width: calc(1% - 1px)", "calc(1% - 1px)"},
		{"width: hypot(0% + 3px, 0% + 4px)", "calc(5px)"},
		{"width: abs(10%)", "abs(10%)"},
		{"width: calc(10px + abs(10%))", "calc(10px + abs(10%))"},
		{"width: min(1px + 1%, 50px)", "min(1% + 1px, 50px)"},
		{"width: max(10%, 5px)", "max(10%, 5px)"},
		{"width: max(10%, 2em)", "max(10%, 32px)"},
		{"width: round(up, 10%, 5px)", "round(up, 10%, 5px)"},
		{"width: calc(2 * min(10%, 30px) + 10px)", "calc(10px + 2 * min(10%, 30px))"},
		{"flex-grow: calc(1.5 + 1)", "2.5"},
		{"width: 10%", "10%"},
		{"width: calc(0px)", "0px"},
		{"z-index: calc(2.5 / 2)", "1"},
		{"z-index: calc(-3 / 2)", "-1"},
		{"order: min(0.6)", "1"},
		{"opacity: calc(log(0))", "0"},
		{"opacity: calc(round(1, 0))", "0"},
		{"flex-grow: calc(sign(-0))", "0"},
		{"flex-grow: calc(round(1, 0))", "calc(round(1, 0))"},
		{"width: calc(min(10%, 20%) * 2)", "20%"},
		{"width: calc(sign(10%) * 100px)", "calc(sign(10%) * 100px)"},
	} {
		name, _, _ := strings.Cut(c.declaration, ":")
		sh := sheet(t, "p { "+c.declaration+" }")
		p := el(dom.P, "p")
		tr := cascade.NewTransitions()
		tr.Compute(page(p), []*Sheet{sh})

		got, has := Inspect(tr.Element(p)).ComputedValue(name)

		require.True(t, has, c.declaration)
		assert.Equal(t, c.want, got, c.declaration)
	}
}
