package layout

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Translate lays text out as tr says it: each text node's text is one message, and the
// node keeps its own.
func Translate(tr func(message string) string) Option {
	return func(t *tree) { t.translate = tr }
}

// Translated is a text node's text as tr says it (see TranslatedAt), but as it is
// when the node is what an edit field holds; an edit field's placeholder and a
// select's label are translated.
func Translated(text *dom.Node, tr func(message string) string) string {
	owner := dom.DrawnIn(text)
	if owner != nil && dom.Generated(owner) {
		return text.Text()
	}
	if owner != nil && isValue(text, owner) {
		return text.Text()
	}
	return TranslatedAt(owner, text.Text(), tr)
}

// isValue reports whether text is what the edit field owner holds.
func isValue(text, owner *dom.Node) bool {
	data := dom.Data(owner)
	if data.Shadow() != text || data.Placeholder() {
		return false
	}

	return owner.Behaviour() != dom.Choice && owner.Tag() != dom.Optgroup
}

// TranslatedAt is s, a text shown in element e, as tr says it, or as it is when tr is
// nil or when HTML's translate attribute of the nearest element from e up holding one
// is "no". Text only of white space is never a message.
func TranslatedAt(e *dom.Node, s string, tr func(message string) string) string {
	if tr == nil || strings.TrimSpace(s) == "" {
		return s
	}
	for ; e != nil; e = dom.DrawnIn(e) {
		if v, ok := e.Attr("translate"); ok {
			if strings.EqualFold(strings.TrimSpace(v), "no") {
				return s
			}
			break
		}
	}
	return tr(s)
}

// shownText is a run's text as text-transform shows it, which layout
// measures and paint draws; the node keeps its own. inWord carries, from
// one run to the next, whether the text so far ends inside a word, for
// capitalize. An edit field shows what was typed.
func shownText(text string, st *computed.Computed, owner *dom.Node, inWord *bool) string {
	if owner != nil && (owner.Behaviour().EditsText() || owner.Tag() == dom.Input) {
		*inWord = endsInWord(text, *inWord)
		return text
	}
	tt := st.TextTransform
	if tt.FullWidth && st.WhiteSpace.Collapse() == computed.CollapseSpaces {
		// Only the space left after collapsing turns ideographic, so
		// collapse each run of white space first.
		text = collapseRuns(text)
	}
	switch tt.Case {
	case computed.Uppercase:
		text = cases.Upper(language.Und).String(text)
	case computed.Lowercase:
		text = cases.Lower(language.Und).String(text)
	case computed.Capitalize:
		text = capitalize(text, inWord)
		return MapCharacters(text, tt)
	case computed.MathAuto:
		text = mathItalic(text)
	case computed.NoTransform:
	}
	*inWord = endsInWord(text, *inWord)
	return MapCharacters(text, tt)
}

// capitalize titles the first letter of each word, as Chrome does: words
// as Unicode segments them (well-Known, O'neil's, 3rd), a word that a
// run continues from the one before left as it is.
func capitalize(text string, inWord *bool) string {
	var b strings.Builder
	title := cases.Title(language.Und, cases.NoLower)
	rest, state, first := text, -1, true
	var w string
	for len(rest) > 0 {
		w, rest, state = uniseg.FirstWordInString(rest, state)
		r, _ := utf8.DecodeRuneInString(w)
		if unicode.IsLetter(r) && (!first || !*inWord) {
			g, _, _, _ := uniseg.FirstGraphemeClusterInString(w, -1)
			w = title.String(g) + w[len(g):]
		}
		*inWord = endsInWord(w, *inWord)
		first = false
		b.WriteString(w)
	}
	return b.String()
}

// endsInWord is whether text leaves the line inside a word, inWord
// before it.
func endsInWord(text string, inWord bool) bool {
	for _, r := range text {
		switch {
		case unicode.IsSpace(r):
			inWord = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			inWord = true
		}
	}
	return inWord
}

// Shown is a text node's text as layout cuts it into fragments, which
// Fragment.Start counts in: as tr says it and as st cases it, its white
// space not yet collapsed. The first letter of a capitalized run that
// continues a word may differ in case.
func Shown(text *dom.Node, st *computed.Computed, tr func(message string) string) string {
	inWord := false
	return shownText(Translated(text, tr), st, dom.DrawnIn(text), &inWord)
}

// ShownCharacters is how many characters start, the start of a text node's text, is shown
// as in style st: more than it holds where text-transform shows one as several, an "ß" in
// upper case as "SS".
func ShownCharacters(text *dom.Node, start string, st *computed.Computed) int {
	inWord := false
	shown := shownText(start, st, dom.DrawnIn(text), &inWord)

	return utf8.RuneCountInString(shown)
}

// collapseRuns is text with each run of spaces, tabs and newlines one
// space.
func collapseRuns(text string) string {
	var b strings.Builder
	space := false
	for _, r := range text {
		if r == ' ' || r == '\t' || r == '\n' {
			if !space {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}
