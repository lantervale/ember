package export

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui"
)

// defaultAttribute marks the elements of one default style (ui.DefaultStyle).
const defaultAttribute = "data-ember-default"

// defaultStyleText is what the default styles of n declare now, "" for none.
func defaultStyleText(d *ui.Document, n *dom.Node) string {
	declared := rules.DefaultStyled(n)
	if len(declared) == 0 {
		return ""
	}

	return inline(d, css.OwnText(nil, "", declared), nil)
}

// defaultName is what defaultAttribute holds on the elements whose default styles declare
// text.
func defaultName(text string) string {
	sum := fnv.New64a()
	_, _ = sum.Write([]byte(text))

	return strconv.FormatUint(sum.Sum64(), 36)
}

// defaultStyles writes the default styles of d's elements over the default look and under
// the program's sheets, as the cascade has them: a rule for each that differs.
func defaultStyles(b *strings.Builder, d *ui.Document) {
	written := map[string]bool{}
	for n := range withDescendants(d.HTML()) {
		text := defaultStyleText(d, n)
		name := defaultName(text)
		if text == "" || written[name] {
			continue
		}
		if len(written) == 0 {
			b.WriteString("@layer ember-default-style {\n")
		}
		written[name] = true
		fmt.Fprintf(b, "[%s=%q] { %s }\n", defaultAttribute, name, text)
	}
	if len(written) > 0 {
		b.WriteString("}\n")
	}
}
