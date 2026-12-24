package counterstyles

import "github.com/lantervale/ember/internal/computed"

// longhandStyles are those CSS Counter Styles defines by an algorithm, not by
// symbols: a value in words, and Ethiopic's numerals.
func longhandStyles() []*Rule {
	japaneseInformal := &computed.Longhand{
		Lang:     computed.LonghandJapanese,
		Digits:   tenDigits("〇一二三四五六七八九"),
		Markers:  threeMarkers("十百千"),
		Informal: true,
	}
	japaneseFormal := &computed.Longhand{
		Lang:    computed.LonghandJapanese,
		Digits:  tenDigits("零壱弐参四伍六七八九"),
		Markers: threeMarkers("拾百阡"),
	}
	koreanHangulFormal := &computed.Longhand{
		Lang:    computed.LonghandKorean,
		Digits:  tenDigits("영일이삼사오육칠팔구"),
		Markers: threeMarkers("십백천"),
		Groups:  threeMarkers("만억조"),
	}
	koreanHanjaInformal := &computed.Longhand{
		Lang:     computed.LonghandKorean,
		Digits:   tenDigits("零一二三四五六七八九"),
		Markers:  threeMarkers("十百千"),
		Groups:   threeMarkers("萬億兆"),
		Informal: true,
	}
	koreanHanjaFormal := &computed.Longhand{
		Lang:    computed.LonghandKorean,
		Digits:  tenDigits("零壹貳參四五六七八九"),
		Markers: threeMarkers("拾百仟"),
		Groups:  threeMarkers("萬億兆"),
	}
	simplifiedInformal := &computed.Longhand{
		Lang:     computed.LonghandChinese,
		Digits:   tenDigits("零一二三四五六七八九"),
		Markers:  threeMarkers("十百千"),
		Groups:   [3]string{"万", "亿", "万亿"},
		Informal: true,
	}
	simplifiedFormal := &computed.Longhand{
		Lang:    computed.LonghandChinese,
		Digits:  tenDigits("零壹贰叁肆伍陆柒捌玖"),
		Markers: threeMarkers("拾佰仟"),
		Groups:  [3]string{"万", "亿", "万亿"},
	}
	traditionalInformal := &computed.Longhand{
		Lang:     computed.LonghandChinese,
		Digits:   tenDigits("零一二三四五六七八九"),
		Markers:  threeMarkers("十百千"),
		Groups:   threeMarkers("萬億兆"),
		Informal: true,
	}
	traditionalFormal := &computed.Longhand{
		Lang:    computed.LonghandChinese,
		Digits:  tenDigits("零壹貳參肆伍陸柒捌玖"),
		Markers: threeMarkers("拾佰仟"),
		Groups:  threeMarkers("萬億兆"),
	}

	return []*Rule{
		inJapanese("japanese-informal", japaneseInformal),
		inJapanese("japanese-formal", japaneseFormal),
		inKorean("korean-hangul-formal", koreanHangulFormal),
		inKorean("korean-hanja-informal", koreanHanjaInformal),
		inKorean("korean-hanja-formal", koreanHanjaFormal),
		inChinese("simp-chinese-informal", simplifiedInformal, "负"),
		inChinese("simp-chinese-formal", simplifiedFormal, "负"),
		inChinese(tradChineseInformal, traditionalInformal, "負"),
		inChinese("trad-chinese-formal", traditionalFormal, "負"),
		NewRule("cjk-ideographic", Extends(tradChineseInformal)),
		NewRule(
			"ethiopic-numeric",
			System(computed.CounterEthiopic, 0),
			Ranges([2]int{1, computed.Infinite}),
			Suffix("/ "),
		),
	}
}

func inJapanese(name string, words *computed.Longhand) *Rule {
	return NewRule(
		name,
		Longhand(words),
		Ranges([2]int{-9999, 9999}),
		Negative("マイナス", ""),
		Suffix(ideographicComma),
		Fallback(cjkDecimal),
	)
}

func inKorean(name string, words *computed.Longhand) *Rule {
	return NewRule(
		name,
		Longhand(words),
		Negative("마이너스 ", ""),
		Suffix(", "),
		Fallback(cjkDecimal),
	)
}

func inChinese(name string, words *computed.Longhand, minus string) *Rule {
	return NewRule(
		name,
		Longhand(words),
		Negative(minus, ""),
		Suffix(ideographicComma),
		Fallback(cjkDecimal),
	)
}

func tenDigits(s string) [10]string { return [10]string(characters(s)) }

func threeMarkers(s string) [3]string { return [3]string(characters(s)) }
