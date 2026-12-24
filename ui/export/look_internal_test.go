package export

import (
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui"
)

var update = flag.Bool("update", false, "write the default look in testdata again") //nolint:gochecknoglobals // a flag

// The default look as a page holds it, byte for byte.
func TestTheExportedLookIsThatOfItsFile(t *testing.T) {
	for file, d := range map[string]*ui.Document{
		"testdata/look-game.css":    ui.NewDocument(),
		"testdata/look-browser.css": ui.NewDocument(ui.BrowserSheets()),
	} {
		t.Run(file, func(t *testing.T) {
			written := agentSheet(d)
			if *update {
				require.NoError(t, os.WriteFile(file, []byte(written), 0o600))
			}

			want, err := os.ReadFile(file)
			require.NoError(t, err)
			assert.Equal(t, string(want), written)
		})
	}
}
