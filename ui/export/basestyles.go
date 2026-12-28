package export

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui"
)

// baseAttribute marks the elements of one base style (ui.BaseStyle).
const baseAttribute = "data-ember-base"

// checkedAttribute marks an element of HTML given ui.Check while it is checked, which is
// not written as an input.
const checkedAttribute = "data-ember-checked"

// stated is what the base styles of an element declare while it is what asked says, a
// selector that weighs nothing, "" for always.
type stated struct {
	asked string
	text  string
}

// baseParts are the base styles of n, in the order they apply.
func baseParts(d *ui.Document, n *dom.Node) []stated {
	var parts []stated
	rules.BaseStyles(n, func(s *rules.Style) {
		for _, part := range s.StyleParts() {
			parts = append(parts, statedOf(d, part))
		}
	})

	return parts
}

func statedOf(d *ui.Document, part rules.Conditional) stated {
	asked := conditionText(part.Condition)
	if part.Of != "" {
		asked += "::" + part.Of
	}
	text := css.OwnText(nil, "", part.Declarations)

	return stated{
		asked: asked,
		text:  inline(d, text, nil),
	}
}

// ownPartsAttribute marks the elements that the same styles of their own (ui.Styled) give
// a part, a placeholder, which a style attribute cannot say.
const ownPartsAttribute = "data-ember-own-parts"

// ownParts are what the styles of n's own say of its parts, in the order they apply.
func ownParts(d *ui.Document, n *dom.Node) []stated {
	var parts []stated
	before, after := rules.Pieces(n)
	for _, piece := range slices.Concat(before, after) {
		if piece.Style == nil {
			continue
		}
		for _, part := range piece.Style.StyleParts() {
			if part.Of == "" {
				continue
			}
			part.Declarations = importantly(part.Declarations)
			parts = append(parts, statedOf(d, part))
		}
	}

	return parts
}

// importantly is declarations each !important.
func importantly(declarations []*rules.Declaration) []*rules.Declaration {
	all := make([]*rules.Declaration, len(declarations))
	for i, d := range declarations {
		important := rules.Important(*d)
		all[i] = &important
	}

	return all
}

// ownPartStyles writes what d's elements' own styles say of their parts, over the
// program's sheets, as the cascade has them.
func ownPartStyles(b *strings.Builder, d *ui.Document) {
	written := map[string]bool{}
	for n := range withDescendants(d.HTML()) {
		parts := ownParts(d, n)
		name := baseName(parts)
		if written[name] {
			continue
		}
		written[name] = true
		for _, part := range parts {
			fmt.Fprintf(b, "[%s=%q]%s { %s }\n", ownPartsAttribute, name, part.asked, part.text)
		}
	}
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
	if c.State.Has(dom.Checked) {
		b.WriteString(":where(:is(:checked, [" + checkedAttribute + "]))")
	}
	for _, s := range c.Is {
		fmt.Fprintf(&b, ":where(%s)", s)
	}
	for _, p := range c.Parents {
		fmt.Fprintf(&b, ":where(*%s > *)", conditionText(p.Condition))
	}

	return b.String()
}

// baseName is what baseAttribute holds on the elements whose base styles are
// parts.
func baseName(parts []stated) string {
	sum := fnv.New64a()
	for _, part := range parts {
		fmt.Fprintf(sum, "%s { %s }\n", part.asked, part.text)
	}

	return strconv.FormatUint(sum.Sum64(), 36)
}

// baseStyles writes the base styles of d's elements over the default look and under
// the program's sheets, as the cascade has them: the rules of each that differs.
func baseStyles(b *strings.Builder, d *ui.Document) {
	written := map[string]bool{}
	for n := range withDescendants(d.HTML()) {
		parts := baseParts(d, n)
		name := baseName(parts)
		if len(parts) == 0 || written[name] {
			continue
		}
		if len(written) == 0 {
			b.WriteString("@layer ember-base-style {\n")
		}
		written[name] = true
		for _, part := range parts {
			fmt.Fprintf(b, "[%s=%q]%s { %s }\n", baseAttribute, name, part.asked, part.text)
		}
	}
	if len(written) > 0 {
		b.WriteString("}\n")
	}
}
