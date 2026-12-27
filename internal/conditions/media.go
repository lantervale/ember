// Package conditions holds what a rule's conditions ask of the medium and of
// the containers round an element, and answers them. It knows no text: css
// reads a condition's text into these types, ui/media names them.
package conditions

// Media is what @media rules are answered for: the viewport's size in
// CSS pixels and the device pixels per CSS pixel, 1 when 0, what the
// user prefers and points with, and the initial font. It is a colour
// screen.
type Media struct {
	Width, Height float32
	// ScreenWidth and ScreenHeight answer the device-* features: the
	// viewport of the outermost Document, for one in an iframe; the
	// viewport's own when 0.
	ScreenWidth, ScreenHeight float32
	Resolution                float32
	// ReducedMotion answers prefers-reduced-motion: reduce, Dark
	// prefers-color-scheme: dark, and ForcedColors forced-colors: active.
	ReducedMotion bool
	Dark          bool
	ForcedColors  bool
	// Contrast is the word prefers-contrast answers, more, less or
	// custom; "" for no-preference.
	Contrast string
	// Touch is a pointer that is a finger on the screen: pointer is
	// coarse and hover none. Else it is a mouse, fine and hovering, which
	// any-pointer and any-hover find, any-pointer a coarse one beside it
	// under Touch. TouchOnly is a finger and no mouse at all: any-pointer
	// finds only the coarse one, and any-hover none.
	Touch, TouchOnly bool
	// Font is what the font units of a media query's lengths (ex, ch,
	// cap, ic, lh and their root ones) stand for: the initial font's, at
	// 16 pixels; zero for CSS's fallbacks.
	Font FontUnits
	// Inactive is the Document's window not being the active one, which
	// no media feature asks: ::selection:window-inactive holds then.
	Inactive bool
}

func (m Media) dppx() float64 {
	if m.Resolution <= 0 {
		return 1
	}

	return float64(m.Resolution)
}

// screen is m with the screen as its viewport.
func (m Media) screen() Media {
	if m.ScreenWidth > 0 && m.ScreenHeight > 0 {
		m.Width, m.Height = m.ScreenWidth, m.ScreenHeight
	}

	return m
}

func (m Media) reduced() bool { return m.ReducedMotion }
func (m Media) dark() bool    { return m.Dark }
func (m Media) touch() bool   { return m.Touch || m.TouchOnly }
func (m Media) mouse() bool   { return !m.TouchOnly }
func (m Media) forced() bool  { return m.ForcedColors }

func (m Media) contrast() string {
	if m.Contrast == "" {
		return noPreference
	}

	return m.Contrast
}
