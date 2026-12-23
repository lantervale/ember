package css

import "github.com/lantervale/ember/ui/css"

type (
	// Sheet is a stylesheet as Parse reads it.
	Sheet = css.Sheet
	// Warning is what a stylesheet gets wrong, with its place.
	Warning = css.Warning //nolint:errname // the name it has in ui/css
	// ParseOption says how a text is read.
	ParseOption = css.ParseOption
	// Declaration is one property and its value.
	Declaration = css.Declaration
	// Longhand is one longhand of a declaration, with its value.
	Longhand = css.Longhand
	// Selector is one complex selector.
	Selector = css.Selector
	// Media is what media queries are answered for.
	Media = css.Media
	// MediaQueries is a media query list.
	MediaQueries = css.MediaQueries
)

// Browser reads a text as a browser reads a page's.
func Browser() ParseOption {
	return css.Browser()
}

// Parse reads a stylesheet; name labels its warnings.
func Parse(name, text string, opts ...ParseOption) (*Sheet, []Warning) {
	return css.Parse(name, text, opts...)
}

// ParseInline reads the declarations of a style attribute.
func ParseInline(text string, opts ...ParseOption) ([]Declaration, []Warning) {
	return css.ParseInline(text, opts...)
}

// ParseSelectors reads a selector list.
func ParseSelectors(text string) ([]Selector, error) {
	return css.ParseSelectors(text)
}

// ParseMediaQueries reads a media query list.
func ParseMediaQueries(text string) MediaQueries {
	return css.ParseMediaQueries(text)
}

// LonghandsOf are the longhands of a shorthand.
func LonghandsOf(property string) []string {
	return css.LonghandsOf(property)
}

// ShorthandOf is the value of a shorthand whose longhands have values.
func ShorthandOf(property string, values []string) string {
	return css.ShorthandOf(property, values)
}

// DeclaredLonghands are the longhands d gives, each with its value.
func DeclaredLonghands(d Declaration) []Longhand {
	return css.DeclaredLonghands(d)
}

// SpecifiedOf is the value of d as CSSOM writes it.
func SpecifiedOf(d Declaration) string {
	return css.SpecifiedOf(d)
}
