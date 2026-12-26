package css

import "github.com/lantervale/ember/ui/css"

type (
	// Sheet is a stylesheet.
	Sheet = css.Sheet
	// Option says how a text is read.
	Option = css.Option
)

// Parse reads a sheet.
func Parse(text string, opts ...Option) *Sheet {
	return css.Parse(text, opts...)
}

// Check stops at a sheet without text.
func Check(sheet *Sheet) { css.Check(sheet) }
