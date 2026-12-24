package agent

import (
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// fontSizeOf is the size of a font element: one of seven, or as many steps from the
// third, larger with + and smaller with -.
func fontSizeOf(value string) []rules.Declaration {
	const third = 3

	value = strings.TrimLeft(value, htmlSpace)
	larger, up := strings.CutPrefix(value, "+")
	smaller, down := strings.CutPrefix(value, "-")
	digits := value
	switch {
	case up:
		digits = larger
	case down:
		digits = smaller
	}
	if digits != strings.TrimLeft(digits, htmlSpace) {
		return nil
	}

	size, given := LeadingInteger(digits)
	if !given {
		return nil
	}
	switch {
	case up:
		size = third + size
	case down:
		size = third - size
	}

	return []rules.Declaration{style.FontSize(fontSizeAt(size))}
}

// fontSizeAt is a size of a font element, the nearest for one out of the seven.
func fontSizeAt(size int) style.FontSizeWord {
	sizes := []style.FontSizeWord{
		style.FontSizeXSmall,
		style.FontSizeSmall,
		style.FontSizeMedium,
		style.FontSizeLarge,
		style.FontSizeXLarge,
		style.FontSizeXXLarge,
		style.FontSizeXXXLarge,
	}
	size = min(max(size, 1), len(sizes))

	return sizes[size-1]
}

// fontFacesOf are the faces of a font element, which Chrome reads as the value of
// font-family: a keyword of the cascade alone is that keyword, and among others it
// voids them all, as a word CSS reads as a number does.
func fontFacesOf(value string) []rules.Declaration {
	names := facesIn(value)
	if len(names) == 0 {
		return nil
	}

	if len(names) == 1 {
		keyword, known := cascadeWords[strings.ToLower(names[0])]
		if known {
			return []rules.Declaration{style.FontFamily(keyword)}
		}
	}

	inList := len(names) > 1
	for _, name := range names {
		reserved := inList && reservedName(name)
		if reserved || misread(name) {
			return nil
		}
	}

	return []rules.Declaration{style.FontFamily(names)}
}

// facesIn are the names of a list, one space between their words.
func facesIn(value string) []string {
	var names []string
	for name := range strings.SplitSeq(value, ",") {
		words := strings.Fields(name)
		if len(words) > 0 {
			names = append(names, strings.Join(words, " "))
		}
	}

	return names
}

// cascadeWords are the keywords of the cascade, in lower case.
//
//nolint:gochecknoglobals // lookup table
var cascadeWords = map[string]style.Keyword{
	"initial":      style.Initial,
	"inherit":      style.Inherit,
	"unset":        style.Unset,
	"revert":       style.Revert,
	"revert-layer": style.RevertLayer,
}

// reservedName reports whether CSS keeps name from the families of a list.
func reservedName(name string) bool {
	name = strings.ToLower(name)

	_, known := cascadeWords[name]

	return known || name == "default"
}

// misread reports whether CSS, given name without quotes, reads one of its words as
// a sign or a number. A name of anything but plain words is quoted, and never is.
func misread(name string) bool {
	numeric := false
	for word := range strings.SplitSeq(name, " ") {
		if !plainWord(word) {
			return false
		}
		afterSign, signed := strings.CutPrefix(word, "-")
		if signed && (afterSign == "" || isDigit(afterSign[0])) {
			numeric = true
		}
	}

	return numeric
}

// plainWord reports whether word is letters, digits after the first, - and _.
func plainWord(word string) bool {
	for i, r := range word {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' || r == '-' || r >= 0x80
		digit := r >= '0' && r <= '9'
		if !letter && (i == 0 || !digit) {
			return false
		}
	}

	return true
}
