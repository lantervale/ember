package counterstyles

import (
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/computed"
)

// Predefined are the counter styles CSS Counter Styles predefines, under every
// author's.
func Predefined() *Set { return predefinedSet() }

// IsPredefined reports whether name, in lower case, is one of theirs.
func IsPredefined(name string) bool {
	_, ok := predefinedSet().rules[name]

	return ok
}

//nolint:gochecknoglobals // made once, for every Document
var predefinedSet = sync.OnceValue(func() *Set {
	var rules []*Rule
	rules = append(rules, digitStyles()...)
	rules = append(rules, letterStyles()...)
	rules = append(rules, additiveStyles()...)
	rules = append(rules, bulletStyles()...)
	rules = append(rules, cjkStyles()...)
	rules = append(rules, longhandStyles()...)

	return NewSet(nil, rules...)
})

const (
	cjkDecimal          = "cjk-decimal"
	tradChineseInformal = "trad-chinese-informal"
	ideographicComma    = "、"
)

// digitStyles count in base ten, each in the digits of a script.
func digitStyles() []*Rule {
	return []*Rule{
		inDigits(decimal, "0123456789"),
		NewRule("decimal-leading-zero", Extends(decimal), Pad(2, "0")),
		inDigits("arabic-indic", "٠١٢٣٤٥٦٧٨٩"),
		inDigits("bengali", "০১২৩৪৫৬৭৮৯"),
		inDigits("cambodian", "០១២៣៤៥៦៧៨៩"),
		NewRule("khmer", Extends("cambodian")),
		inDigits("devanagari", "०१२३४५६७८९"),
		inDigits("gujarati", "૦૧૨૩૪૫૬૭૮૯"),
		inDigits("gurmukhi", "੦੧੨੩੪੫੬੭੮੯"),
		inDigits("kannada", "೦೧೨೩೪೫೬೭೮೯"),
		inDigits("lao", "໐໑໒໓໔໕໖໗໘໙"),
		inDigits("malayalam", "൦൧൨൩൪൫൬൭൮൯"),
		inDigits("mongolian", "᠐᠑᠒᠓᠔᠕᠖᠗᠘᠙"),
		inDigits("myanmar", "၀၁၂၃၄၅၆၇၈၉"),
		inDigits("oriya", "୦୧୨୩୪୫୬୭୮୯"),
		inDigits("persian", "۰۱۲۳۴۵۶۷۸۹"),
		inDigits("tamil", "௦௧௨௩௪௫௬௭௮௯"),
		inDigits("telugu", "౦౧౨౩౪౫౬౭౮౯"),
		inDigits("thai", "๐๑๒๓๔๕๖๗๘๙"),
		inDigits("tibetan", "༠༡༢༣༤༥༦༧༨༩"),
	}
}

func inDigits(name, digits string) *Rule {
	return NewRule(
		name,
		System(computed.CounterNumeric, 0),
		Symbols(characters(digits)...),
	)
}

// letterStyles count as a spreadsheet's columns, in the letters of an alphabet.
func letterStyles() []*Rule {
	return []*Rule{
		inLetters("lower-alpha", "abcdefghijklmnopqrstuvwxyz"),
		NewRule("lower-latin", Extends("lower-alpha")),
		inLetters("upper-alpha", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		NewRule("upper-latin", Extends("upper-alpha")),
		inLetters("lower-greek", "αβγδεζηθικλμνξοπρστυφχψω"),
		inKana("hiragana", "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほまみむめもやゆよらりるれろわゐゑをん"),
		inKana("hiragana-iroha", "いろはにほへとちりぬるをわかよたれそつねならむうゐのおくやまけふこえてあさきゆめみしゑひもせす"),
		inKana("katakana", "アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヰヱヲン"),
		inKana("katakana-iroha", "イロハニホヘトチリヌルヲワカヨタレソツネナラムウヰノオクヤマケフコエテアサキユメミシヱヒモセス"),
	}
}

func inLetters(name, letters string) *Rule {
	return NewRule(
		name,
		System(computed.CounterAlphabetic, 0),
		Symbols(characters(letters)...),
	)
}

func inKana(name, kana string) *Rule {
	return NewRule(
		name,
		System(computed.CounterAlphabetic, 0),
		Symbols(characters(kana)...),
		Suffix(ideographicComma),
	)
}

// additiveStyles add up letters that each stand for a value.
func additiveStyles() []*Rule {
	return []*Rule{
		NewRule(
			"armenian",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 9999}),
			Additive(byPlace("ԱԲԳԴԵԶԷԸԹԺԻԼԽԾԿՀՁՂՃՄՅՆՇՈՉՊՋՌՍՎՏՐՑՒՓՔ")...),
		),
		NewRule("upper-armenian", Extends("armenian")),
		NewRule(
			"lower-armenian",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 9999}),
			Additive(byPlace("աբգդեզէըթժիլխծկհձղճմյնշոչպջռսվտրցւփք")...),
		),
		NewRule(
			"georgian",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 19999}),
			Additive(byPlace("აბგდევზჱთიკლმნჲოპჟრსტჳფქღყშჩცძწჭხჴჯჰჵ")...),
		),
		NewRule(
			"hebrew",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 10999}),
			Additive(hebrewNumerals()...),
		),
		NewRule(
			"lower-roman",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 3999}),
			Additive(romanNumerals("m", "cm", "d", "cd", "c", "xc", "l", "xl", "x", "ix", "v", "iv", "i")...),
		),
		NewRule(
			"upper-roman",
			System(computed.CounterAdditive, 0),
			Ranges([2]int{1, 3999}),
			Additive(romanNumerals("M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I")...),
		),
	}
}

// byPlace gives letters their values in turn, 1 to 9, then 10 to 90 and on, the
// heaviest first.
func byPlace(letters string) []computed.AdditiveSymbol {
	symbols := characters(letters)
	weighted := make([]computed.AdditiveSymbol, len(symbols))
	digit, place := 1, 1
	for i, symbol := range symbols {
		weighted[len(symbols)-1-i] = computed.AdditiveSymbol{Weight: digit * place, Symbol: symbol}
		digit++
		if digit > 9 {
			digit = 1
			place *= 10
		}
	}

	return weighted
}

// hebrewNumerals write 15 and 16 as 9 and 6 or 7, as the letters of 10 and 5 or
// 6 spell a name of God.
func hebrewNumerals() []computed.AdditiveSymbol {
	return []computed.AdditiveSymbol{
		{Weight: 10000, Symbol: "י׳"},
		{Weight: 9000, Symbol: "ט׳"},
		{Weight: 8000, Symbol: "ח׳"},
		{Weight: 7000, Symbol: "ז׳"},
		{Weight: 6000, Symbol: "ו׳"},
		{Weight: 5000, Symbol: "ה׳"},
		{Weight: 4000, Symbol: "ד׳"},
		{Weight: 3000, Symbol: "ג׳"},
		{Weight: 2000, Symbol: "ב׳"},
		{Weight: 1000, Symbol: "א׳"},
		{Weight: 400, Symbol: "ת"},
		{Weight: 300, Symbol: "ש"},
		{Weight: 200, Symbol: "ר"},
		{Weight: 100, Symbol: "ק"},
		{Weight: 90, Symbol: "צ"},
		{Weight: 80, Symbol: "פ"},
		{Weight: 70, Symbol: "ע"},
		{Weight: 60, Symbol: "ס"},
		{Weight: 50, Symbol: "נ"},
		{Weight: 40, Symbol: "מ"},
		{Weight: 30, Symbol: "ל"},
		{Weight: 20, Symbol: "כ"},
		{Weight: 19, Symbol: "יט"},
		{Weight: 18, Symbol: "יח"},
		{Weight: 17, Symbol: "יז"},
		{Weight: 16, Symbol: "טז"},
		{Weight: 15, Symbol: "טו"},
		{Weight: 10, Symbol: "י"},
		{Weight: 9, Symbol: "ט"},
		{Weight: 8, Symbol: "ח"},
		{Weight: 7, Symbol: "ז"},
		{Weight: 6, Symbol: "ו"},
		{Weight: 5, Symbol: "ה"},
		{Weight: 4, Symbol: "ד"},
		{Weight: 3, Symbol: "ג"},
		{Weight: 2, Symbol: "ב"},
		{Weight: 1, Symbol: "א"},
	}
}

func romanNumerals(symbols ...string) []computed.AdditiveSymbol {
	weights := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	weighted := make([]computed.AdditiveSymbol, len(weights))
	for i, weight := range weights {
		weighted[i] = computed.AdditiveSymbol{Weight: weight, Symbol: symbols[i]}
	}

	return weighted
}

// bulletStyles write one mark whatever the value.
func bulletStyles() []*Rule {
	return []*Rule{
		bullet("disc", "•"),
		bullet("circle", "◦"),
		bullet("square", "▪"),
		bullet("disclosure-open", "▾"),
		bullet("disclosure-closed", "▸"),
	}
}

func bullet(name, mark string) *Rule {
	return NewRule(
		name,
		System(computed.CounterCyclic, 0),
		Symbols(mark),
		Suffix(" "),
	)
}

// cjkStyles are the Chinese ones written a symbol at a time.
func cjkStyles() []*Rule {
	return []*Rule{
		NewRule(
			cjkDecimal,
			System(computed.CounterNumeric, 0),
			Ranges([2]int{0, computed.Infinite}),
			Symbols(characters("〇一二三四五六七八九")...),
			Suffix(ideographicComma),
		),
		inCycle("cjk-earthly-branch", "子丑寅卯辰巳午未申酉戌亥"),
		inCycle("cjk-heavenly-stem", "甲乙丙丁戊己庚辛壬癸"),
	}
}

// inCycle numbers the first values by the names of a calendar's cycle.
func inCycle(name, symbols string) *Rule {
	return NewRule(
		name,
		System(computed.CounterFixed, 1),
		Symbols(characters(symbols)...),
		Suffix(ideographicComma),
	)
}

func characters(s string) []string { return strings.Split(s, "") }
