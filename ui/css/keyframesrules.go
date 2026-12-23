//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/rules"
)

// keyframesRule is an @keyframes rule where it stands in its sheet.
type keyframesRule struct {
	rules.Keyframes
	// media are the @media rules it stands in, the outermost first, as
	// places in its sheet's list.
	media []int
	// written is its name as written.
	written string
}

// keyframesWithin is ks in a sheet that holds their media query lists
// base places further on, each inside the lists outer too.
func keyframesWithin(ks []keyframesRule, outer []int, base int) []keyframesRule {
	out := make([]keyframesRule, len(ks))
	for i, k := range ks {
		k.media = append(slices.Clone(outer), k.media...)
		for j := len(outer); j < len(k.media); j++ {
			k.media[j] += base
		}
		out[i] = k
	}

	return out
}
