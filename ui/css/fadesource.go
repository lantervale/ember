//ember:token-free
package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// fadeSourcePrefix opens a cross-fade()'s source: its own text, which
// names the composed picture wherever an image's address goes, as a data
// URL would.
const fadeSourcePrefix = fnCrossFade + "("

// FadeSource is the address of a cross-fade(): its text, every picture
// by its resolved address, a colour in hexadecimal, a gradient as
// written, each with its share where one is written.
func FadeSource(fades []computed.Fade) string {
	parts := make([]string, 0, len(fades))
	for _, f := range fades {
		parts = append(parts, fadeText(f))
	}
	return fadeSourcePrefix + strings.Join(parts, ", ") + ")"
}

func fadeText(f computed.Fade) string {
	var text string
	switch {
	case f.Colored:
		text = "#" + hexDigits(colourOfLinear(f.Color).SRGB())
	case f.Gradient != nil:
		text = f.Text
	default:
		text = "url(" + strconv.Quote(f.Source) + ")"
	}
	if f.Shared {
		pct := math.Round(float64(f.Share)*1e4) / 100
		text += " " + decimal(float32(pct)) + "%"
	}
	return text
}

// IsFadeSource reports whether src is a cross-fade()'s address.
func IsFadeSource(src string) bool { return strings.HasPrefix(src, fadeSourcePrefix) }

// ParseFades reads a cross-fade()'s address back into its pictures, as
// FadeSource wrote it; false for any other address.
func ParseFades(src string) ([]computed.Fade, bool) {
	if !IsFadeSource(src) {
		return nil, false
	}
	v := componentsOf(src)
	if len(v) != 1 || !isCrossFade(v[0]) {
		return nil, false
	}
	x := &ctx{c: computed.Blank()}
	fades := x.resolveFades(readFades(v[0]))
	return fades, fades != nil
}
