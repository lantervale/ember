package cascade

import "github.com/lantervale/ember/internal/values"

// refusedRadii reports a radial gradient's explicit size CSS has no value
// for: a radius that is no length or percentage, one written plain below
// nothing (a calculation that comes to less is held to 0), or a circle's
// holding a percentage.
func refusedRadii(sizes []values.Size) bool {
	for _, size := range sizes {
		if refusedOffset(size) || size.BelowZero() {
			return true
		}
	}
	if len(sizes) != 1 {
		return false
	}

	return sizes[0].Dim().HasPercent()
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
