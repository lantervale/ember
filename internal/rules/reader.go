package rules

// Reading is how the text of a stylesheet is read.
type Reading struct {
	// From is the address the text came from, what a url() in it is resolved
	// from; "" for none.
	From string
	// Browser has it read as a browser reads a page's.
	Browser bool
	// Beside are the rules of the sheet the text is put in, each a sheet of its own: what they say of
	// a text's names, as @namespace does, holds in it. None for a sheet's whole text.
	Beside []*Sheet
}

// Reader reads the stylesheets a Document is given as text, and writes their rules
// back.
type Reader interface {
	// Sheet reads a whole text; name labels its warnings.
	Sheet(name, text string, how Reading) (*Sheet, []Warning)
	// Rules reads a text into one sheet a top-level rule.
	Rules(name, text string, how Reading) ([]*Sheet, []Warning)
	// Refused is whether a sheet of Rules holds a rule a browser refuses whole.
	Refused(rule *Sheet) bool
	// Written is a sheet of Rules as CSSOM writes its rule.
	Written(rule *Sheet) string
	// Joined is parts as one sheet, applying under the media query list media.
	Joined(name, media string, parts []*Sheet) (*Sheet, []Warning)
	// Imported are the addresses the imports of s name, in order.
	Imported(s *Sheet) []string
	// WithImports is s with sheets in the places of its imports, nil for one that
	// has not come.
	WithImports(s *Sheet, sheets []*Sheet) *Sheet
	// Decoded is the text of a sheet's bytes and the encoding it was read in,
	// environment being the one to fall back to.
	Decoded(data []byte, environment string) (text, encoding string)
}

// PlugReader sets what reads stylesheets; nil puts back a program without text. The
// language calls it once, at its init.
func PlugReader(r Reader) {
	if r == nil {
		r = noReader{}
	}
	reader = r
}

// CurrentReader is the reader plugged in.
func CurrentReader() Reader {
	return reader
}

//nolint:gochecknoglobals // the one language of a process, set at init
var reader Reader = noReader{}

// noReader is a program without a stylesheet language: every text is an empty sheet.
type noReader struct{}

func (noReader) Sheet(string, string, Reading) (*Sheet, []Warning) {
	return &Sheet{}, nil
}

func (noReader) Rules(string, string, Reading) ([]*Sheet, []Warning) {
	return nil, nil
}

func (noReader) Refused(*Sheet) bool {
	return true
}

func (noReader) Written(*Sheet) string {
	return ""
}

// Joined is parts of a sheet written in Go (Split) as one again: no other has any here,
// nor a media query list.
func (noReader) Joined(name, _ string, parts []*Sheet) (*Sheet, []Warning) {
	joined := &Sheet{Name: name}
	for _, part := range parts {
		joined.Media = part.Media
		joined.Rules = append(joined.Rules, part.Rules...)
	}

	return joined, nil
}

func (noReader) Imported(*Sheet) []string {
	return nil
}

func (noReader) WithImports(s *Sheet, _ []*Sheet) *Sheet {
	return s
}

func (noReader) Decoded(data []byte, _ string) (string, string) {
	return string(data), ""
}
