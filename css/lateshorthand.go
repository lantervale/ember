package css

import (
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// lateShorthand is the late value of the shorthand name whose value v is read
// through variables: on an element, v is substituted as a longhand's is
// (lateOf), split between the longhands, and each reads its share.
func lateShorthand(name, written string, v []Component) *rules.Late[cascade.Shares] {
	longhands := properties.Shorthands[name]
	read := func(substituted []Component) (cascade.Shares, bool) {
		written, err := expand(name, substituted)
		if err != nil {
			return nil, false
		}

		return readShares(longhands, written), true
	}

	return lateOf(name, written, v, read)
}

// readShares is what each of a shorthand's longhands reads of its share. Sides
// given one value, as margin gives its four, read it once.
func readShares(longhands []string, written map[string][]Component) cascade.Shares {
	specified := make(cascade.Shares, len(longhands))
	for i, longhand := range longhands {
		share := written[longhand]
		alike := sideReadingAsLike(longhands[:i], written, longhand)
		if alike >= 0 {
			specified[i] = specified[alike]
			continue
		}
		specified[i], _ = readShare(longhand, share)
	}

	return specified
}

// sideReadingAsLike is the place among longhands of one that differs from
// longhand by its side or corner alone, and was given the same share: it reads
// the same. -1 for none.
func sideReadingAsLike(longhands []string, written map[string][]Component, longhand string) int {
	share := written[longhand]
	ofSide := sideless[longhand]
	if ofSide == "" || len(share) == 0 {
		return -1
	}
	for i, other := range longhands {
		given := written[other]
		same := len(given) == len(share) && &given[0] == &share[0]
		if same && sideless[other] == ofSide {
			return i
		}
	}

	return -1
}

// sideless are the longhands of a side or a corner, by name, each with its name
// without them: those that share one read a value alike.
//
//nolint:gochecknoglobals // derived from the properties
var sideless = func() map[string]string {
	sides := strings.NewReplacer("top", "", "right", "", "bottom", "", "left", "")
	names := map[string]string{}
	for name := range properties.Known {
		ofSide := sides.Replace(name)
		if ofSide != name {
			names[name] = ofSide
		}
	}

	return names
}()
