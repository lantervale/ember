package fonts

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/colourfont"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/internal/varfont"
)

// drawnAsEmoji are the characters that are pictures where nothing asks for the text form (Unicode's
// Emoji_Presentation), and the letters flags are made of.
//
//nolint:gochecknoglobals // a table, never written
var drawnAsEmoji = ranges(
	0x231A, 0x231B, 0x23E9, 0x23EC, 0x23F0, 0x23F0, 0x23F3, 0x23F3, 0x25FD, 0x25FE, 0x2614, 0x2615,
	0x2648, 0x2653, 0x267F, 0x267F, 0x2693, 0x2693, 0x26A1, 0x26A1, 0x26AA, 0x26AB, 0x26BD, 0x26BE,
	0x26C4, 0x26C5, 0x26CE, 0x26CE, 0x26D4, 0x26D4, 0x26EA, 0x26EA, 0x26F2, 0x26F3, 0x26F5, 0x26F5,
	0x26FA, 0x26FA, 0x26FD, 0x26FD, 0x2705, 0x2705, 0x270A, 0x270B, 0x2728, 0x2728, 0x274C, 0x274C,
	0x274E, 0x274E, 0x2753, 0x2755, 0x2757, 0x2757, 0x2795, 0x2797, 0x27B0, 0x27B0, 0x27BF, 0x27BF,
	0x2B1B, 0x2B1C, 0x2B50, 0x2B50, 0x2B55, 0x2B55,
	0x1F004, 0x1F004, 0x1F0CF, 0x1F0CF, 0x1F18E, 0x1F18E, 0x1F191, 0x1F19A, 0x1F1E6, 0x1F1FF,
	0x1F201, 0x1F201, 0x1F21A, 0x1F21A, 0x1F22F, 0x1F22F, 0x1F232, 0x1F236, 0x1F238, 0x1F23A,
	0x1F250, 0x1F251, 0x1F300, 0x1F320, 0x1F32D, 0x1F335, 0x1F337, 0x1F37C, 0x1F37E, 0x1F393,
	0x1F3A0, 0x1F3CA, 0x1F3CF, 0x1F3D3, 0x1F3E0, 0x1F3F0, 0x1F3F4, 0x1F3F4, 0x1F3F8, 0x1F43E,
	0x1F440, 0x1F440, 0x1F442, 0x1F4FC, 0x1F4FF, 0x1F53D, 0x1F54B, 0x1F54E, 0x1F550, 0x1F567,
	0x1F57A, 0x1F57A, 0x1F595, 0x1F596, 0x1F5A4, 0x1F5A4, 0x1F5FB, 0x1F64F, 0x1F680, 0x1F6C5,
	0x1F6CC, 0x1F6CC, 0x1F6D0, 0x1F6D2, 0x1F6D5, 0x1F6D8, 0x1F6DC, 0x1F6DF, 0x1F6EB, 0x1F6EC,
	0x1F6F4, 0x1F6FC, 0x1F7E0, 0x1F7EB, 0x1F7F0, 0x1F7F0, 0x1F90C, 0x1F93A, 0x1F93C, 0x1F945,
	0x1F947, 0x1F9FF, 0x1FA70, 0x1FAFF,
)

// ranges is the table of the characters between each pair of bounds, in order.
func ranges(bounds ...rune) *unicode.RangeTable {
	table := &unicode.RangeTable{}
	for pair := range slices.Chunk(bounds, 2) {
		lo, hi := uint32(pair[0]), uint32(pair[1]) //nolint:gosec // characters are never negative
		if hi > 0xFFFF {
			table.R32 = append(table.R32, unicode.Range32{Lo: lo, Hi: hi, Stride: 1})
			continue
		}
		//nolint:gosec // of the first plane
		table.R16 = append(table.R16, unicode.Range16{Lo: uint16(lo), Hi: uint16(hi), Stride: 1})
	}

	return table
}

// PresentationOf is how f's text has the signs that may be emoji.
func PresentationOf(f computed.Font) shape.Presentation {
	if f.Emoji == computed.PictureEmoji {
		return shape.AsPictures
	}

	return shape.ByItself
}

// ownPicture reports whether one of the set's own emoji draws cluster: never a character of one byte, a digit, as
// drawing asks for none.
func (s *Set) ownPicture(cluster string) bool {
	return s.emoji != nil && len(cluster) > 1 && s.emoji(cluster)
}

// pictureAdvance is the advance of cluster where a picture draws it whole: one of the set's own emoji, an em
// wide, or a glyph of the font of emoji it asks for; false for any other.
func (s *Set) pictureAdvance(f computed.Font, cluster string) (float32, bool) {
	if len(cluster) == 1 && f.Emoji != computed.PictureEmoji {
		return 0, false
	}
	if s.ownPicture(cluster) {
		return f.Size, true
	}
	first, _ := utf8.DecodeRuneInString(cluster)
	face, _ := s.asked(f, cluster, 0, first)
	if face == nil {
		return 0, false
	}

	// it is counted and tallied as one, by the one who asks
	counted, tallied := s.counted, s.tallies
	s.tallies = nil
	defer func() { s.counted, s.tallies = counted, tallied }()

	var at varfont.Coords
	if ch := s.chained(f); ch != nil {
		at = ch.Instance(face)
	}
	glyphs := s.clusterGlyphs(face, cluster, 0, len(cluster))
	units := s.shaped(face, shape.Script(cluster), f, glyphs, at, context{}, all)

	return units * s.em(face, f.Size) / face.upem, true
}

// asked is the font that draws the character r of text at i where what follows makes an emoji of it, and the end
// of its cluster, which that font draws whole; nil for any other. It is the first of f's list that has pictures
// and the whole cluster, else the machine's font of emoji: one of outlines is passed over, though it has r.
func (s *Set) asked(f computed.Font, text string, i int, r rune) (*Face, int) {
	if !PresentationOf(f).AskedAsEmoji(r, text[i+utf8.RuneLen(r):]) {
		return nil, 0
	}
	cluster, _, _, _ := uniseg.FirstGraphemeClusterInString(text[i:], -1)
	end := i + len(cluster)

	listed, waiting := s.listed(f, r, cluster)
	if listed != nil {
		return listed, end
	}
	if waiting || !s.fallback.on || s.installed == nil {
		return nil, 0
	}
	if machines := s.machinesEmoji(r, s.contextOf(f)); machines != nil {
		return machines, end
	}

	return nil, 0
}

// listed is the first face f's text is drawn with that has pictures and the whole of cluster, which r starts;
// waiting is true where the file of one before it is on its way, which it asks for as text does.
func (s *Set) listed(f computed.Font, r rune, cluster string) (*Face, bool) {
	ch := s.chained(f)
	if ch == nil {
		if c := s.Face(f); c != nil && c.pictured() && s.hasWhole(c, cluster) {
			return c, false
		}

		return nil, false
	}
	for _, c := range ch.entries {
		if !c.covers(r) || c.gone() {
			continue
		}
		if c.font == nil {
			s.Want(c.web)

			return nil, true
		}
		if c.pictured() && s.hasWhole(c, cluster) {
			return c, false
		}
	}

	return nil, false
}

func (s *Set) hasWhole(c *Face, cluster string) bool {
	for _, r := range cluster {
		if shape.InCluster(r) && !s.hasGlyph(c, r) {
			return false
		}
	}

	return true
}

// pictured reports whether c, whose file is read, has glyphs in colour.
func (c *Face) pictured() bool {
	if c.font == nil {
		return false
	}
	if c.colour == 0 {
		c.colour = -1
		if colourfont.Parse(c.TTF, c.font) != nil {
			c.colour = 1
		}
	}

	return c.colour > 0
}

// isApples reports whether c, whose file is read, is Apple Color Emoji.
func (c *Face) isApples() bool {
	if c.apples == 0 && c.font != nil {
		c.apples = -1
		if colourfont.Apples(c.TTF) {
			c.apples = 1
		}
	}

	return c.apples > 0
}

// machinesEmoji is the machine's font of emoji that has r, one that the list names before another, kept for each
// character and context. It is among the faces of the context for shape.TheMachinesEmoji and not for r, which
// stays in the font of the text where nothing asks for more.
func (s *Set) machinesEmoji(r rune, cx fallbackContext) *Face {
	key := fallbackKey{r, cx}
	if face, ok := s.fallback.asked[key]; ok {
		return face
	}

	var pictured []string
	for _, name := range cx.behind.all() {
		family := s.installed.family(name)
		if family != nil && len(family.faces) > 0 && family.faces[0].coverage().pictures {
			pictured = append(pictured, name)
		}
	}
	face := s.firstWith(r, cx, slices.Values(append(pictured, emojiFamilies...)))

	if s.fallback.asked == nil {
		s.fallback.asked = map[fallbackKey]*Face{}
	}
	s.fallback.asked[key] = face
	if face != nil && !s.drawsAsked(cx, face) {
		s.assign(cx, face, shape.TheMachinesEmoji)
	}

	return face
}

func (s *Set) drawsAsked(cx fallbackContext, face *Face) bool {
	d := s.fallback.drawn[cx]

	return d != nil && slices.Contains(d.runes[face], shape.TheMachinesEmoji)
}

// inCluster appends to run the character r of text at i, one of a cluster that face draws: nothing where
// face has no glyph for it and its shaping does not read it, as in drawing.
func (s *Set) inCluster(run []shape.Glyph, face *Face, i int, r rune) []shape.Glyph {
	g, err := face.font.GlyphIndex(&s.buf, r)
	if err != nil || g == 0 && !joins(r) {
		return run
	}

	//nolint:gosec // a glyph index and a text offset
	return append(run, shape.Glyph{ID: uint16(g), Cluster: int32(i), Char: r})
}

// clusterGlyphs are the glyphs of face for the cluster of text from start to end.
func (s *Set) clusterGlyphs(face *Face, text string, start, end int) []shape.Glyph {
	var glyphs []shape.Glyph
	for i, r := range text[start:end] {
		glyphs = s.inCluster(glyphs, face, start+i, r)
	}

	return glyphs
}
