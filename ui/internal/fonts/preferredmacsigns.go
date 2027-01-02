package fonts

// macSign reports whether r is in the blocks of punctuation, arrows, mathematics, boxes, shapes and
// dingbats, whose faces macOS picks by the block where r belongs to no script.
func macSign(r rune) bool { return r >= 0x2000 && r <= 0x2BFF }

// macSigns are the families macOS falls back to for r, a sign of no script, in order: Chrome 159's on
// macOS 26.6, asked for every sign of those blocks beside Helvetica, Times and Menlo. The order gives 99
// of 100 of them their face; the rest are single signs, as ₼, that the system has a face of their own for.
func macSigns(r rune, class fallbackClass, serif bool) []preferredFamily {
	if braille(r) {
		return families(w400700, "Apple Braille", appleSymbols)
	}

	signs := families(w400700, macSignsFirst(class, serif)...)
	signs = append(signs, families(w400700, macSignsOfBlock(r, serif)...)...)
	signs = append(signs, macSignsOfCJK(serif)...)
	last := families(w400700, menlo, helvetica, appleSymbols, "STIX Two Math", "Geneva", "Helvetica Neue")

	return append(signs, last...)
}

// macSignsOfBlock are Lucida Grande, which has signs of every block, and the family for those of r's:
// before it beside a serif font, and after it beside any other.
func macSignsOfBlock(r rune, serif bool) []string {
	own := ""
	switch {
	case dingbat(r):
		own = "Zapf Dingbats"
	case mathematical(r), ballotBox(r):
		own = appleSymbols
	}

	switch {
	case own == "":
		return []string{lucidaGrande}
	case serif:
		return []string{own, lucidaGrande}
	}

	return []string{lucidaGrande, own}
}

// macSignsFirst are the Mac's families for text, which come before those for signs.
func macSignsFirst(class fallbackClass, serif bool) []string {
	switch {
	case serif:
		return []string{times, timesNewRoman}
	case class == classMono:
		return []string{menlo, times, "Monaco", helvetica, courierNew}
	}

	return []string{helvetica}
}

// macSignsOfCJK are the Chinese, Japanese and Korean faces, which have many a sign in the width of an
// ideograph.
func macSignsOfCJK(serif bool) []preferredFamily {
	if serif {
		signs := families(w400700, "Songti SC")
		signs = append(signs, families(w300600, "Hiragino Mincho ProN")...)

		return append(signs, families(w400700, "AppleMyungjo")...)
	}
	signs := families(w300600, "Hiragino Sans", "Hiragino Sans GB")

	return append(signs, families(w400700, "Apple SD Gothic Neo")...)
}

func braille(r rune) bool { return r >= 0x2800 && r <= 0x28FF }

// dingbat reports whether r is in the block of dingbats, but for ✆ to ✉, which macOS has in Menlo.
func dingbat(r rune) bool { return r >= 0x2700 && r <= 0x27BF && (r < '✆' || r > '✉') }

func ballotBox(r rune) bool { return r >= '☐' && r <= '☒' }

// mathematical reports whether r is in a block of mathematics, or of the long arrows between two of them.
func mathematical(r rune) bool {
	return r >= 0x2200 && r <= 0x22FF || r >= 0x27C0 && r <= 0x27FF || r >= 0x2980 && r <= 0x2AFF
}
