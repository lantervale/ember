package computed

import "github.com/lantervale/ember/color"

// Fade is one picture of a cross-fade(): a picture by its address, a
// gradient or a colour, and its share of the whole, 0 to 1, Shared when
// written.
type Fade struct {
	Source   string
	Gradient *Gradient
	// Text is a gradient's, as computed, which names it in the
	// cross-fade's own address.
	Text    string
	Color   color.Color
	Colored bool
	Share   float32
	Shared  bool
}

func (f *Fade) equal(o *Fade) bool {
	return f.Source == o.Source && f.Gradient.equal(o.Gradient) && f.Text == o.Text && f.Color == o.Color &&
		f.Colored == o.Colored && f.Share == o.Share && f.Shared == o.Shared
}

// Shares are the shares of fades as CSS sets them: those not given
// share what the given ones leave of the whole, evenly, none under 0;
// shares over the whole together are scaled down to it, and under it
// leave the rest clear.
func Shares(fades []Fade) []float32 {
	out := make([]float32, len(fades))
	given := float32(0)
	free := 0
	for _, f := range fades {
		if f.Shared {
			given += f.Share
		} else {
			free++
		}
	}
	rest := max(1-given, 0)
	for i, f := range fades {
		if f.Shared {
			out[i] = f.Share
		} else {
			out[i] = rest / float32(free)
		}
	}
	total := float32(0)
	for _, share := range out {
		total += share
	}
	if total <= 1 {
		return out
	}
	for i := range out {
		out[i] /= total
	}
	return out
}
