package fonts

import (
	"runtime"

	"github.com/lantervale/ember/internal/shape"
)

// preferredFamily is a family the platform falls back to, and the weight
// of its face for regular text and for bold, 0 for the asked one.
type preferredFamily struct {
	name          string
	regular, bold int
}

// preferred are the families the platform falls back to for a character
// in a context, in order, as Chrome finds them there.
//
//nolint:gochecknoglobals // the platform's, set apart by tests
var preferred = preferredOn(runtime.GOOS)

func preferredOn(goos string) func(r rune, loc locale, class fallbackClass) []preferredFamily {
	switch goos {
	case goosDarwin, "ios":
		return withMacSigns(byScript(preferredMacOn(kanaInPingFang)))
	case goosWindows:
		return preferredWindows
	case "js", "wasip1":
		return func(rune, locale, fallbackClass) []preferredFamily { return nil }
	}
	return byScript(preferredLinux)
}

// withMacSigns asks macSigns for a sign of no script, and letters for every other character.
func withMacSigns(
	letters func(r rune, loc locale, class fallbackClass) []preferredFamily,
) func(r rune, loc locale, class fallbackClass) []preferredFamily {
	return func(r rune, loc locale, class fallbackClass) []preferredFamily {
		_, ofScript := scriptOf(r)
		if ofScript || !macSign(r) {
			return letters(r, loc, class)
		}

		return macSigns(r, class, macSerif(0, loc, class))
	}
}

// byScript asks families for the script of a character, or, cjk, of the punctuation Chinese,
// Japanese and Korean share, and then for those that bear the script's name.
func byScript(
	families func(script shape.Tag, cjk bool, loc locale, class fallbackClass) []preferredFamily,
) func(r rune, loc locale, class fallbackClass) []preferredFamily {
	return func(r rune, loc locale, class fallbackClass) []preferredFamily {
		script, ok := scriptOf(r)
		if !ok {
			script = 0
		}

		return append(families(script, cjkCommon(r), loc, class), familiesNamedAfter(r)...)
	}
}

//nolint:gochecknoglobals // the scripts the tables name
var (
	tagHani = shape.MakeTag("hani")
	tagKana = shape.MakeTag("kana")
	tagHang = shape.MakeTag("hang")
	tagArab = shape.MakeTag("arab")
	tagHebr = shape.MakeTag("hebr")
	tagThai = shape.MakeTag("thai")
	tagDeva = shape.MakeTag("deva")
	tagBopo = shape.MakeTag("bopo")
)

func families(weights [2]int, names ...string) []preferredFamily {
	out := make([]preferredFamily, len(names))
	for i, n := range names {
		out[i] = preferredFamily{name: n, regular: weights[0], bold: weights[1]}
	}
	return out
}

//nolint:gochecknoglobals // weights of the regular and bold faces fallen back to
var (
	w300600 = [2]int{300, 600}
	w400700 = [2]int{400, 700}
)

// preferredMacOn is CoreText's fallback as Chrome on macOS gets it:
// Hiragino for Japanese, PingFang (Songti in serif) for Han, Apple SD
// Gothic Neo (AppleMyungjo in serif) for Korean, the Simplified Chinese
// face behind the Japanese and the Korean ones for what they lack, as the
// small forms (﹪). Kana and the shared
// punctuation without a language go to Hiragino Sans, or to PingFang
// where the machine's cascade puts it first (kanaInPingFang, macOS 26.6
// on). PingFang's outlines are Apple's own (hvgl), which no reader but
// CoreText's draws: Hiragino Sans GB stands for it.
func preferredMacOn(
	kanaInPingFang bool,
) func(script shape.Tag, cjk bool, loc locale, class fallbackClass) []preferredFamily {
	return func(script shape.Tag, cjk bool, loc locale, class fallbackClass) []preferredFamily {
		return preferredMac(script, cjk, loc, class, kanaInPingFang)
	}
}

func preferredMac(script shape.Tag, cjk bool, loc locale, class fallbackClass, kanaInPingFang bool) []preferredFamily {
	serif := macSerif(script, loc, class)
	switch {
	case script == tagHani || script == tagKana || script == tagBopo || cjk:
		kana := script == tagKana
		if class == classNamedSerif && serif {
			loc = localeNone // the language has no say in a face it does not name
		}
		// the half-width kana, which the Chinese faces lack
		var narrow []preferredFamily
		if kana && loc == localeNone {
			narrow = families(w300600, "Hiragino Sans")
			if serif {
				narrow = families(w300600, "Hiragino Mincho ProN")
			}
		}
		if serif {
			return append(macSerifCJK(loc), narrow...)
		}
		return append(macSansCJK(loc, kana, kana || cjk, kanaInPingFang), narrow...)
	case script == tagHang:
		if serif {
			return families(w400700, "AppleMyungjo")
		}
		return families(w400700, "Apple SD Gothic Neo")
	case script == tagArab:
		if class == classMono {
			return families(w400700, courierNew, "Geeza Pro")
		}
		return families(w400700, "Geeza Pro")
	}
	if known := macFamiliesOf(script, class, serif); len(known) > 0 {
		return known
	}
	if serif {
		return families(w400700, timesNewRoman)
	}
	return nil
}

// macSerif reports whether macOS draws script in loc in a serif face beside a font of class.
func macSerif(script shape.Tag, loc locale, class fallbackClass) bool {
	switch class {
	case classSerif, classNamedSerifBeforeSerif:
		return true
	case classNamedSerif:
		return !macNamesFace(script, loc)
	case classSansBeforeSerif:
		return loc == localeKo || loc != localeNone && script != tagHang
	case classSans, classMono, classNamedAlone:
	}
	return false
}

// macNamesFace reports whether macOS has a face of its own for script in loc, which it takes
// whatever family the text is in: Korean's for all, Japanese's but for Hangul, and Chinese's
// for Han and the shared punctuation.
func macNamesFace(script shape.Tag, loc locale) bool {
	switch loc {
	case localeKo:
		return true
	case localeJa:
		return script != tagHang
	case localeZhHans, localeZhHant:
		return script != tagHang && script != tagKana
	case localeNone, localeArabic, localeUrdu, localeDevanagari, localeCyrillic:
	}
	return false
}

// macSerifCJK are macOS's serif faces for Han, kana and the shared
// punctuation in loc.
func macSerifCJK(loc locale) []preferredFamily {
	songti := families(w400700, "Songti SC")
	switch loc {
	case localeJa:
		return append(families(w300600, "Hiragino Mincho ProN"), songti...)
	case localeKo:
		return append(families(w400700, "AppleMyungjo"), songti...)
	case localeZhHant:
		return append(families(w400700, "Songti TC"), songti...)
	case localeNone, localeZhHans, localeArabic, localeUrdu, localeDevanagari, localeCyrillic:
	}
	return songti
}

// macSansCJK are macOS's sans-serif faces in loc for Han, for kana, and
// for what Japanese shares: kana and the shared punctuation.
func macSansCJK(loc locale, kana, shared, kanaInPingFang bool) []preferredFamily {
	simplified := append(families(w400700, "PingFang SC"), families(w300600, "Hiragino Sans GB")...)
	hiragino := append(families(w300600, "Hiragino Sans"), simplified...)
	switch loc {
	case localeJa:
		return append(families(w300600, "Hiragino Kaku Gothic ProN"), hiragino...)
	case localeKo:
		return append(families(w400700, "Apple SD Gothic Neo"), simplified...)
	case localeNone, localeArabic, localeUrdu, localeDevanagari, localeCyrillic:
		if shared && !kanaInPingFang {
			return hiragino
		}
		return simplified
	case localeZhHans, localeZhHant:
	}
	switch {
	case kana:
		return hiragino
	case loc == localeZhHant:
		return append(families(w400700, "PingFang TC"), families(w300600, "Hiragino Sans GB")...)
	}
	return simplified
}

// preferredLinux is fontconfig's fallback with the fonts distributions
// ship: Noto's CJK faces by language, then the older ones.
func preferredLinux(script shape.Tag, cjk bool, loc locale, class fallbackClass) []preferredFamily {
	serif := class == classSerif
	cjkFamilies := func(tag string) []preferredFamily {
		if serif {
			return families(w400700, "Noto Serif CJK "+tag, "Source Han Serif "+tag)
		}
		return families(w400700, "Noto Sans CJK "+tag, "Source Han Sans "+tag)
	}
	switch {
	case script == tagHani || script == tagKana || cjk:
		switch loc {
		case localeJa:
			return append(cjkFamilies("JP"), families(w400700, "IPAGothic", "TakaoGothic", "VL Gothic")...)
		case localeKo:
			return append(cjkFamilies("KR"), families(w400700, "NanumGothic", "UnDotum")...)
		case localeZhHant:
			return append(cjkFamilies("TC"), families(w400700, "AR PL UMing TW", "WenQuanYi Zen Hei")...)
		case localeNone, localeZhHans, localeArabic, localeUrdu, localeDevanagari, localeCyrillic:
		}
		if script == tagKana {
			return cjkFamilies("JP")
		}
		return append(cjkFamilies("SC"), families(w400700, "WenQuanYi Zen Hei", "WenQuanYi Micro Hei",
			"Droid Sans Fallback")...)
	case script == tagHang:
		return append(cjkFamilies("KR"), families(w400700, "NanumGothic", "UnDotum")...)
	case script == tagArab:
		return families(w400700, "Noto Sans Arabic", "Noto Naskh Arabic", "DejaVu Sans", "FreeSans")
	case script == tagHebr:
		return families(w400700, "Noto Sans Hebrew", "DejaVu Sans", "FreeSans")
	case script == tagThai:
		return families(w400700, "Noto Sans Thai", "Garuda", "Loma")
	case script == tagDeva:
		return families(w400700, "Noto Sans Devanagari", "Lohit Devanagari", "FreeSans")
	}
	return nil
}
