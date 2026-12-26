package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusedRadii reports a radial gradient's explicit size CSS has no value
// for: a radius that is no length or percentage, a negative one, or a
// circle's in a percentage.
func refusedRadii(sizes []values.Size) bool {
	for _, size := range sizes {
		if refusedOffset(size) || negativeSize(size) {
			return true
		}
	}
	if len(sizes) != 1 {
		return false
	}
	pct, isPct := sizes[0].Dim().ConstantPct()

	return isPct && pct != 0
}

// negativeSize reports a size written below nothing.
func negativeSize(size values.Size) bool {
	if size.Kind() != computed.Fixed {
		return false
	}
	d := size.Dim()

	return d.Px < 0 || d.Em < 0 || d.Rem < 0 || d.Pct < 0
}

// misplacedHint reports a transition hint CSS has no place for: before the
// first colour stop, after the last, or right after another hint.
func misplacedHint(stops []values.Stop) bool {
	last := len(stops) - 1
	afterAHint := false
	for i, stop := range stops {
		if stop.Hint && (i == 0 || i == last || afterAHint) {
			return true
		}
		afterAHint = stop.Hint
	}

	return false
}
