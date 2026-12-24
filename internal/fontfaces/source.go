package fontfaces

import (
	"path"
	"strings"
)

// Readable are the sources ui may read, in the order written.
func Readable(sources []Source) []Source {
	var readable []Source
	for _, s := range sources {
		if Reads(s) {
			readable = append(readable, s)
		}
	}

	return readable
}

// Reads reports whether ui reads the source: by its format() when it
// gives one (TrueType, OpenType, WOFF and WOFF2, a variable font drawn
// as its default instance), else by its file's extension, one that says
// nothing being read to see. A tech() of SVG glyphs is not read, as
// Chrome draws none, those of the other colour glyphs are, and a local()
// is.
func Reads(s Source) bool {
	for _, tech := range s.Tech {
		if strings.HasPrefix(strings.ToLower(tech), "color-") && !ColourTech(tech) || tech == "incremental" {
			return false
		}
	}
	if s.Local != "" {
		return true
	}
	if s.Format != "" {
		switch strings.TrimSuffix(s.Format, "-variations") {
		case "truetype", "opentype", "woff", "woff2":
			return true
		}
		return false
	}
	if strings.HasPrefix(s.URL, "data:") {
		return true
	}
	file := s.URL
	if i := strings.IndexAny(file, "?#"); i >= 0 {
		file = file[:i]
	}
	switch strings.ToLower(path.Ext(file)) {
	case ".eot", ".svg", ".svgz":
		return false
	}
	return true
}

// ColourTech reports whether ui draws a font of the colour technology
// tech (color-COLRv0…), as Chrome does: all of them but SVG's.
func ColourTech(tech string) bool {
	switch strings.ToLower(tech) {
	case "color-colrv0", "color-colrv1", "color-sbix", "color-cbdt":
		return true
	}
	return false
}
