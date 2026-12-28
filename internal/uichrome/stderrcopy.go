//go:build chrome

package uichrome

import (
	"bytes"
	"io"

	browser "github.com/lantervale/ember/internal/chrome"
)

// stderrCopy is where a one-shot Chrome's standard error goes: words,
// which the run reads its fate from, and, when EMBER_CHROME_STDERR_DIR
// names a folder, a whole copy in a file there, as the browser keeps
// (browser.StderrFile), for a job to keep when a page's fate is in
// Chrome's own log (#1318). The function returned closes the copy.
func stderrCopy(words *bytes.Buffer) (io.Writer, func()) {
	f := browser.StderrFile()
	if f == nil {
		return words, func() {}
	}

	closeCopy := func() {
		_ = f.Close()
	}

	return io.MultiWriter(words, f), closeCopy
}
