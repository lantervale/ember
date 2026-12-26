package values

import "github.com/lantervale/ember/internal/computed"

// Size is a length-percentage or a sizing keyword as a declaration says it, with
// nothing of the element, and small, since every element that places the
// declaration copies it (ember#952). The common value, a sum of pixels, ems, rems
// and a percentage, is its parts; a value that is more, a math function left on
// it, a flex value or a unit of the viewport, a container or the font beyond em
// and rem, waits for the element behind a pointer (Maths), as do the sizes a
// calc-size() works on (Sized). The zero value is auto.
type Size struct {
	kind computed.LengthKind
	// percent is set when a percentage is in the value, 0% included.
	percent bool
	// summed is set when the value is one length or percentage below 0 that a
	// calculation came to (Summed), scripted when a script's typed OM set it
	// (Scripted).
	summed, scripted bool
	px, em, rem, pct float64
	maths            *Dim
	sized            *CalcSize
}

// NewSize is the length-percentage d for the kind Fixed,
// fit-content(<length-percentage>) for FitContent, else the sizing keyword kind
// names, d then unused.
//
// The pointer to the maths is to a copy made in its branch alone, so the common
// value puts nothing on the heap: taking d's own address would, on every call.
func NewSize(kind computed.LengthKind, d Dim) Size {
	s := Size{kind: kind}
	if kind != computed.Fixed && kind != computed.FitContent {
		return s
	}

	if d.HasTerms() || d.RelMask() != 0 || d.IsFlex() {
		kept := new(Dim)
		*kept = d
		s.maths = kept

		return s
	}

	s.px = d.Value()
	s.em, s.rem = d.Em, d.Rem
	s.pct, s.percent = d.Pct, d.HasPercent()

	return s
}

// FitContent is fit-content() of the length-percentage s.
func FitContent(s Size) Size {
	s.kind = computed.FitContent

	return s
}

// NewCalcSize is the size a calc-size() made of parts is.
func NewCalcSize(parts CalcSizeParts) Size {
	return Size{sized: &CalcSize{parts: parts}}
}

// Kind is Fixed for a length-percentage, else the keyword; of no meaning for a
// calc-size().
func (s Size) Kind() computed.LengthKind { return s.kind }

// Maths is its value when it is more than the common sum, nil for that one.
func (s Size) Maths() *Dim { return s.maths }

// Px are the pixels of the common sum.
func (s Size) Px() float64 { return s.px }

// Em are the ems of the common sum.
func (s Size) Em() float64 { return s.em }

// Rem are the rems of the common sum.
func (s Size) Rem() float64 { return s.rem }

// Percent is the percentage of the common sum, false when it has none.
func (s Size) Percent() (float64, bool) { return s.pct, s.percent }

// Sized is its calc-size(), nil for any other size.
func (s Size) Sized() *CalcSize { return s.sized }

// InPixels is the common sum with its ems and rems in pixels, em and rem being the
// two font sizes, and no longer a calculation; any other size as it is.
func (s Size) InPixels(em, rem float64) Size {
	s.px += s.em*em + s.rem*rem
	s.em, s.rem = 0, 0
	s.summed, s.scripted = false, false

	return s
}

// Dim is the length-percentage s as one dimension: the maths left on it, else the sum
// of its parts.
func (s Size) Dim() Dim {
	if s.maths != nil {
		return *s.maths
	}

	return Dim{
		Px:  s.px,
		Em:  s.em,
		Rem: s.rem,
		Pct: s.pct,
		typ: Length,
		pct: s.percent,
	}
}

// Plus is the sum of s and o, false where one of them is no length-percentage: a
// keyword, a calc-size() or a flex value.
func (s Size) Plus(o Size) (Size, bool) {
	if !s.adds() || !o.adds() {
		return Size{}, false
	}

	if s.maths == nil && o.maths == nil {
		s.px += o.px
		s.em += o.em
		s.rem += o.rem
		s.pct += o.pct
		s.percent = s.percent || o.percent

		return s.Summed(), true
	}

	sum, ok := s.Dim().Add(o.Dim(), 1)

	return NewSize(computed.Fixed, sum), ok
}

// Summed is s as what a calculation came to: below 0, a property that takes nothing
// there counts it as 0, where it refuses the same length written plain.
func (s Size) Summed() Size {
	s.summed = false
	s.summed = s.BelowZero()

	return s
}

// IsSummed reports whether s is below 0 by a calculation, which its text has to say.
func (s Size) IsSummed() bool { return s.summed }

// Scripted is s as a script's typed OM sets it, past the check a text gets: below 0,
// a property that takes nothing there holds it to 0 as it holds a calculation, but
// for a corner radius, which Chrome keeps as set and draws as 0.
func (s Size) Scripted() Size {
	s = s.Summed()
	s.scripted = s.summed

	return s
}

// IsScripted reports whether s is below 0 by a script's typed OM.
func (s Size) IsScripted() bool { return s.scripted }

// BelowZero reports whether s is written as one length or percentage below 0. A
// calculation may come to one on an element, and is held to 0 there, as CSS does.
func (s Size) BelowZero() bool {
	if s.maths != nil || s.summed {
		return false
	}

	below := false
	for _, part := range []float64{s.px, s.em, s.rem, s.pct} {
		switch {
		case part > 0:
			return false
		case part < 0 && below:
			return false
		case part < 0:
			below = true
		}
	}

	return below
}

// adds reports whether s has a value to add. A flex value has one that Dim.Add refuses.
func (s Size) adds() bool { return s.sized == nil && s.kind == computed.Fixed }

// Keyword reports whether it is written as a sizing keyword.
func (s Size) Keyword() bool {
	return s.sized == nil && s.kind != computed.Fixed
}

// CalcSize is calc-size(): its basis, and its calculation on the size the basis
// gives.
type CalcSize struct {
	parts CalcSizeParts
}

// CalcSizeParts are what a CalcSize is made of.
type CalcSizeParts struct {
	// Any is a basis of any: the calculation's rest alone.
	Any   bool
	Basis Size
	// Zero and One are the calculation with size 0 and size 1px, when it is a
	// line through size.
	Zero, One Size
	// Bends is a calculation that is no line through size, kept whole in Kept,
	// size the anchor-size() layout answers with the basis's size.
	Bends bool
	Kept  Size
}

// Any reports a basis of any.
func (c *CalcSize) Any() bool { return c.parts.Any }

// Basis is the size its calculation works on.
func (c *CalcSize) Basis() Size { return c.parts.Basis }

// Line is its calculation at size 0 and at size 1px, which say it whole unless
// it is Bent.
func (c *CalcSize) Line() (Size, Size) { return c.parts.Zero, c.parts.One }

// Bent is its calculation kept whole, true when it is no line through size.
func (c *CalcSize) Bent() (Size, bool) { return c.parts.Kept, c.parts.Bends }
