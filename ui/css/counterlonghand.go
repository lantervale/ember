package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// internalSystems are the systems of the complex predefined counter
// styles, which CSS Counter Styles defines by their algorithm: only the
// predefined sheet names them. Ethiopic's has no table.
//
//nolint:gochecknoglobals // lookup table
var internalSystems = map[string]*computed.Longhand{
	"-ember-japanese-informal":     longhandTable(computed.LonghandJapanese, true, "〇一二三四五六七八九", "十百千", ""),
	"-ember-japanese-formal":       longhandTable(computed.LonghandJapanese, false, "零壱弐参四伍六七八九", "拾百阡", ""),
	"-ember-korean-hangul-formal":  longhandTable(computed.LonghandKorean, false, "영일이삼사오육칠팔구", "십백천", "만억조"),
	"-ember-korean-hanja-informal": longhandTable(computed.LonghandKorean, true, "零一二三四五六七八九", "十百千", "萬億兆"),
	"-ember-korean-hanja-formal":   longhandTable(computed.LonghandKorean, false, "零壹貳參四五六七八九", "拾百仟", "萬億兆"),
	"-ember-simp-chinese-informal": longhandTable(computed.LonghandChinese, true, "零一二三四五六七八九", "十百千", "万亿"),
	"-ember-simp-chinese-formal":   longhandTable(computed.LonghandChinese, false, "零壹贰叁肆伍陆柒捌玖", "拾佰仟", "万亿"),
	"-ember-trad-chinese-informal": longhandTable(computed.LonghandChinese, true, "零一二三四五六七八九", "十百千", "萬億兆"),
	"-ember-trad-chinese-formal":   longhandTable(computed.LonghandChinese, false, "零壹貳參肆伍陸柒捌玖", "拾佰仟", "萬億兆"),
	"-ember-ethiopic-numeric":      nil,
}

// longhandTable is a longhand style of lang: its ten digits, its three
// markers and the markers of its groups, a simplified Chinese 10¹²
// written 万亿.
func longhandTable(lang computed.LonghandLang, informal bool, digits, markers, groups string) *computed.Longhand {
	l := &computed.Longhand{Lang: lang, Informal: informal}
	for i, r := range []rune(digits) {
		l.Digits[i] = string(r)
	}
	for i, r := range []rune(markers) {
		l.Markers[i] = string(r)
	}
	for i, r := range []rune(groups) {
		l.Groups[i] = string(r)
	}
	if groups == "万亿" {
		l.Groups[2] = groups
	}
	return l
}

// internalSystem is the system of a complex predefined style v names,
// false when it names none.
func internalSystem(v []Component) (computed.CounterSystem, *computed.Longhand, bool) {
	if len(v) != 1 || v[0].Kind != Ident {
		return 0, nil, false
	}
	l, ok := internalSystems[strings.ToLower(v[0].Text)]
	if !ok {
		return 0, nil, false
	}
	if l == nil {
		return computed.CounterEthiopic, nil, true
	}
	return computed.CounterLonghand, l, true
}
