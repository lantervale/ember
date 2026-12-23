//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/computed"
)

// refusedAligns are the alignments each property of a rule written in Go does
// not take, though its type lets it be given them. The parser refuses the same
// ones in a text.
//
//nolint:gochecknoglobals // lookup table
var refusedAligns = map[string][]computed.Align{
	propAlignItems: {
		computed.AlignAuto, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly,
	},
	propJustifyContent: {
		computed.AlignAuto, computed.AlignBaseline, computed.AlignLastBaseline,
	},
}

// withoutRefused is decls without those whose property does not take their value,
// and what to say of each.
func withoutRefused(decls []Declaration) ([]Declaration, []refusedValue) {
	var kept []Declaration
	var refused []refusedValue
	for _, d := range decls {
		value := refusedText(&d)
		if value == "" {
			kept = append(kept, d)
			continue
		}

		refused = append(refused, refusedValue{
			declaration: d,
			said:        d.Name() + " does not take " + value,
		})
	}

	return kept, refused
}

// refusedValue is a declaration dropped for its value, and the warning of it.
type refusedValue struct {
	declaration Declaration
	said        string
}

// refusedText is the value of d as a text says it when d's property does not
// take it, else "".
func refusedText(d *Declaration) string {
	specified, _ := d.Specified()
	align, isAlign := specified.(computed.Align)
	if !isAlign || !slices.Contains(refusedAligns[d.Name()], align.Position()) {
		return ""
	}

	return alignText(align)
}
