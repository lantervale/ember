package layout

import (
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

// Uppercase returns what puts text in upper case in the language lang, as ICU does for
// Chrome. A text may be given in parts, cut between clusters, each with the text after
// it: Greek takes its accents off by what stands around a letter.
func Uppercase(lang string) func(part, after string) string {
	switch casingLanguage(lang) {
	case "el":
		return new(greekCapitals).write
	case "lt":
		return func(part, _ string) string { return lithuanianCapitals(part) }
	}

	upper := cases.Upper(casedAs(lang))

	return func(part, _ string) string { return upper.String(part) }
}

// Lowercase returns what puts text in lower case in the language lang, as ICU does for
// Chrome.
func Lowercase(lang string) func(text string) string {
	return cases.Lower(casedAs(lang)).String
}

// lithuanianCapitals is text in capitals without the dots written above its i and j, which
// only their small letters have under an accent. x/text drops them too, but joins the
// accent to the letter, which ICU leaves as typed.
func lithuanianCapitals(text string) string {
	var b strings.Builder
	dotted := false
	for _, r := range text {
		if r == '\u0307' && dotted {
			continue
		}

		b.WriteRune(r)
		class := norm.NFD.PropertiesString(string(r)).CCC()
		if class == 0 || class == aboveClass {
			dotted = unicode.Is(unicode.Soft_Dotted, r)
		}
	}

	return cases.Upper(language.Und).String(b.String())
}

// aboveClass is the combining class of the marks that stand above a letter.
const aboveClass = 230

// casedAs is the language whose own rules case a text in lang: those Chrome passes on to
// ICU, and none for the others.
func casedAs(lang string) language.Tag {
	switch casingLanguage(lang) {
	case "tr":
		return language.Turkish
	case "az":
		return language.Azerbaijani
	case "lt":
		return language.Lithuanian
	}

	return language.Und
}

// casingLanguage is the primary subtag of the lang attribute's value lang, in lower case;
// "" where its script subtag says a script other than Latin, whose letters have none of
// these rules. Chrome passes over the script.
func casingLanguage(lang string) string {
	const scriptLength = 4
	subtags := strings.FieldsFunc(strings.ToLower(lang), func(r rune) bool { return r == '-' || r == '_' })
	if len(subtags) == 0 {
		return ""
	}

	primary := subtags[0]
	scripted := len(subtags) > 1 && len(subtags[1]) == scriptLength
	if scripted && primary != "el" && subtags[1] != "latn" {
		return ""
	}

	return primary
}

// TakesTitle reports whether r, at the start of a word, takes a capital: a letter or a
// Roman numeral. A letter in a circle is a symbol and takes none, though Chrome gives it one.
func TakesTitle(r rune) bool {
	return unicode.In(r, unicode.Letter, unicode.Nl)
}

// The marks Greek capitals drop or change.
const (
	greekTonos         = '\u0301'
	greekDialytika     = '\u0308'
	greekYpogegrammeni = '\u0345'
)

// greekCapitals puts Greek in upper case by ICU's rules: a letter loses its accents and
// breathings but keeps its dialytika, an iota or an upsilon after an accented vowel takes
// one, so the two are still read apart, and a lone ή, "or", keeps its tonos.
type greekCapitals struct {
	// inWord is set after a cased letter, and accentLost after a vowel that lost its
	// accent and had no dialytika.
	inWord, accentLost bool
}

// write is part in capitals, after the text that follows it.
func (g *greekCapitals) write(part, after string) string {
	var b strings.Builder
	rest, state := part, -1
	for rest != "" {
		var cluster string
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		b.WriteString(g.cluster(cluster, rest+after))
	}

	return b.String()
}

func (g *greekCapitals) cluster(cluster, after string) string {
	runes := []rune(norm.NFD.String(cluster))
	letter := unicode.ToUpper(runes[0])
	if !unicode.Is(unicode.Greek, letter) || !unicode.IsLetter(letter) {
		g.pass(runes)

		return cases.Upper(language.Und).String(cluster)
	}

	marks := greekMarksOf(runes[1:])
	vowel := strings.ContainsRune("ΑΕΗΙΟΥΩ", letter)
	parted := letter == 'Ι' || letter == 'Υ'
	if g.accentLost && parted {
		marks.dialytika = true
	}
	alone := !g.inWord && !startsCased(after)
	g.inWord = true
	g.accentLost = vowel && marks.accent && !marks.dialytika

	shown := string(letter) + marks.kept
	switch {
	case letter == 'Η' && marks.accent && marks.iotas == 0 && alone:
		shown += string(greekTonos)
	case marks.dialytika:
		shown += string(greekDialytika)
	}

	return norm.NFC.String(shown) + strings.Repeat("Ι", marks.iotas)
}

// pass goes over a cluster that is not Greek: a cased letter is one of the word, and what
// case ignores leaves the word as it is.
func (g *greekCapitals) pass(cluster []rune) {
	g.accentLost = false
	if !ignoredByCase(cluster[0]) {
		g.inWord = isCased(cluster[0])
	}
}

// greekMarks are the marks on a Greek letter: kept holds those Greek capitals keep, and
// iotas counts the iotas under it, which stand after a capital.
type greekMarks struct {
	accent, dialytika bool
	iotas             int
	kept              string
}

func greekMarksOf(marks []rune) greekMarks {
	var m greekMarks
	for _, r := range marks {
		switch r {
		case '\u0300', greekTonos, '\u0302', '\u0303', '\u0311', '\u0342':
			m.accent = true
		case greekDialytika:
			m.dialytika = true
		case greekYpogegrammeni:
			m.iotas++
		case '\u0304', '\u0306', '\u0313', '\u0314':
		default:
			m.kept += string(r)
		}
	}

	return m
}

// startsCased reports whether the first character of text that case does not ignore is a
// cased letter.
func startsCased(text string) bool {
	for _, r := range text {
		if !ignoredByCase(r) {
			return isCased(r)
		}
	}

	return false
}

func isCased(r rune) bool {
	return unicode.In(r, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Other_Lowercase, unicode.Other_Uppercase)
}

// ignoredByCase is Unicode's Case_Ignorable: a mark, a format character, or what stands
// inside a word, as an apostrophe does.
func ignoredByCase(r rune) bool {
	return strings.ContainsRune("'.:·‘’․", r) || unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}
