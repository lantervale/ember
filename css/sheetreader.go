//ember:token-free
package css

import "github.com/lantervale/ember/internal/rules"

// sheetReader reads the stylesheets a Document is given as text.
type sheetReader struct{}

//nolint:gochecknoinits // the language plugs itself into the engine once
func init() {
	rules.PlugReader(sheetReader{})
}

func (sheetReader) Sheet(name, text string, how rules.Reading) (*Sheet, []Warning) {
	return Parse(name, text, optionsOf(how)...)
}

func (sheetReader) Rules(name, text string, how rules.Reading) ([]*Sheet, []Warning) {
	return ParseRules(name, text, optionsOf(how)...)
}

func (sheetReader) Refused(rule *Sheet) bool {
	return Refused(rule)
}

func (sheetReader) Written(rule *Sheet) string {
	return RuleWritten(rule)
}

func (sheetReader) Joined(name, media string, parts []*Sheet) (*Sheet, []Warning) {
	return Join(name, media, parts)
}

func (sheetReader) Imported(s *Sheet) []string {
	imports := Imports(s)
	if len(imports) == 0 {
		return nil
	}

	addresses := make([]string, len(imports))
	for i, one := range imports {
		addresses[i] = one.URL
	}

	return addresses
}

func (sheetReader) WithImports(s *Sheet, sheets []*Sheet) *Sheet {
	return WithImports(s, sheets)
}

func (sheetReader) Decoded(data []byte, environment string) (string, string) {
	return Decode(data, environment)
}

// optionsOf are the options that read a text as how says.
func optionsOf(how rules.Reading) []ParseOption {
	var opts []ParseOption
	if how.From != "" {
		opts = append(opts, From(how.From))
	}
	if how.Browser {
		opts = append(opts, Browser())
	}
	if len(how.Beside) > 0 {
		opts = append(opts, besides(how.Beside))
	}

	return opts
}
