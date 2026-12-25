package export

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

var update = flag.Bool("update", false, "write the default look in testdata again") //nolint:gochecknoglobals // a flag

// The default look as a page holds it, byte for byte.
func TestTheExportedLookIsThatOfItsFile(t *testing.T) {
	for file, d := range map[string]*ui.Document{
		"testdata/look-game.css":    ui.NewDocument(),
		"testdata/look-browser.css": ui.NewDocument(ui.BrowserSheets()),
	} {
		t.Run(file, func(t *testing.T) {
			written, err := agentSheet(d)
			require.NoError(t, err)
			if *update {
				require.NoError(t, os.WriteFile(file, []byte(written), 0o600))
			}

			want, err := os.ReadFile(file)
			require.NoError(t, err)
			assert.Equal(t, string(want), written)
		})
	}
}

// A page of a Document given its sets holds the rules of the one given none.
func TestTheExportedLookOfGivenSetsHoldsTheSameRules(t *testing.T) {
	three := ui.Defaults(html.Defaults(), kit.Base(), html.Controls())
	for name, options := range map[string][]ui.DocumentOption{
		"a game's": nil,
		"a page's": {ui.BrowserSheets()},
	} {
		t.Run(name, func(t *testing.T) {
			none, err := agentSheet(ui.NewDocument(options...))
			require.NoError(t, err)
			given, err := agentSheet(ui.NewDocument(append(options, three)...))
			require.NoError(t, err)

			assert.ElementsMatch(t, rulesBesideTheBase(none), rulesBesideTheBase(given))
		})
	}
}

// rulesBesideTheBase are the rules of sheet but the one of a control's edges, which the
// kit writes with a shorthand.
func rulesBesideTheBase(sheet string) []string {
	return slices.DeleteFunc(strings.Split(sheet, "\n"), func(line string) bool {
		return strings.HasPrefix(line, "button, input, select, textarea { margin-top: 0px;")
	})
}
