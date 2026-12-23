//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/rules"
)

// sheetText is what a sheet keeps of the text it was read from, for the
// language to write it back and to follow its imports. A sheet made
// without text has none of it.
type sheetText struct {
	// src is the sheet's text, for one read as a browser reads it.
	src string
	// rule is the text of a sheet ParseRules read, its one rule, and block
	// where that rule's { stands in it; 0 for none.
	rule  string
	block int
	// refused is set for a sheet ParseRules read whose rule is a style
	// rule a browser refuses whole, its selector being none.
	refused bool
	// nests are its style rules with rules nested in them, and its
	// @scope rules, which it writes back as they were written.
	nests []nest
	// joined are the sheets a sheet Join made stands for, and within the
	// media query list Join put them all in.
	joined []*Sheet
	within string
	// imports are its @import rules; a sheet Imported made has none, and
	// stands for base with the sheets spliced in.
	imports []Import
	base    *Sheet
	spliced []splice
}

// Refused reports whether the one rule of a sheet ParseRules read is a
// style rule a browser refuses whole, its selector being none: a
// selector naming an element ui has none of is no reason.
func (s *Sheet) Refused() bool { return s.written.refused }

// Text is the text of a sheet ParseRules read: its one rule, as it was
// written.
func (s *Sheet) Text() string { return s.written.rule }

// Written is Text with the rule's selectors as CSSOM writes them, each
// Selector's String joined by ", ": what a script reads as the rule's
// selectorText. A style rule holding rules is written as CSSOM writes
// it, its declarations and each rule in it on a line of their own, the
// nested rules' selectors relative to it with their &; an at-rule is
// written as it was.
func (s *Sheet) Written() string { return ruleWritten(s) }

// ruleWritten is the text of the one rule of s as CSSOM writes it:
// Written.
func ruleWritten(s *Sheet) string {
	if len(s.written.nests) == 1 && len(s.Rules) > 0 && s.Rules[0].nest == 1 && !strings.HasPrefix(s.written.rule, "@") {
		return s.written.nests[0].cssom
	}
	plain := len(s.Rules) == 1 && s.written.block > 0 && !strings.HasPrefix(s.written.rule, "@")
	if !plain {
		return s.written.rule
	}
	written := make([]string, len(s.Rules[0].Selectors()))
	for i, sel := range s.Rules[0].Selectors() {
		written[i] = selectorWritten(sel)
	}

	return strings.Join(written, ", ") + " " + s.written.rule[s.written.block:]
}

// String writes the sheet's rules back as CSS, each in the @media rules
// it stands in, without what was dropped or its @font-face rules. A
// sheet read as a browser's is its own text, as it was written: what ui
// dropped of it is a browser's to read.
func (s *Sheet) String() string { return sheetWritten(s) }

// sheetWritten is s written back as CSS: String.
func sheetWritten(s *Sheet) string {
	if s.browser && s.written.base != nil {
		return importedText(s)
	}
	if s.browser && s.written.joined != nil {
		var b strings.Builder
		for _, part := range s.written.joined {
			b.WriteString(part.String())
			b.WriteString("\n")
		}
		if s.written.within != "" {
			return "@media " + s.written.within + " {\n" + b.String() + "}\n"
		}
		return b.String()
	}
	if s.browser {
		if s.written.rule != "" {
			return s.written.rule
		}
		return s.written.src
	}
	var b strings.Builder
	b.WriteString(paletteRules(s.palettes))
	nested := make([]bool, len(s.written.nests))
	for _, r := range s.Rules {
		if r.nest > 0 {
			if nested[r.nest-1] {
				continue
			}
			nested[r.nest-1] = true
		}
		writeRule(&b, s, r)
	}
	for _, k := range s.Keyframes {
		for _, m := range k.media {
			b.WriteString("@media " + s.media[m].Written() + " { ")
		}
		b.WriteString("@keyframes " + k.written + " {")
		for _, f := range k.Frames() {
			b.WriteString(" " + strconv.FormatFloat(float64(f.At())*100, 'f', -1, 32) + "% {")
			for _, d := range f.Declarations() {
				b.WriteString(" " + declarationText(&d) + ";")
			}
			b.WriteString(" }")
		}
		b.WriteString(" }" + strings.Repeat(" }", len(k.media)) + "\n")
	}
	for _, pt := range s.PositionTries {
		b.WriteString("@position-try " + pt.Name() + " {")
		for _, d := range pt.Declarations() {
			b.WriteString(" " + declarationText(&d) + ";")
		}
		b.WriteString(" }\n")
	}
	for _, cs := range s.CounterStyles {
		for _, m := range cs.media {
			b.WriteString("@media " + s.media[m].Written() + " { ")
		}
		b.WriteString(cs.String() + strings.Repeat(" }", len(cs.media)) + "\n")
	}
	for _, r := range s.properties {
		b.WriteString(r.written + "\n")
	}
	for _, f := range s.functions {
		b.WriteString(f.written + "\n")
	}
	return b.String()
}

// writeRule writes r, a rule of s, in the rules it stands in; the first
// rule read from a nest stands for the whole nest, as written.
func writeRule(b *strings.Builder, s *Sheet, r sheetRule) {
	var n nest
	containers, starting, scope := r.Containers(), r.Starting(), r.Scope()
	if r.nest > 0 {
		n = s.written.nests[r.nest-1]
		r.media = r.media[:len(r.media)-n.media]
		containers = containers[:len(containers)-n.containers]
		starting = starting && !n.starting
		for range n.scopes {
			scope = scope.Parent()
		}
	}
	for _, m := range r.media {
		b.WriteString("@media " + s.media[m].Written() + " { ")
	}
	closing := len(r.media) + len(containers)
	if starting {
		b.WriteString("@starting-style { ")
		closing++
	}
	for _, c := range containers {
		b.WriteString("@container " + c.Written() + " { ")
	}
	for _, sr := range rules.ScopeChain(scope) {
		b.WriteString("@scope " + sr.Written() + " { ")
		closing++
	}
	if r.nest > 0 {
		b.WriteString(n.text + strings.Repeat(" }", closing) + "\n")
		return
	}
	for i, sel := range r.Selectors() {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(selectorWritten(sel) + lookWritten(r.Look()))
	}
	b.WriteString(" {")
	for _, d := range r.Declarations() {
		b.WriteString(" " + declarationText(&d) + ";")
	}
	b.WriteString(" }" + strings.Repeat(" }", closing) + "\n")
}

// importedText is a sheet Imported made as a browser's sheet written
// out: its named layers in their order, each imported sheet's text in
// its import's layer and media, then its own text.
func importedText(s *Sheet) string {
	var b strings.Builder
	var names []string
	for _, full := range s.layers {
		if !strings.Contains(full, anonymous) {
			names = append(names, full)
		}
	}
	if len(names) > 0 {
		b.WriteString("@layer " + strings.Join(names, ", ") + ";\n")
	}
	for _, sp := range s.written.spliced {
		var open, closing string
		if sp.imp.layer > 0 {
			name := s.written.base.layers[sp.imp.layer-1]
			if strings.Contains(name, anonymous) {
				name = ""
			} else {
				name += " "
			}
			open, closing = "@layer "+name+"{\n", "}\n"
		}
		for _, m := range sp.imp.media {
			open += "@media " + s.media[m].Written() + " {\n"
			closing += "}\n"
		}
		b.WriteString(open + strings.TrimSpace(sp.sheet.String()) + "\n" + closing)
	}
	b.WriteString(s.written.base.String())
	return b.String()
}

// splice is a sheet Imported put where its import stands.
type splice struct {
	imp   Import
	sheet *Sheet
}

// nest is a style rule with rules nested in it, or an @scope rule, as
// written: the first rule read from it stands in its media, containers,
// @starting-style and @scope rules, and as many more of each as it
// opened itself before that rule.
type nest struct {
	text              string
	media, containers int
	starting          bool
	scopes            int
	// cssom is the nest as CSSOM writes a rule holding rules: Written.
	cssom string
}

// nestText is the CSSOM text of a rule holding rules, built as the rule
// is read: its head (a style rule's selectors as CSSOM writes them, a
// group rule's name and prelude as written) and its parts, each a run
// of declarations or a rule, in order.
type nestText struct {
	head  string
	parts []string
	// group is set for a group rule, whose empty block CSSOM writes on
	// two lines, where a style rule's is one.
	group bool
}

// String is the text as CSSOM writes a rule holding rules: each part on
// a line of its own, two spaces in; a rule holding none in one line, a
// group rule holding none on two.
func (n *nestText) String() string {
	if len(n.parts) == 0 && n.group {
		return n.head + " {\n}"
	}
	if len(n.parts) == 0 {
		return n.head + " { }"
	}
	var b strings.Builder
	b.WriteString(n.head + " {\n")
	for _, part := range n.parts {
		b.WriteString("  " + part + "\n")
	}
	b.WriteString("}")
	return b.String()
}

// line is the text as CSSOM writes a style rule holding no rule: its
// declarations in one line.
func (n *nestText) line() string {
	if len(n.parts) == 0 {
		return n.head + " { }"
	}
	return n.head + " { " + strings.Join(n.parts, " ") + " }"
}

// declsText is decls as CSSOM writes a run of them.
func declsText(decls []Declaration) string {
	written := make([]string, len(decls))
	for i, d := range decls {
		written[i] = declarationText(&d) + ";"
	}
	return strings.Join(written, " ")
}
