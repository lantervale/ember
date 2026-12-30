package animated

import "github.com/lantervale/ember/internal/memsize"

// Held is the bytes of the frames p holds, and of what the later ones are drawn from.
func (p *Picture) Held() int {
	bytes := 0
	for _, frame := range p.Frames {
		bytes += memsize.Image(frame)
	}
	if p.later != nil {
		bytes += memsize.Slice(p.later.from) + memsize.Image(p.later.live)
	}

	return bytes
}
