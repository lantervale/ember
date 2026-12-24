package testpages

import (
	"fmt"
	"strings"
)

// TokenSheet is the sheet of an application built on design tokens, as
// GitHub's is: base tokens, tokens of meaning made of them for each theme,
// tokens of components made of those, and rules whose declarations nearly
// all read one.
func TokenSheet() string {
	var css strings.Builder
	css.WriteString(":root {\n")
	for i := range 120 {
		fmt.Fprintf(&css, "--base-color-%d: #%06x;\n", i, i*7919%0xffffff)
	}
	for i := range 24 {
		fmt.Fprintf(&css, "--base-size-%d: %dpx;\n", i, i*2)
	}
	css.WriteString("}\n")
	for t, theme := range []string{"light", "dark"} {
		fmt.Fprintf(&css, "[data-theme=%s] {\n", theme)
		for i := range 60 {
			fmt.Fprintf(&css, "--color-%d: var(--base-color-%d);\n", i, i+60*t)
		}
		css.WriteString("}\n")
	}
	css.WriteString(":root {\n")
	for i := range tokenKinds {
		fmt.Fprintf(&css, "--part-%d-fg: var(--color-%d);\n", i, i)
		fmt.Fprintf(&css, "--part-%d-bg: var(--color-%d, white);\n", i, (i+7)%60)
		fmt.Fprintf(&css, "--part-%d-pad: var(--base-size-%d);\n", i, i%12)
	}
	css.WriteString("}\n")
	for i := range tokenKinds {
		fmt.Fprintf(&css, `.part-%[1]d {
	color: var(--part-%[1]d-fg);
	background-color: var(--part-%[1]d-bg);
	padding: var(--part-%[1]d-pad) calc(var(--part-%[1]d-pad) * 2);
	border: 1px solid var(--color-%[2]d);
	border-radius: var(--base-size-3);
	width: var(--part-%[1]d-width, auto);
	min-height: var(--base-size-%[3]d);
	gap: var(--base-size-4);
	font-size: var(--base-size-%[4]d);
	line-height: calc(var(--base-size-%[4]d) * 1.5);
}
`, i, (i+11)%60, i%20, 6+i%3)
	}
	css.WriteString(`.bar {
	width: var(--done);
	height: var(--base-size-2);
	background-color: var(--color-9);
}
`)

	return css.String()
}

// tokenKinds is how many components the page of design tokens has.
const tokenKinds = 40

// TokenPage is a page of cards styled by TokenSheet. With own, each card
// has a token of its own in its style attribute, how much of it is done,
// which its bar reads and all it holds inherits.
func TokenPage(cards int, own bool) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html data-theme="light"><body>`)
	k := 0
	next := func() int { k++; return k % tokenKinds }
	for i := range cards {
		done := ""
		if own {
			done = fmt.Sprintf(` style="--done: %d.%d%%"`, i%100, i/100)
		}
		fmt.Fprintf(&b, `<section class="part-%d"%s><header class="part-%d">`, next(), done, next())
		fmt.Fprintf(&b, `<b class="part-%d">Card</b><i class="part-%d">3</i></header>`, next(), next())
		for range 4 {
			fmt.Fprintf(&b, `<p class="part-%d">Text <span class="part-%d">label</span></p>`, next(), next())
		}
		b.WriteString(`<div class="bar"></div></section>`)
	}
	b.WriteString(`</body></html>`)

	return b.String()
}
