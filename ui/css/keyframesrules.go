//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/rules"
)

// keyframesWithin is ks in a sheet that holds their media query lists
// base places further on, each inside the lists outer too.
func keyframesWithin(ks []rules.SheetKeyframes, outer []int, base int) []rules.SheetKeyframes {
	out := make([]rules.SheetKeyframes, len(ks))
	for i, k := range ks {
		k.Media = append(slices.Clone(outer), k.Media...)
		for j := len(outer); j < len(k.Media); j++ {
			k.Media[j] += base
		}
		out[i] = k
	}

	return out
}
