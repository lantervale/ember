package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// familiesOf is font-family's computed value: each family's name, a
// quoted one with a generic family's keyword kept quoted, as it names a
// family and never the generic one.
func familiesOf(_ *ctx, v []Component) []string {
	var out []string
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		out = append(out, familyEntry(items(part)))
	}

	return out
}

// familyEntry is one family of a font-family list as Font.Family keeps it.
func familyEntry(part []Component) string {
	if len(part) == 1 && part[0].Kind == String && genericFamily(part[0].Text) {
		return computed.QuotedFamily(part[0].Text)
	}

	names := make([]string, 0, len(part))
	for _, c := range part {
		names = append(names, c.Text)
	}

	return strings.Join(names, " ")
}
