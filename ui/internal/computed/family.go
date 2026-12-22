package computed

import "strings"

// QuotedFamily is the entry of Font.Family for a family a sheet named in
// quotes with a generic family's keyword ("serif"): a family of that
// name, never the generic one. Other names are their own entries, quoted
// or not.
func QuotedFamily(name string) string {
	return `"` + name + `"`
}

// FamilyName is the family an entry of Font.Family names, and whether
// it was quoted as QuotedFamily keeps it.
func FamilyName(entry string) (string, bool) {
	inner, quoted := strings.CutPrefix(entry, `"`)
	if !quoted {
		return entry, false
	}

	return strings.TrimSuffix(inner, `"`), true
}

//nolint:gochecknoglobals // the generic families' keywords
var genericFamilies = [...]string{"serif", "sans-serif", "monospace", "cursive", "fantasy", "system-ui", "math",
	"emoji", "fangsong", "ui-serif", "ui-sans-serif", "ui-monospace", "ui-rounded"}

// GenericFamily reports a generic font family's keyword, in any case,
// without allocating: a face is looked up for every text run.
func GenericFamily(name string) bool {
	for _, generic := range genericFamilies {
		if strings.EqualFold(name, generic) {
			return true
		}
	}

	return false
}

// NamesFamily reports whether entry of Font.Family names a family a face
// can have: any but a generic keyword left unquoted.
func NamesFamily(entry string) bool {
	name, quoted := FamilyName(entry)

	return quoted || !GenericFamily(name)
}
