package style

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
