//ember:token-free
package css

import (
	"sync"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
)

// Default is the user-agent sheet: what every element looks like before
// the game's sheets. Export writes the same text into every page, so
// Chrome starts from it too.
func Default() string { return defaultText() }

// BrowserDefault follows Default in the user-agent sheet of a Document
// whose sheets are read as a browser's.
func BrowserDefault() string { return browserText() }

// defaultHints are the attributes that style their element in every Document.
func defaultHints() []rules.Hint { return agent.Hints() }

//nolint:gochecknoglobals // each text is made once a program
var (
	defaultText = sync.OnceValue(agent.Default)
	browserText = sync.OnceValue(agent.BrowserDefault)
)
