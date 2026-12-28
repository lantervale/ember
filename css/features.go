package css

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// kerningWords are font-kerning's keywords.
//
//nolint:gochecknoglobals // a grammar table
var kerningWords = map[string]computed.FontKerning{kwAuto: computed.KerningAuto, kwNormal: computed.KerningNormal,
	kwNone: computed.KerningNone}

// checkFeatures is font-feature-settings' check: normal, or tags each
// with on, off or a whole number.
func checkFeatures(v []Component) error {
	if _, ok := fontFeatures(v); !ok {
		return errors.New(`expected normal, or "tag" with on, off or a number, comma separated`)
	}
	return nil
}

// featureSettings is font-feature-settings as Chrome writes it back: each
// tag once, its last value, in the order of the tags; each quoted, its
// value after it unless 1; "" for normal.
func featureSettings(v []Component) string {
	feats, _ := fontFeatures(v)
	values := map[string]int{}
	for _, f := range feats {
		values[f.Tag] = f.Value
	}
	parts := make([]string, 0, len(values))
	for _, tag := range slices.Sorted(maps.Keys(values)) {
		part := fmt.Sprintf("%q", tag)
		if values[tag] != 1 {
			part += fmt.Sprintf(" %d", values[tag])
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// kwRuby is font-variant-east-asian's ruby, whose feature is ruby too;
// kwSub and kwSuper are vertical-align's and font-variant-position's.
const (
	kwRuby  = computed.WordRuby
	kwSub   = computed.WordSub
	kwSuper = computed.WordSuper
)
