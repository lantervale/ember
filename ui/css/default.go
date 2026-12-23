//ember:token-free
package css

import (
	_ "embed"
	"sync"

	"github.com/lantervale/ember/ui/internal/agent"
)

//go:embed images/select-arrow.png
var selectArrow []byte

// DefaultImages are the images Default names, by url: "ember:select-arrow", the select's
// chevron (a 10×6 PNG).
func DefaultImages() map[string][]byte {
	return map[string][]byte{"ember:select-arrow": selectArrow}
}

// Default is the user-agent sheet: what every element looks like before
// the game's sheets. Export writes the same text into every page, so
// Chrome starts from it too.
func Default() string { return defaultText() }

// BrowserDefault follows Default in the user-agent sheet of a Document
// whose sheets are read as a browser's.
func BrowserDefault() string { return browserText() }

//nolint:gochecknoglobals // each text is made once a program
var (
	defaultText = sync.OnceValue(agent.Default)
	browserText = sync.OnceValue(agent.BrowserDefault)
)
