//ember:token-free
package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/agent"
)

// Default is the user-agent sheet as text: what every element looks like before
// the game's sheets. Export writes the same text into every page, so Chrome starts
// from it too.
func Default() string { return agentText(agent.RootFamily(), agent.Default()) }

// BrowserDefault follows Default in the user-agent sheet of a Document whose
// sheets are read as a browser's.
func BrowserDefault() string { return agentText(agent.BrowserDefault()) }

func agentText(runs ...[]agent.Part) string {
	var b strings.Builder
	for _, part := range slices.Concat(runs...) {
		b.WriteString(part.Text)
		for _, r := range part.Rules {
			text, err := RuleText(r)
			if err != nil {
				panic(fmt.Sprint("css: the user-agent sheet: ", err))
			}
			b.WriteString(text + "\n")
		}
	}

	return b.String()
}
