package css

import (
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/style"
)

var _ = writes("transform", transformText, always)

// transformText is transform as getComputedStyle writes it: its functions
// made one matrix(); "" while a translation holds a percentage, which
// only the box's size resolves.
func transformText(s *style.Computed) string {
	if len(s.Transform) == 0 {
		return kwNone
	}
	for _, op := range s.Transform {
		if op.Kind == style.Translate && (op.X.IsPercent || op.Y.IsPercent) {
			return ""
		}
	}

	m := geom.Identity2D()
	for _, op := range s.Transform {
		m = m.Mul(op.At(geom.Vec2{}))
	}

	entries := []float32{m.X.X, m.X.Y, m.Y.X, m.Y.Y, m.Origin.X, m.Origin.Y}
	written := make([]string, len(entries))
	for i, v := range entries {
		written[i] = decimal(snapped(v))
	}
	return "matrix(" + strings.Join(written, ", ") + ")"
}

// snapped is v with the float noise round zero taken off, as a turn by
// a right angle leaves it.
func snapped(v float32) float32 {
	if v > -1e-6 && v < 1e-6 {
		return 0
	}
	return v
}
