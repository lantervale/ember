// Package css reads the language.
package css

type (
	// Sheet is a stylesheet.
	Sheet struct{ Text string }
	// Origin is where a rule is from.
	Origin int
	// Option says how a text is read.
	Option func(*Sheet)
)

// The origins of a rule.
const (
	Author Origin = iota
	Agent
)

// Parse reads a sheet.
func Parse(text string, opts ...Option) *Sheet {
	sheet := &Sheet{Text: blockOf(text)}
	for _, opt := range opts {
		opt(sheet)
	}

	return sheet
}

// Check stops at a sheet without text.
func Check(sheet *Sheet) {
	if sheet.Text == "" {
		panic("css: no text")
	}
}

func blockOf(text string) string { return text }
