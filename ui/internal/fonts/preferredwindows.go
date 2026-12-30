package fonts

import (
	"slices"
	"unicode"
)

// Fonts of Windows that several scripts take.
const (
	arial         = "Arial"
	timesNewRoman = "Times New Roman"
	segoe         = "Segoe UI"
	segoeEmoji    = "Segoe UI Emoji"
	segoeHistoric = "Segoe UI Historic"
	segoeSymbol   = "Segoe UI Symbol"
	nirmala       = "Nirmala UI"
	ebrima        = "Ebrima"
	gadugi        = "Gadugi"
	leelawadee    = "Leelawadee UI"
	tahoma        = "Tahoma"
	yaHei         = "Microsoft YaHei"
	jhengHei      = "Microsoft JhengHei"
	malgun        = "Malgun Gothic"
	yuGothic      = "Yu Gothic"
	msPGothic     = "MS PGothic"
)

// windowsGenerics are the families Chrome on Windows has for the generic ones in a language, and the one
// it puts behind every font there, its standard one.
type windowsGenerics struct {
	sans, serif, mono, standard string
}

//nolint:gochecknoglobals // a table, never written
var windowsByLocale = map[locale]windowsGenerics{
	localeNone:   {sans: arial, serif: timesNewRoman, mono: "Consolas", standard: timesNewRoman},
	localeJa:     {sans: yuGothic, serif: yuGothic, mono: "MS Gothic", standard: yuGothic},
	localeKo:     {sans: malgun, serif: malgun, mono: "GulimChe", standard: malgun},
	localeZhHans: {sans: yaHei, serif: "SimSun", mono: "NSimSun", standard: yaHei},
	localeZhHant: {sans: jhengHei, serif: "PMingLiU", mono: "MingLiU", standard: jhengHei},
}

// windowsScripts are the families Chrome on Windows takes for scripts, in order.
type windowsScripts struct {
	families []string
	scripts  []*unicode.RangeTable
}

// windowsByScript are Chrome 158's on Windows Server 2025, asked letter by letter, and before them those it
// takes where they are installed, as an older Windows or one with more languages has them.
//
//nolint:gochecknoglobals // a table, never written
var windowsByScript = []windowsScripts{
	{[]string{timesNewRoman}, []*unicode.RangeTable{unicode.Latin, unicode.Greek, unicode.Cyrillic}},
	{[]string{tahoma, segoe}, []*unicode.RangeTable{unicode.Arabic}},
	{[]string{"David", segoe}, []*unicode.RangeTable{unicode.Hebrew}},
	{[]string{segoe, "Sylfaen"}, []*unicode.RangeTable{unicode.Armenian}},
	{[]string{"Sylfaen", segoe}, []*unicode.RangeTable{unicode.Georgian}},
	{[]string{tahoma, leelawadee}, []*unicode.RangeTable{unicode.Thai}},
	{[]string{leelawadee}, []*unicode.RangeTable{unicode.Khmer, unicode.Lao, unicode.Buginese}},
	{[]string{"Tunga", nirmala}, []*unicode.RangeTable{unicode.Kannada}},
	{[]string{"Kalinga", nirmala}, []*unicode.RangeTable{unicode.Oriya}},
	{[]string{"Iskoola Pota", nirmala}, []*unicode.RangeTable{unicode.Sinhala}},
	{[]string{nirmala}, []*unicode.RangeTable{
		unicode.Bengali, unicode.Chakma, unicode.Devanagari, unicode.Gujarati, unicode.Gurmukhi, unicode.Malayalam,
		unicode.Meetei_Mayek, unicode.Ol_Chiki, unicode.Sora_Sompeng, unicode.Tamil, unicode.Telugu,
	}},
	{[]string{"Nyala", ebrima}, []*unicode.RangeTable{unicode.Ethiopic}},
	{[]string{ebrima}, []*unicode.RangeTable{
		unicode.Adlam, unicode.Bamum, unicode.Nko, unicode.Osmanya, unicode.Tifinagh, unicode.Vai,
	}},
	{[]string{gadugi}, []*unicode.RangeTable{unicode.Canadian_Aboriginal, unicode.Cherokee, unicode.Osage}},
	{[]string{segoe}, []*unicode.RangeTable{unicode.Lisu}},
	{[]string{segoeSymbol}, []*unicode.RangeTable{unicode.Braille, unicode.Coptic, unicode.Deseret}},
	{[]string{"Estrangelo Edessa", segoeHistoric}, []*unicode.RangeTable{unicode.Syriac}},
	{[]string{segoeHistoric}, []*unicode.RangeTable{
		unicode.Brahmi, unicode.Carian, unicode.Cuneiform, unicode.Cypriot, unicode.Egyptian_Hieroglyphs,
		unicode.Glagolitic, unicode.Gothic, unicode.Imperial_Aramaic, unicode.Inscriptional_Pahlavi,
		unicode.Inscriptional_Parthian, unicode.Kharoshthi, unicode.Lycian, unicode.Lydian,
		unicode.Meroitic_Cursive, unicode.Ogham, unicode.Old_Italic, unicode.Old_Persian,
		unicode.Old_South_Arabian, unicode.Old_Turkic, unicode.Phoenician, unicode.Runic, unicode.Shavian,
		unicode.Ugaritic,
	}},
	{[]string{"Javanese Text"}, []*unicode.RangeTable{unicode.Javanese}},
	{[]string{"Mongolian Baiti"}, []*unicode.RangeTable{unicode.Mongolian}},
	{[]string{"Myanmar Text"}, []*unicode.RangeTable{unicode.Myanmar}},
	{[]string{"Microsoft New Tai Lue"}, []*unicode.RangeTable{unicode.New_Tai_Lue}},
	{[]string{"Microsoft Tai Le"}, []*unicode.RangeTable{unicode.Tai_Le}},
	{[]string{"Microsoft PhagsPa"}, []*unicode.RangeTable{unicode.Phags_Pa}},
	{[]string{"Microsoft Himalaya"}, []*unicode.RangeTable{unicode.Tibetan}},
	{[]string{"Microsoft Yi Baiti"}, []*unicode.RangeTable{unicode.Yi}},
	{[]string{"MV Boli"}, []*unicode.RangeTable{unicode.Thaana}},
	{[]string{"Noto Sans KR", "Noto Sans CJK KR", malgun}, []*unicode.RangeTable{unicode.Hangul}},
	{[]string{"Noto Sans TC", "Noto Sans CJK TC", jhengHei}, []*unicode.RangeTable{unicode.Bopomofo}},
	{windowsJapanese, []*unicode.RangeTable{unicode.Hiragana, unicode.Katakana, kanaMarks}},
}

//nolint:gochecknoglobals // tables, never written
var (
	windowsJapanese = []string{"Noto Sans JP", "Noto Sans CJK JP", "Meiryo", yuGothic}

	// windowsHan are the families for Han and the punctuation shared with it.
	windowsHan = map[locale][]string{
		localeNone:   {"Noto Sans SC", "Noto Sans CJK SC", yaHei},
		localeZhHans: {"Noto Sans SC", "Noto Sans CJK SC", yaHei},
		localeZhHant: {"Noto Sans TC", "Noto Sans CJK TC", jhengHei},
		localeJa:     windowsJapanese,
		localeKo:     {"Noto Sans KR", "Noto Sans CJK KR", malgun},
	}

	// windowsLast are those that draw what no other table has: Chrome's own last one, and then what
	// Windows is seen to choose.
	windowsLast = []string{
		"Lucida Sans Unicode", msPGothic, "SimSun", tahoma, "Microsoft Sans Serif", segoe, segoeHistoric,
		"Sans Serif Collection",
	}

	// kanaMarks are the marks of no script that go with the kana.
	kanaMarks = ranges(0x30FB, 0x30FC)

	// drawnAsEmoji are the characters that are emoji where nothing asks for the text form.
	drawnAsEmoji = ranges(
		0x231A, 0x231B, 0x23E9, 0x23EC, 0x23F0, 0x23F0, 0x23F3, 0x23F3, 0x25FD, 0x25FE, 0x2614, 0x2615,
		0x2648, 0x2653, 0x267F, 0x267F, 0x2693, 0x2693, 0x26A1, 0x26A1, 0x26AA, 0x26AB, 0x26BD, 0x26BE,
		0x26C4, 0x26C5, 0x26CE, 0x26CE, 0x26D4, 0x26D4, 0x26EA, 0x26EA, 0x26F2, 0x26F3, 0x26F5, 0x26F5,
		0x26FA, 0x26FA, 0x26FD, 0x26FD, 0x2705, 0x2705, 0x270A, 0x270B, 0x2728, 0x2728, 0x274C, 0x274C,
		0x274E, 0x274E, 0x2753, 0x2755, 0x2757, 0x2757, 0x2795, 0x2797, 0x27B0, 0x27B0, 0x27BF, 0x27BF,
		0x2B1B, 0x2B1C, 0x2B50, 0x2B50, 0x2B55, 0x2B55,
		0x1F004, 0x1F004, 0x1F0CF, 0x1F0CF, 0x1F18E, 0x1F18E, 0x1F191, 0x1F19A, 0x1F201, 0x1F201,
		0x1F21A, 0x1F21A, 0x1F22F, 0x1F22F, 0x1F232, 0x1F236, 0x1F238, 0x1F23A, 0x1F250, 0x1F251,
		0x1F300, 0x1F64F, 0x1F680, 0x1F6FF, 0x1F7E0, 0x1F7EB, 0x1F900, 0x1FAFF,
	)

	// signs are the symbols, and the emoji that are text where nothing asks for more.
	signs = ranges(
		0x203C, 0x203C, 0x2049, 0x2049, 0x2122, 0x2122, 0x2139, 0x2139, 0x2194, 0x2199, 0x21A9, 0x21AA,
		0x25AA, 0x25AB, 0x25B6, 0x25B6, 0x25C0, 0x25C0, 0x25FB, 0x25FE, 0x2600, 0x27BF, 0x2934, 0x2935, 0x2B00, 0x2BFF, 0x3297, 0x3297, 0x3299, 0x3299,
		0x1F0A0, 0x1F0FF, 0x1F100, 0x1F1FF, 0x1F300, 0x1F5FF, 0x1F600, 0x1F64F, 0x1F680, 0x1F77F,
	)

	// mathSigns are the blocks of arrows, operators, technical signs and shapes.
	mathSigns = ranges(
		0x2190, 0x23FF, 0x25A0, 0x25FF, 0x27C0, 0x27FF, 0x2900, 0x2AFF,
		0x1D400, 0x1D7FF, 0x1EE00, 0x1EEFF, 0x1F780, 0x1F7FF,
	)
)

// ranges is the table of the characters between each pair of bounds, in order.
func ranges(bounds ...rune) *unicode.RangeTable {
	table := &unicode.RangeTable{}
	for pair := range slices.Chunk(bounds, 2) {
		lo, hi := uint32(pair[0]), uint32(pair[1]) //nolint:gosec // characters are never negative
		if hi > 0xFFFF {
			table.R32 = append(table.R32, unicode.Range32{Lo: lo, Hi: hi, Stride: 1})
			continue
		}
		table.R16 = append(table.R16, unicode.Range16{Lo: uint16(lo), Hi: uint16(hi), Stride: 1})
	}

	return table
}

// preferredWindows is what Chrome on Windows draws r with where no font of the text has it: the families it
// has for the generic one of the text and for its language, then those for the kind of sign or the script
// that r is, then what Windows falls back to.
func preferredWindows(r rune, loc locale, class fallbackClass) []preferredFamily {
	names := []string{}
	if unicode.Is(drawnAsEmoji, r) {
		names = append(names, segoeEmoji)
	}

	names = append(names, windowsByLocale[loc].of(class)...)
	names = append(names, windowsSign(r)...)
	names = append(names, windowsScript(r, loc, class)...)
	names = append(names, windowsLast...)

	return families(w400700, names...)
}

// of are the family for class, and the standard one.
func (g windowsGenerics) of(class fallbackClass) []string {
	switch class {
	case classSans:
		return []string{g.sans, g.standard}
	case classSerif, classNamedSerifBeforeSerif, classSansBeforeSerif:
		return []string{g.serif, g.standard}
	case classMono:
		return []string{g.mono, g.standard}
	case classNamedSerif, classNamedAlone:
	}

	return []string{g.standard}
}

// windowsSign are the families for r where it is a symbol.
func windowsSign(r rune) []string {
	switch {
	case unicode.Is(signs, r):
		return []string{segoeSymbol, segoeEmoji}
	case unicode.Is(mathSigns, r):
		return []string{"Cambria Math", segoeSymbol}
	}

	return nil
}

// windowsScript are the families for the script of r.
func windowsScript(r rune, loc locale, class fallbackClass) []string {
	const (
		beyondFirstPlane = 0x10000
		secondPlane      = 0x20000
		extensionI       = 0x2EBF0
	)
	switch {
	case class == classMono && unicode.In(r, unicode.Arabic, unicode.Hebrew):
		return []string{"Courier New"}
	case r >= extensionI:
		return []string{"SimSun-ExtG", "SimSun-ExtB"}
	case r >= secondPlane:
		return []string{"SimSun-ExtB", "SimSun-ExtG"}
	}
	for _, known := range windowsByScript {
		if unicode.In(r, known.scripts...) {
			return known.families
		}
	}
	if r < beyondFirstPlane && (unicode.Is(unicode.Han, r) || cjkCommon(r) && !namedByNoTable(r)) {
		return windowsHan[loc]
	}

	return nil
}

// namedByNoTable reports whether r, which Chinese, Japanese and Korean share, is in no table of Chrome's: the
// enclosed letters and squared words, and the narrow marks beside the narrow kana.
func namedByNoTable(r rune) bool { return r >= 0x3200 && r <= 0x33FF || r >= 0xFF5F && r <= 0xFFEF }
