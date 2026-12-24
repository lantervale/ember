package values

// ColourKind is how a colour longhand's value is written.
type ColourKind uint8

const (
	// ColourPlain is a colour that needs nothing of the element, in Plain.
	ColourPlain ColourKind = iota
	// ColourWritten is a colour that waits for the element, in Expr.
	ColourWritten
	// ColourCurrent is currentcolor.
	ColourCurrent
	// ColourAuto is auto, of accent-color and caret-color.
	ColourAuto
)

// ColourValue is a colour longhand's specified value: a colour read with
// nothing of the element, as it is when it needs nothing of the element,
// else as the tree that waits for it, currentcolor, or auto. The zero
// value is a plain colour of no channels. It is the one type at the seam
// between the language and a value given from Go, as Size is for a
// length.
type ColourValue struct {
	Kind  ColourKind
	Plain Colour
	// Name is the CSS name a plain colour was given by, "" for none.
	Name string
	Expr Expr
	// Modern marks a colour written in a form that computes in its own
	// space (a colour function of another space, color(), a mix, a
	// relative colour), where a legacy one, a name, a hex, rgb(), hsl() or
	// hwb(), computes in hexadecimal: the text writers tell them apart.
	Modern bool
}
