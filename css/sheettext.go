//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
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
	// refused is set for a sheet ParseRules read whose rule a browser refuses
	// whole: a style rule whose selector is none, or a malformed @function or
	// @import.
	refused bool
	// declares are the namespaces its @namespace rules declare, in their order.
	declares []selectors.Space
	// written is the rule as CSSOM writes it, for an @import whose url() has
	// modifiers; "" for one written as it was.
	written string
	// nests are its style rules with rules nested in them, and its
	// @scope rules, which it writes back as they were written.
	nests []nest
	// joined are the sheets a sheet Join made stands for, and within the
	// media query list Join put them all in.
	joined []*Sheet
	within string
	// imports are its @import rules; a sheet WithImports made has none, and
	// stands for base with the sheets spliced in.
	imports []Import
	base    *Sheet
	spliced []splice
}

// sourceText is what s keeps of its text, to read of any sheet and to write of
// one being made; empty, and kept nowhere, for a sheet without text.
func sourceText(s *Sheet) *sheetText {
	kept, _ := s.Source.(*sheetText)
	if kept == nil {
		return &sheetText{}
	}

	return kept
}

// Refused reports whether the one rule of a sheet ParseRules read is one a browser
// refuses whole, a malformed @function, @import or @namespace, or a style rule whose selector is none.
func Refused(s *Sheet) bool { return sourceText(s).refused }

// RuleSource is the text of a sheet ParseRules read: its one rule, as it was
// written.
func RuleSource(s *Sheet) string { return sourceText(s).rule }

// RuleWritten is RuleSource with the rule's selectors as CSSOM writes them, each
// Selector's String joined by ", ": what a script reads as the rule's
// selectorText. A style rule holding rules is written as CSSOM writes
// it, its declarations and each rule in it on a line of their own, the
// nested rules' selectors relative to it with their &; an at-rule is
// written as it was. A rule written in Go is written as SheetText does.
func RuleWritten(s *Sheet) string {
	if s.Source == nil {
		return strings.TrimSpace(SheetText(s))
	}

	kept := sourceText(s)
	if kept.written != "" {
		return kept.written
	}
	atRule := strings.HasPrefix(kept.rule, "@")

	holdsRules := len(kept.nests) == 1 && len(s.Rules) > 0 && s.Rules[0].Nest == 1
	if holdsRules && !atRule {
		return kept.nests[0].cssom
	}

	plain := len(s.Rules) == 1 && kept.block > 0 && !atRule
	if !plain {
		return kept.rule
	}
	written := make([]string, len(s.Rules[0].Selectors()))
	for i, sel := range s.Rules[0].Selectors() {
		written[i] = selectorWritten(sel)
	}

	return strings.Join(written, ", ") + " " + kept.rule[kept.block:]
}

// SheetText writes the sheet s's rules back as CSS, each in the @media rules
// it stands in, without what was dropped or its @font-face rules. A
// sheet read as a browser's is its own text, as it was written: what ui
// dropped of it is a browser's to read.
func SheetText(s *Sheet) string {
	kept := sourceText(s)
	if s.AsBrowser && kept.base != nil {
		return importedText(s)
	}
	if s.AsBrowser && kept.joined != nil {
		var b strings.Builder
		for _, part := range kept.joined {
			b.WriteString(SheetText(part))
			b.WriteString("\n")
		}
		if kept.within != "" {
			return "@media " + kept.within + " {\n" + b.String() + "}\n"
		}
		return b.String()
	}
	if s.AsBrowser {
		if kept.rule != "" {
			return kept.rule
		}
		return kept.src
	}
	var b strings.Builder
	b.WriteString(namespaceRules(kept.declares))
	b.WriteString(paletteRules(s.Palettes))
	nested := make([]bool, len(kept.nests))
	for _, r := range s.Rules {
		if r.Nest > 0 {
			if nested[r.Nest-1] {
				continue
			}
			nested[r.Nest-1] = true
		}
		writeRule(&b, s, r)
	}
	for _, k := range s.Keyframes {
		for _, m := range k.Media {
			b.WriteString("@media " + mediaWritten(s.Media[m]) + " { ")
		}
		b.WriteString("@keyframes " + keyframesNameWritten(&k) + " {")
		for _, f := range k.Frames() {
			b.WriteString(" " + strconv.FormatFloat(float64(f.At())*100, 'f', -1, 32) + "% {")
			for _, d := range f.Declarations() {
				b.WriteString(" " + declarationText(&d) + ";")
			}
			b.WriteString(" }")
		}
		b.WriteString(" }" + strings.Repeat(" }", len(k.Media)) + "\n")
	}
	for _, pt := range s.PositionTries {
		b.WriteString("@position-try " + pt.Name() + " {")
		for _, d := range pt.Declarations() {
			b.WriteString(" " + declarationText(&d) + ";")
		}
		b.WriteString(" }\n")
	}
	for _, cs := range s.CounterStyles {
		for _, m := range cs.Media {
			b.WriteString("@media " + mediaWritten(s.Media[m]) + " { ")
		}
		b.WriteString(cs.Written + strings.Repeat(" }", len(cs.Media)) + "\n")
	}
	given := definitionsOf(s)
	for _, d := range given.properties {
		b.WriteString(withinMedia(s, d.media, d.rule.written) + "\n")
	}
	for _, d := range given.functions {
		b.WriteString(withinMedia(s, d.media, d.rule.written) + "\n")
	}
	return b.String()
}

// keyframesNameWritten is the name of k as it was written, from what it is for one
// written in Go.
func keyframesNameWritten(k *rules.SheetKeyframes) string {
	if k.Written == "" {
		return keyframesNameDeclared(k.Name())
	}

	return k.Written
}

// withinMedia is rule in the @media rules of s at the places media.
func withinMedia(s *Sheet, media []int, rule string) string {
	open := ""
	for _, at := range media {
		open += "@media " + mediaWritten(s.Media[at]) + " { "
	}

	return open + rule + strings.Repeat(" }", len(media))
}

// writeRule writes r, a rule of s, in the rules it stands in; the first
// rule read from a nest stands for the whole nest, as written.
func writeRule(b *strings.Builder, s *Sheet, r rules.SheetRule) {
	var n nest
	containers, starting, scope := r.Containers(), r.Starting(), r.Scope()
	if r.Nest > 0 {
		n = sourceText(s).nests[r.Nest-1]
		r.Media = r.Media[:len(r.Media)-n.media]
		containers = containers[:len(containers)-n.containers]
		starting = starting && !n.starting
		for range n.scopes {
			scope = scope.Parent()
		}
	}
	for _, m := range r.Media {
		b.WriteString("@media " + mediaWritten(s.Media[m]) + " { ")
	}
	closing := len(r.Media) + len(containers)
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
	if r.Nest > 0 {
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

// importedText is a sheet WithImports made as a browser's sheet written
// out: its named layers in their order, each imported sheet's text in
// its import's layer and media, then its own text.
func importedText(s *Sheet) string {
	kept := sourceText(s)
	var b strings.Builder
	var names []string
	for _, full := range s.Layers {
		if !strings.Contains(full, anonymous) {
			names = append(names, full)
		}
	}
	if len(names) > 0 {
		b.WriteString("@layer " + strings.Join(names, ", ") + ";\n")
	}
	for _, sp := range kept.spliced {
		var open, closing string
		if sp.imp.layer > 0 {
			name := kept.base.Layers[sp.imp.layer-1]
			if strings.Contains(name, anonymous) {
				name = ""
			} else {
				name += " "
			}
			open, closing = "@layer "+name+"{\n", "}\n"
		}
		for _, m := range sp.imp.media {
			open += "@media " + mediaWritten(s.Media[m]) + " {\n"
			closing += "}\n"
		}
		b.WriteString(open + strings.TrimSpace(SheetText(sp.sheet)) + "\n" + closing)
	}
	b.WriteString(SheetText(kept.base))
	return b.String()
}

// splice is a sheet WithImports put where its import stands.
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
	parts []textPart
	// group is set for a group rule, whose empty block CSSOM writes on
	// two lines, where a style rule's is one.
	group bool
}

// textPart is one part of a nestText: a run of declarations, written when
// the text is asked for, since most rules' never is, or a rule's text.
type textPart struct {
	decls []Declaration
	text  string
}

// written is the part as CSSOM writes it.
func (part textPart) written() string {
	if part.decls != nil {
		return declsText(part.decls)
	}

	return part.text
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
		b.WriteString("  " + part.written() + "\n")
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
	written := make([]string, len(n.parts))
	for i, part := range n.parts {
		written[i] = part.written()
	}

	return n.head + " { " + strings.Join(written, " ") + " }"
}

// declsText is decls as CSSOM writes a run of them.
func declsText(decls []Declaration) string {
	written := make([]string, len(decls))
	for i, d := range decls {
		written[i] = declarationText(&d) + ";"
	}
	return strings.Join(written, " ")
}
