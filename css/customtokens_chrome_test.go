//go:build chrome

package css_test

import (
	"testing"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// The four WPT cases of css-variables/variable-declaration (14, 53, 54, 55): a
// variable substituted beside a word or another variable is two tokens, written
// apart, and the colour read from them is invalid.
func TestACustomOfTwoTokensIsWrittenAndReadAsChromes(t *testing.T) {
	for name, declared := range map[string]string{
		"a variable then a word":               "--a: var(--b)red; --b: orange;",
		"two variables":                        "--a: var(--b)var(--c); --b: orange; --c: red;",
		"a fallback then a variable":           "--a: var(--b,orange)var(--c); --c: red;",
		"a variable then a fallback":           "--a: var(--b)var(--c,red); --b: orange;",
		"a number then a unit":                 "--a: var(--n)px; --n: 10;",
		"a variable then a word, spaced":       "--a: var(--b) red; --b: orange;",
		"two variables in a function":          "--a: rgb(var(--n)var(--n) 0 0); --n: 1;",
		"a variable then a word in a function": "--a: light-dark(var(--o)red, blue); --o: orange;",
	} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			embercss.AddSheet(d, `div { color: green } span { color: red; `+declared+` color: var(--a); width: var(--a) }`)
			d.Body().Append(html.Div(html.Span(ui.Text("x"))))

			props := varsCompared([]string{"--a"})
			props["color"] = compared["color"]
			matchChromeProps(t, d, props, 0)
		})
	}
}
