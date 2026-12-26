//go:build chrome

package css_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestLongValuesAreInvalidWhereChromeSays doubles a value from one custom
// property to the next, side by side and inside functions, and asks which of
// them are still set: the last one Chrome keeps is the last one kept here.
// A function in a cycle through its own default is invalid in both.
func TestLongValuesAreInvalidWhereChromeSays(t *testing.T) {
	const links = 20
	var b strings.Builder
	b.WriteString(`
@function --endless(--x, --y: --endless(13px)) {
	result: 10px;
}
.a {
	--cycle: --endless(42px);
	--cycled: var(--cycle, invalid);
	--v0: "Something really really really long";
	--f0: "Something really really really long";
`)
	names := []string{"--cycled"}
	for i := range links {
		before, now := i, i+1
		fmt.Fprintf(&b, "--v%d: var(--v%d) var(--v%d);\n", now, before, before)
		fmt.Fprintf(&b, "--f%d: f(var(--f%d)) f(var(--f%d));\n", now, before, before)
		fmt.Fprintf(&b, "--v-set%d: if(style(--v%d): set; else: unset);\n", now, now)
		fmt.Fprintf(&b, "--f-set%d: if(style(--f%d): set; else: unset);\n", now, now)
		names = append(names, fmt.Sprintf("--v-set%d", now), fmt.Sprintf("--f-set%d", now))
	}
	b.WriteString("}")

	d := usual.Document()
	css.AddSheet(d, b.String())
	d.Body().Append(html.Div(ui.Class("a")))

	matchChromeProps(t, d, varsCompared(names), 2)
}
