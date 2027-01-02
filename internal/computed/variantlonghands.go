package computed

// VariantLonghands are font-variant's longhands, in the order they serialise.
//
//nolint:gochecknoglobals // a shorthand's longhands, read-only
var VariantLonghands = []string{
	PropLigatures, PropCaps, PropAlternates, PropNumeric, PropEastAsian, PropPosition, PropEmoji,
}

// VariantGroups are, for each longhand of font-variant kept as its words, its
// keywords by group: a value takes at most one of each group, written back in
// this order. font-variant-caps and font-variant-emoji are keywords of their own.
//
//nolint:gochecknoglobals // a grammar table, read-only
var VariantGroups = map[string][][]string{
	PropLigatures: {{"common-ligatures", "no-common-ligatures"},
		{"discretionary-ligatures", "no-discretionary-ligatures"}, {"historical-ligatures", "no-historical-ligatures"},
		{"contextual", "no-contextual"}},
	PropNumeric: {{"lining-nums", "oldstyle-nums"}, {"proportional-nums", "tabular-nums"},
		{"diagonal-fractions", "stacked-fractions"}, {"ordinal"}, {"slashed-zero"}},
	PropEastAsian: {{"jis78", "jis83", "jis90", "jis04", "simplified", "traditional"},
		{"full-width", "proportional-width"}, {"ruby"}},
	PropAlternates: {{"historical-forms"}},
	PropPosition:   {{WordSub, WordSuper}},
}
