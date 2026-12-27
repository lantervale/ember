package conditions

import "math"

// Kind is what a feature is compared with: a number of some kind, or one of
// its words.
type Kind uint8

const (
	Length Kind = iota
	Ratio
	Density
	Integer
	Word
)

// Feature is something a condition asks of the medium or of a container: a
// number of its kind, or one of its words, none of them the one that means
// off.
type Feature struct {
	kind Kind
	// axes are those a container must be sized on to answer.
	axes  Axes
	of    func(m Media) float64
	word  func(m Media) string
	words []string
	off   string
	// also is a word that holds beside word's, nil for none: an any-
	// feature's second device.
	also func(m Media) string
}

// Kind is what f is compared with.
func (f *Feature) Kind() Kind { return f.kind }

// Words are those f can be asked for, none for a number.
func (f *Feature) Words() []string { return f.words }

const (
	none         = "none"
	noPreference = "no-preference"
	portrait     = "portrait"
	landscape    = "landscape"
	light        = "light"
	dark         = "dark"
	reduce       = "reduce"
	active       = "active"
	hovers       = "hover"
	coarse       = "coarse"
	fine         = "fine"
)

// The features ui answers.
//
//nolint:gochecknoglobals // read-only values
var (
	Width       = &Feature{kind: Length, axes: InlineAxis, of: width}
	Height      = &Feature{kind: Length, axes: BlockAxis, of: height}
	AspectRatio = &Feature{kind: Ratio, axes: bothAxes, of: aspectRatio}

	DeviceWidth       = &Feature{kind: Length, of: ofScreen(width)}
	DeviceHeight      = &Feature{kind: Length, of: ofScreen(height)}
	DeviceAspectRatio = &Feature{kind: Ratio, of: ofScreen(aspectRatio)}

	Resolution = &Feature{kind: Density, of: Media.dppx}
	ColorBits  = &Feature{kind: Integer, of: fixed(8)}
	Monochrome = &Feature{kind: Integer, of: fixed(0)}
	Grid       = &Feature{kind: Integer, of: fixed(0)}

	Orientation = &Feature{
		kind:  Word,
		axes:  bothAxes,
		words: []string{portrait, landscape},
		word:  wordIf(upright, portrait, landscape),
	}
	ColorScheme = &Feature{
		kind:  Word,
		words: []string{light, dark},
		word:  wordIf(Media.dark, dark, light),
	}
	ReducedMotion = &Feature{
		kind:  Word,
		words: []string{noPreference, reduce},
		word:  wordIf(Media.reduced, reduce, noPreference),
		off:   noPreference,
	}
	Contrast = &Feature{
		kind:  Word,
		words: []string{noPreference, "more", "less", "custom"},
		word:  Media.contrast,
		off:   noPreference,
	}
	ForcedColors = &Feature{
		kind:  Word,
		words: []string{none, active},
		word:  wordIf(Media.forced, active, none),
		off:   none,
	}
	Hover = &Feature{
		kind:  Word,
		words: []string{none, hovers},
		word:  wordIf(Media.touch, none, hovers),
		off:   none,
	}
	AnyHover = &Feature{
		kind:  Word,
		words: []string{none, hovers},
		word:  wordIf(Media.mouse, hovers, none),
		off:   none,
	}
	Pointer = &Feature{
		kind:  Word,
		words: []string{none, coarse, fine},
		word:  wordIf(Media.touch, coarse, fine),
		off:   none,
	}
	AnyPointer = &Feature{
		kind:  Word,
		words: []string{none, coarse, fine},
		word:  wordIf(Media.mouse, fine, ""),
		also:  wordIf(Media.touch, coarse, ""),
		off:   none,
	}
)

func width(m Media) float64  { return float64(m.Width) }
func height(m Media) float64 { return float64(m.Height) }
func upright(m Media) bool   { return m.Height >= m.Width }

func aspectRatio(m Media) float64 {
	if m.Height <= 0 {
		return math.Inf(1)
	}

	return float64(m.Width) / float64(m.Height)
}

// ofScreen is what size answers with the screen as the viewport.
func ofScreen(size func(Media) float64) func(Media) float64 {
	return func(m Media) float64 { return size(m.screen()) }
}

func fixed(n float64) func(Media) float64 {
	return func(Media) float64 { return n }
}

// wordIf is a feature's word: then where on holds for m, else otherwise.
func wordIf(on func(Media) bool, then, otherwise string) func(Media) string {
	return func(m Media) string {
		if on(m) {
			return then
		}

		return otherwise
	}
}
