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

// stated is what the default styles of an element declare while it is what asked says, a
// selector that weighs nothing, "" for always.
type stated struct {
	asked string
	text  string
}

// defaultParts are the default styles of n, in the order they apply.
func defaultParts(d *ui.Document, n *dom.Node) []stated {
	var parts []stated
	rules.Defaults(n, func(s *rules.Style) {
		for _, part := range s.StyleParts() {
			text := css.OwnText(nil, "", part.Declarations)
			parts = append(parts, stated{
				asked: conditionText(part.Condition),
				text:  inline(d, text, nil),
			})
		}
	})

	return parts
}

// conditionText is c as a selector, in :where() so that of two parts the later wins, as
// in the style.
func conditionText(c rules.Condition) string {
	var b strings.Builder
	for _, p := range pseudo {
		if c.State.Has(p.state) {
			fmt.Fprintf(&b, ":where(%s)", states(":"+p.name))
		}
	}
	for _, s := range c.Is {
		fmt.Fprintf(&b, ":where(%s)", s)
	}

	return b.String()
}

// defaultName is what defaultAttribute holds on the elements whose default styles are
// parts.
func defaultName(parts []stated) string {
	sum := fnv.New64a()
	for _, part := range parts {
		fmt.Fprintf(sum, "%s { %s }\n", part.asked, part.text)
	}

	return strconv.FormatUint(sum.Sum64(), 36)
}

// defaultStyles writes the default styles of d's elements over the default look and under
// the program's sheets, as the cascade has them: the rules of each that differs.
func defaultStyles(b *strings.Builder, d *ui.Document) {
	written := map[string]bool{}
	for n := range withDescendants(d.HTML()) {
		parts := defaultParts(d, n)
		name := defaultName(parts)
		if len(parts) == 0 || written[name] {
			continue
		}
		if len(written) == 0 {
			b.WriteString("@layer ember-default-style {\n")
		}
		written[name] = true
		for _, part := range parts {
			fmt.Fprintf(b, "[%s=%q]%s { %s }\n", defaultAttribute, name, part.asked, part.text)
		}
	}
	if len(written) > 0 {
		b.WriteString("}\n")
	}
}
