package export

import (
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

var update = flag.Bool("update", false, "write the default look in testdata again") //nolint:gochecknoglobals // a flag

// The default look as a page holds it, byte for byte.
func TestTheExportedLookIsThatOfItsFile(t *testing.T) {
	for file, d := range map[string]*ui.Document{
		"testdata/look-game.css":    usual.Document(),
		"testdata/look-browser.css": usual.Document(ui.BrowserSheets()),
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

// A rule's own condition is written round it once, inside the medium of its run.
func TestAnExportedRuleKeepsItsMediaCondition(t *testing.T) {
	forced := conditions.Is(conditions.ForcedColors, "active")
	side := style.Rule(selector.Class("side"), style.Opacity(0))
	set := rules.NewSet(rules.Set{
		Name: "set",
		Runs: []rules.Run{
			{Rules: []rules.Rule{side, side.When(media.MaxWidth(880))}},
			{
				Media: conditions.NewList("(forced-colors: active)", conditions.NewQuery(&forced)),
				Rules: []rules.Rule{side.When(media.Dark()), side},
			},
		},
	})
	doc := ui.NewDocument(ui.Defaults(set))

	written, err := lookText(runsOf(doc.DefaultSheets()[0]))

	require.NoError(t, err)
	assert.Equal(t, `.side { opacity: 0; }
@media (max-width: 880px) { .side { opacity: 0; } }
@media (forced-colors: active) {
@media (prefers-color-scheme: dark) { .side { opacity: 0; } }
.side { opacity: 0; }
}
`, written)
}
