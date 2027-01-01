package fonts

import "strings"

// windowsLanguages are the languages that Chrome on Windows has fonts for, beside Chinese, Japanese and Korean,
// by the script it takes each to be written in: asked of Chrome 158 for every code of two letters and some of
// three.
//
//nolint:gochecknoglobals // a table, never written
var windowsLanguages = tagged([]namedTags{
	{localeArabic, "ar fa ku ps sd ug ckb doi sdh lrc luz glk mzn bqi azb aeb arz ary arq prs skr bal brh khw shi"},
	{localeUrdu, "ur ks"},
	{localeCyrillic, "ab av ba be bg ce el kk ky mk mn os ru sr tg tt uk uz sah tyv kbd ady inh krc kum lez"},
	{localeDevanagari, "hi mr ne sa kok mai"},
})

// windowsScriptTags are the scripts a language tag may name, which then says more than its language.
//
//nolint:gochecknoglobals // a table, never written
var windowsScriptTags = tagged([]namedTags{
	{localeNone, "latn"},
	{localeArabic, "arab"},
	{localeUrdu, "aran"},
	{localeCyrillic, "cyrl grek"},
	{localeDevanagari, "deva"},
	{localeJa, "jpan"},
	{localeKo, "hang"},
	{localeZhHans, "hans"},
	{localeZhHant, "hant"},
})

// tag is a part of a language tag of up to four letters, in lower case.
type tag uint32

// tagOf is part as a tag, 0 for one that is longer.
func tagOf(part string) tag {
	const longest, lowerCase = 4, 0x20
	if len(part) > longest {
		return 0
	}

	var out tag
	for i := range len(part) {
		out = out<<8 | tag(part[i]|lowerCase)
	}

	return out
}

// namedTags are tags of a locale, apart by spaces.
type namedTags struct {
	loc  locale
	tags string
}

func tagged(names []namedTags) map[tag]locale {
	table := map[tag]locale{}
	for _, named := range names {
		for name := range strings.FieldsSeq(named.tags) {
			table[tagOf(name)] = named.loc
		}
	}

	return table
}

// windowsLocale is the locale that lang has by its script where it names one, else by its language; false for a
// lang of neither table.
func windowsLocale(lang string) (locale, bool) {
	language, rest := cutTag(lang)
	for rest != "" {
		var part string
		part, rest = cutTag(rest)
		if loc, known := windowsScriptTags[tagOf(part)]; known {
			return loc, true
		}
	}
	loc, known := windowsLanguages[tagOf(language)]

	return loc, known
}
