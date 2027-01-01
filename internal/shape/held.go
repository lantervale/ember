package shape

import "github.com/lantervale/ember/internal/memsize"

// Held is about the bytes of f in memory, not of the file it was read from nor of the fontfile.Font,
// 0 for nil. It grows as runs are shaped: with the lookups read, and a plan for each script.
func (f *Font) Held() int {
	if f == nil {
		return 0
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	bytes := memsize.Struct(f) + memsize.Slice(f.kerns) + f.varStore.Held()
	bytes += f.gsub.held() + f.gpos.held() + f.morx.held()
	if f.arabic != nil {
		bytes += memsize.Struct(f.arabic)
		for _, lk := range f.arabic {
			bytes += lk.held()
		}
	}
	bytes += memsize.Slice(f.normalized) + memsize.Slice(f.shaping.glyphs)

	bytes += memsize.Map(f.plans)
	for _, p := range f.plans {
		bytes += p.held()
	}

	return bytes
}

func (l *layout) held() int {
	bytes := memsize.Map(l.parsed)
	for _, lk := range l.parsed {
		bytes += lk.held()
	}

	return bytes
}

func (lk *lookup) held() int {
	if lk == nil {
		return 0
	}

	return memsize.Struct(lk) + memsize.Slice(lk.subs) + memsize.Slice(lk.first)
}

func (t *morxTable) held() int {
	if t == nil {
		return 0
	}

	bytes := memsize.Struct(t) + memsize.Slice(t.chains)
	for _, chain := range t.chains {
		bytes += memsize.Slice(chain.features) + memsize.Slice(chain.subtables)
		for _, s := range chain.subtables {
			bytes += memsize.Struct(s) + memsize.Slice(s.starts) + memsize.Slice(s.machine.known)
		}
	}

	return bytes
}

// held is the bytes of p. The plan it was turned into has its lists.
func (p *Plan) held() int {
	if p == nil {
		return 0
	}

	bytes := memsize.Struct(p) + memsize.Struct(p.turned)
	bytes += memsize.Slice(p.gsub) + memsize.Slice(p.gpos) + memsize.Slice(p.arabic) + memsize.Slice(p.morx)
	bytes += memsize.Slice(p.first) + memsize.Slice(p.mentioned)
	bytes += memsize.Slice(p.requests) + memsize.Map(p.masks) + memsize.Map(p.pauses)

	return bytes
}
