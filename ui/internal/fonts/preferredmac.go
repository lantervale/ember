package fonts

import "github.com/lantervale/ember/internal/shape"

// The Mac's own sans-serif font and serif one.
const (
	helvetica = "Helvetica"
	times     = "Times"
)

// macFamilies are the families macOS falls back to for a script, in order: beside a sans-serif font,
// a serif one and a monospaced one. One left out is the sans-serif's.
type macFamilies struct {
	sans, serif, mono []string
}

// macByScript are Chrome 159's on macOS 26.6, for the scripts whose family does not bear their name
// (familiesNamedAfter). Beside system-ui Chrome has faces that macOS names for no one else, as .SF
// Tamil: the sans-serif ones stand for them. Where a Mac lacks the first of a list, the next is another
// of its own for the script, then one that bears its name, then the first installed that has the letter.
//
//nolint:gochecknoglobals,goconst // a table, never written
var macByScript = map[shape.Tag]macFamilies{
	shape.MakeTag("latn"): {
		sans:  []string{helvetica, "Lucida Grande"},
		serif: []string{times, "Times New Roman"},
		mono:  []string{"Menlo", "Courier New"},
	},
	shape.MakeTag("grek"): {
		sans:  []string{helvetica, "Lucida Grande"},
		serif: []string{times, "Times New Roman"},
		mono:  []string{"Menlo", "Monaco"},
	},
	shape.MakeTag("cyrl"): {
		sans:  []string{helvetica, "Lucida Grande"},
		serif: []string{times, "Times New Roman"},
		mono:  []string{"Menlo", "Courier New"},
	},
	shape.MakeTag("copt"): {
		sans:  []string{"Arial"},
		serif: []string{"Times New Roman"},
		mono:  []string{"Courier New"},
	},
	tagHebr: {
		sans:  []string{"Lucida Grande", "Arial Hebrew"},
		serif: []string{"Times New Roman"},
		mono:  []string{"Courier New"},
	},
	tagThai: {
		sans: []string{"Thonburi"},
		mono: []string{"Ayuthaya", "Thonburi"},
	},
	shape.MakeTag("lao"): {
		sans:  []string{"Lao Sangam MN", "Lao MN"},
		serif: []string{"Lao MN", "Lao Sangam MN"},
	},
	shape.MakeTag("khmr"): {
		sans:  []string{"Khmer Sangam MN", "Khmer MN"},
		serif: []string{"Khmer MN", "Khmer Sangam MN"},
	},
	shape.MakeTag("mymr"): {
		sans:  []string{"Noto Sans Myanmar", "Myanmar Sangam MN"},
		serif: []string{"Noto Serif Myanmar", "Myanmar MN"},
	},
	tagDeva: {
		sans:  []string{"Kohinoor Devanagari", "Devanagari Sangam MN"},
		serif: []string{"ITF Devanagari", "Kohinoor Devanagari"},
	},
	shape.MakeTag("beng"): {
		sans: []string{"Kohinoor Bangla", "Bangla Sangam MN"},
	},
	shape.MakeTag("taml"): {
		sans: []string{"Tamil Sangam MN", "Tamil MN"},
	},
	shape.MakeTag("telu"): {
		sans: []string{"Kohinoor Telugu", "Telugu Sangam MN"},
	},
	shape.MakeTag("gujr"): {
		sans: []string{"Kohinoor Gujarati", "Gujarati Sangam MN"},
	},
	shape.MakeTag("guru"): {
		sans: []string{"Mukta Mahee", "Gurmukhi Sangam MN"},
	},
	shape.MakeTag("knda"): {
		sans:  []string{"Noto Sans Kannada", "Kannada Sangam MN"},
		serif: []string{"Kannada MN", "Noto Sans Kannada"},
	},
	shape.MakeTag("mlym"): {
		sans:  []string{"Malayalam Sangam MN", "Malayalam MN"},
		serif: []string{"Malayalam MN", "Malayalam Sangam MN"},
	},
	shape.MakeTag("orya"): {
		sans:  []string{"Noto Sans Oriya", "Oriya Sangam MN"},
		serif: []string{"Oriya MN", "Noto Sans Oriya"},
	},
	// Chrome has Sinhala MN beside a serif font. Its letters fall over each other without the kind of morx
	// that is not read (ember#1876); those of the other do not.
	shape.MakeTag("sinh"): {
		sans: []string{"Sinhala Sangam MN", "Sinhala MN"},
	},
	shape.MakeTag("tibt"): {
		sans:  []string{"Kailasa", "Kokonor"},
		serif: []string{"Kokonor", "Kailasa"},
	},
	shape.MakeTag("mong"): {
		sans:  []string{"Noto Sans Mongolian"},
		serif: []string{"Songti SC", "Noto Sans Mongolian"},
	},
	shape.MakeTag("gran"): {
		sans: []string{"Tamil Sangam MN", "Grantha Sangam MN"},
	},
	shape.MakeTag("brah"): {
		sans: []string{"Tamil Sangam MN", "Noto Sans Brahmi"},
	},
	shape.MakeTag("yi"): {
		sans:  []string{"Noto Sans Yi"},
		serif: []string{"Songti SC", "Noto Sans Yi"},
	},
	shape.MakeTag("geor"): {
		sans: []string{helvetica, "Arial Unicode MS"},
		mono: []string{"Menlo", "Arial Unicode MS"},
	},
	shape.MakeTag("ethi"): {
		sans: []string{"Kefa III"},
	},
	shape.MakeTag("cher"): {
		sans: []string{"Galvji"},
	},
	shape.MakeTag("cans"): {
		sans: []string{"Euphemia UCAS"},
	},
	shape.MakeTag("dsrt"): {
		sans: []string{"Apple Symbols"},
	},
	shape.MakeTag("ogam"): {
		sans: []string{"Apple Symbols"},
	},
	shape.MakeTag("runr"): {
		sans: []string{"Apple Symbols"},
	},
	shape.MakeTag("shaw"): {
		sans: []string{"Apple Symbols"},
	},
}

// macFamiliesOf are those of script beside a font of class, a serif one where serif is set.
func macFamiliesOf(script shape.Tag, class fallbackClass, serif bool) []preferredFamily {
	of := macByScript[script]
	names := of.sans
	switch {
	case serif && of.serif != nil:
		names = of.serif
	case class == classMono && of.mono != nil:
		names = of.mono
	}

	return families(w400700, names...)
}
