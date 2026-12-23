package css

import (
	"net/url"
	"path"
	"strings"
)

// Declaration is one property and its value. Name is lowercase, except a
// custom property's, which keeps its case. Value has no surrounding
// whitespace and no !important.
type Declaration struct {
	Name      string
	Value     []Component
	Important bool
	Pos       Pos
	// longhands is a shorthand's expansion, and vals a longhand's value
	// without whitespace, when it has no var().
	longhands map[string][]Component
	vals      []Component
	// text is a custom property's value as a computed value's text, once
	// an element took it as it is written (customText).
	text   string
	texted bool
	// specified is what a described longhand read of vals, once, at parse,
	// behind an interface its entry turns back into its own type; read says
	// it did. Each element then places it without reading again. A keyword
	// of the cascade, a logical declaration and a colour, which the scheme
	// still rewrites per element, are not read here.
	specified any
	read      bool
	// base is where the sheet it came from is, for relative urls; nil
	// for a style attribute's.
	base *origin
	// flow is set on a logical declaration, named as in horizontal
	// left-to-right lines: an element of another writing-mode or of
	// direction rtl gives its value to the physical longhand it stands for.
	flow bool
	// logical is the name a logical declaration was written with.
	logical string
}

func (d Declaration) String() string {
	name := d.Name
	if d.logical != "" {
		name = d.logical
	}
	s := name + ": " + join(d.Value)
	if d.Important {
		s += " !important"
	}
	return s
}

// origin is where a sheet is: its directory in its file system, or the
// address it was fetched from (From).
type origin struct {
	dir  string
	from *url.URL
}

// resolve is the url src of a sheet at o as the Document's images are
// named: as written when it has a scheme (ember:, data:, https:), from
// the sheet's address when it has one, in its directory otherwise.
func (o *origin) resolve(src string) string {
	switch {
	case src == "" || o == nil || strings.Contains(src, ":"):
		return src
	case o.from != nil:
		if at, err := o.from.Parse(src); err == nil {
			return at.String()
		}
		return src
	case o.dir == "":
		return src
	}
	return path.Join(o.dir, src)
}
