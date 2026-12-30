package fonts

import (
	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/memsize"
)

// Held is what the set read of font files to measure text: so many of them, and their bytes in
// memory.
type Held struct {
	Files, Bytes int
}

// Held goes through the files read, for a reader that asks now and then. The file itself is counted
// only for a font a page brought: the machine's are mapped, and a program's are its own.
func (s *Set) Held() Held {
	var held Held
	seen := map[*fontfile.Font]bool{}
	for _, c := range s.facesRead() {
		held.Bytes += c.shaper.Held() + memsize.Map(c.han) + memsize.Map(c.pairs)
		if seen[c.font] {
			continue
		}

		seen[c.font] = true
		held.Files++
		held.Bytes += c.font.Held() + c.Variable().Held()
		if c.web != nil && !c.web.Installed {
			held.Bytes += len(c.TTF)
		}
	}

	return held
}

// facesRead are the faces whose files were read: those text is drawn with, and those tried for a character
// that they lack.
func (s *Set) facesRead() []*Face {
	var read []*Face
	for _, c := range s.Faces() {
		if c.font != nil {
			read = append(read, c)
		}
	}
	for _, c := range s.fallback.read {
		if c != nil && c.font != nil {
			read = append(read, c)
		}
	}

	return read
}
