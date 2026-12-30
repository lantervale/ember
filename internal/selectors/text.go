package selectors

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// String is s in the text of CSS, built from its parts in one order: the type,
// the ids, the classes, the attributes, then the pseudo-classes.
func (s Selector) String() string {
	return s.textFrom(0) + Ending(s)
}

// textFrom is the text of the compounds of s from the one at first on.
func (s Selector) textFrom(first int) string {
	var b strings.Builder
	for i := first; i < len(s.compounds); i++ {
		if i > first {
			b.WriteString(s.combinators[i-1].String())
		}
		b.WriteString(s.compounds[i].String())
	}

	text := b.String()
	if s.pseudoElement != "" && SubjectCompound(s).String() == "*" {
		text = strings.TrimSuffix(text, "*")
	}

	return text
}

// Ending is what s ends with after its compounds: its pseudo-element, and the
// states and the user agent's pseudo-classes it holds in.
func Ending(s Selector) string {
	var b strings.Builder
	if s.pseudoElement != "" {
		b.WriteString("::" + s.pseudoElement)
		if s.pseudoArgs != "" {
			b.WriteString("(" + s.pseudoArgs + ")")
		}
		b.WriteString(s.tail)
	}
	if s.inactive {
		b.WriteString(":window-inactive")
	}
	b.WriteString(s.part.String())
	if s.native {
		b.WriteString(":" + NativeClass)
	}
	if s.plain {
		b.WriteString(":" + PlainClass)
	}
	if s.baseSelect {
		b.WriteString(":" + BaseSelectClass)
	}

	return b.String()
}

// String is c in the text of CSS, built from its parts.
func (c Compound) String() string {
	var b strings.Builder
	b.WriteString(Identifier(c.Type()))
	if c.nesting {
		b.WriteString("&")
	}
	for _, id := range c.ids {
		b.WriteString("#" + Identifier(id))
	}
	for _, class := range c.classes {
		b.WriteString("." + Identifier(class))
	}
	for _, a := range c.attributes {
		b.WriteString(a.String())
	}
	for i := range c.pseudos {
		b.WriteString(c.pseudos[i].text())
	}

	if b.Len() == 0 {
		return "*"
	}

	return b.String()
}

// String is a in the text of CSS: [name="value" i].
func (a Attribute) String() string {
	text := Identifier(a.name)
	switch {
	case a.space != nil:
		text = Identifier(a.space.Prefix) + "|" + text
	case a.everywhere:
		text = "*|" + text
	}
	if a.comparison != Present {
		text += matcherOf(a.comparison) + Quoted(a.value)
	}
	switch a.letterCase {
	case CaseByName:
	case CaseInsensitive:
		text += " i"
	case CaseSensitive:
		text += " s"
	}

	return "[" + text + "]"
}

func (p *PseudoClass) text() string {
	switch p.kind { //nolint:exhaustive // the others are a name alone
	case KindState:
		return ":" + stateName(p.state)
	case KindNthChild, KindNthLastChild, KindNthOfType, KindNthLastOfType:
		counted := AnPlusB(p.a, p.b)
		if p.counts() {
			counted += " of " + p.selectorsText()
		}

		return ":" + pseudoNames[p.kind] + "(" + counted + ")"
	case KindIs, KindWhere, KindNot, KindHas:
		return ":" + pseudoNames[p.kind] + "(" + p.selectorsText() + ")"
	case KindLang:
		return ":lang(" + Identifier(p.lang) + ")"
	case KindDir:
		return ":dir(" + Identifier(p.dir) + ")"
	case KindHeading:
		return ":heading" + levelsText(p.levels)
	case KindNever:
		return ":" + p.name
	case KindScope:
		if !p.named {
			return ""
		}
	}

	return ":" + pseudoNames[p.kind]
}

func (p *PseudoClass) selectorsText() string {
	texts := make([]string, len(p.sels))
	for i, s := range p.sels {
		texts[i] = s.String()
		if p.kind == KindHas {
			lead := strings.TrimLeft(s.combinators[0].String(), " ")
			texts[i] = lead + s.textFrom(1)
		}
	}

	return strings.Join(texts, ", ")
}

func levelsText(levels []int) string {
	if len(levels) == 0 {
		return ""
	}

	texts := make([]string, len(levels))
	for i, level := range levels {
		texts[i] = strconv.Itoa(level)
	}

	return "(" + strings.Join(texts, ", ") + ")"
}

func stateName(state dom.State) string {
	for name, s := range stateNames {
		if s == state {
			return name
		}
	}

	return ""
}

// pseudoNames are the names of the pseudo-classes that have one alone: a
// KindShadow read under another name is written by the first.
//
//nolint:gochecknoglobals,exhaustive // lookup table; the others are not a name alone
var pseudoNames = map[PseudoKind]string{
	KindFirstChild:    "first-child",
	KindLastChild:     "last-child",
	KindRoot:          "root",
	KindNot:           "not",
	KindNthChild:      "nth-child",
	KindLink:          "link",
	KindVisited:       "visited",
	KindShadow:        "host",
	KindIs:            "is",
	KindWhere:         "where",
	KindEnabled:       "enabled",
	KindOnlyChild:     "only-child",
	KindNthLastChild:  "nth-last-child",
	KindFirstOfType:   "first-of-type",
	KindLastOfType:    "last-of-type",
	KindOnlyOfType:    "only-of-type",
	KindNthOfType:     "nth-of-type",
	KindNthLastOfType: "nth-last-of-type",
	KindHas:           "has",
	KindScope:         "scope",
	KindReadOnly:      "read-only",
	KindReadWrite:     "read-write",
	KindIndeterminate: "indeterminate",
	KindRequired:      "required",
	KindOptional:      "optional",
	KindListBox:       ListBoxClass,
	KindDefined:       "defined",
}

// Identifier writes text as an identifier, escaping what would read as
// something else, as CSSOM serializes one.
func Identifier(text string) string {
	var b strings.Builder
	runes := []rune(text)
	for i, r := range runes {
		digit := r >= '0' && r <= '9'
		switch {
		case r == 0:
			b.WriteRune('\uFFFD')
		case r < 0x20 || r == 0x7f:
			b.WriteString(hexEscape(r))
		case digit && (i == 0 || i == 1 && runes[0] == '-'):
			b.WriteString(hexEscape(r))
		case i == 0 && r == '-' && len(runes) == 1:
			b.WriteString(`\-`)
		case r >= 0x80 || r == '-' || r == '_' || digit || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		default:
			b.WriteByte('\\')
			b.WriteRune(r)
		}
	}
	return b.String()
}

// hexEscape is r escaped as its code point in hex, then a space.
func hexEscape(r rune) string {
	return `\` + strconv.FormatInt(int64(r), 16) + " "
}

// AnPlusB is An+B as CSSOM writes it: B alone when A is 0, n for
// 1n, -n for -1n, and B's sign before it.
func AnPlusB(a, b int) string {
	if a == 0 {
		return strconv.Itoa(b)
	}
	var text string
	switch a {
	case 1:
		text = "n"
	case -1:
		text = "-n"
	default:
		text = strconv.Itoa(a) + "n"
	}
	switch {
	case b > 0:
		text += "+" + strconv.Itoa(b)
	case b < 0:
		text += strconv.Itoa(b)
	}
	return text
}

//nolint:gochecknoglobals // a fixed table
var quotedEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// Quoted is s as a CSS string in double quotes, its quotes and
// backslashes escaped.
func Quoted(s string) string {
	return `"` + quotedEscapes.Replace(s) + `"`
}

// matcherOf is the matcher CSS writes the comparison c with, none for the
// attribute's presence.
func matcherOf(c Comparison) string {
	switch c {
	case Present:
		return ""
	case Equals:
		return "="
	case Word:
		return "~="
	case Dash:
		return "|="
	case Starts:
		return "^="
	case Ends:
		return "$="
	case Contains:
		return "*="
	}

	return ""
}
