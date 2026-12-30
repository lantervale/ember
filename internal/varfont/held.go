package varfont

import "github.com/lantervale/ember/internal/memsize"

// Held is about the bytes of f in memory, not of the file it was read from, 0 for nil.
func (f *Font) Held() int {
	if f == nil {
		return 0
	}

	bytes := memsize.Struct(f) + f.hvar.Held()
	bytes += memsize.Slice(f.Axes) + memsize.Slice(f.Instances)
	bytes += memsize.Slice(f.gvar.offsets) + memsize.Slice(f.gvar.shared) + memsize.Slice(f.hvarMap.entries)
	for _, tuple := range f.gvar.shared {
		bytes += memsize.Slice(tuple)
	}

	return bytes
}

// Held is the bytes of s in memory, 0 for nil.
func (s *ItemStore) Held() int {
	if s == nil {
		return 0
	}

	bytes := memsize.Struct(s) + memsize.Slice(s.regions) + memsize.Slice(s.data)
	for _, region := range s.regions {
		bytes += memsize.Slice(region)
	}
	for _, items := range s.data {
		bytes += memsize.Slice(items.regions) + memsize.Slice(items.deltas)
	}

	return bytes
}
