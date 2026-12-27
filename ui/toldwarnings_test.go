package ui_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/errlog"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// printed is what a program showing d for three frames writes on its error output.
func printed(t *testing.T, d *ui.Document) string {
	t.Helper()
	read, write, err := os.Pipe()
	require.NoError(t, err)
	was := os.Stderr
	os.Stderr = write
	defer func() { os.Stderr = was }()

	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	stop := errlog.To(filepath.Join(t.TempDir(), "errors.log"))
	ember.New().AddEntities(win).RunFrames(3)
	stop()

	require.NoError(t, write.Close())
	said, err := io.ReadAll(read)
	require.NoError(t, err)

	return string(said)
}

func TestAProgramSaysOnceWhatItsDocumentGotWrong(t *testing.T) {
	said := printed(t, usual.Document(css.CSS(".card { colr: red }")))

	assert.Equal(t, 1, strings.Count(said, "colr"), said)
}

func TestADocumentOfNoLookSaysWhatToGiveIt(t *testing.T) {
	said := printed(t, ui.NewDocument())

	assert.Contains(t, said, "ui.Defaults(html.Defaults(), kit.Base(), html.Controls())")
}

func TestAPageOfABrowserKeepsItsWarningsToItself(t *testing.T) {
	said := printed(t, usual.Document(ui.BrowserSheets(), css.CSS(".card { colr: red }")))

	assert.Empty(t, said)
}

func TestTheWarningsPastTheFirstTwentyAreCounted(t *testing.T) {
	var sheet strings.Builder
	for i := range 25 {
		fmt.Fprintf(&sheet, ".card { colr-%d: red }\n", i)
	}

	said := printed(t, usual.Document(css.CSS(sheet.String())))

	assert.Equal(t, 20, strings.Count(said, "colr-"), said)
	assert.Contains(t, said, "ui: more warnings are in doc.Warnings()")
}

func TestAClassWrittenWithItsDotHasAWarning(t *testing.T) {
	for written, right := range map[string]struct {
		asked selector.Selector
		says  string
	}{
		"class": {selector.Class(".card"), `selector.Class("card")`},
		"id":    {selector.ID("#card"), `selector.ID("card")`},
		"tag":   {selector.Tag("<div>"), `selector.Tag("div")`},
	} {
		t.Run(written, func(t *testing.T) {
			rule := style.Rule(right.asked, style.Width(style.Px(10)))

			d := usual.Document(ui.Styles(style.Sheet("mine", rule)))

			require.Len(t, d.Warnings(), 1)
			assert.ErrorContains(t, d.Warnings()[0], right.says)
			assert.ErrorContains(t, d.Warnings()[0], "mine: selector.")
		})
	}
}

func TestShowModalOfWhatIsNoDialogHasAWarning(t *testing.T) {
	d := usual.Document()
	button := html.Button(ui.Text("Save"))
	d.Body().Append(button)

	d.ShowModal(button)

	require.Len(t, d.Warnings(), 1)
	assert.ErrorContains(t, d.Warnings()[0], "ShowModal of a button")
}

func TestShowModalOfADialogOutsideTheDocumentHasAWarning(t *testing.T) {
	d := usual.Document()

	d.ShowModal(html.Dialog())

	require.Len(t, d.Warnings(), 1)
	assert.ErrorContains(t, d.Warnings()[0], "append it first")
}

func TestAStylesheetOfNoFileSystemHasAWarning(t *testing.T) {
	d := usual.Document(css.Stylesheet(nil, "look.css"))

	require.Len(t, d.Warnings(), 1)
	assert.EqualError(t, d.Warnings()[0], "css: look.css: the file system given is nil")
}

func TestAppendOfANilNodeSaysWhichAndWhere(t *testing.T) {
	d := usual.Document()

	assert.PanicsWithValue(t, "ui: Append to a body: node 2 of 2 is nil", func() {
		d.Body().Append(html.Div(), nil)
	})
}
