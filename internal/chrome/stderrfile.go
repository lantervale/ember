//go:build chrome

package chrome

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// stderrDirEnv names a folder that gets a whole copy of what each Chrome
// prints on its standard error, chrome-<time>.log, beside the two ends the
// launcher keeps in memory: a job keeps the folder as an artifact when a
// page's fate is in Chrome's own log (#1324).
const stderrDirEnv = "EMBER_CHROME_STDERR_DIR"

// stderrSink is where a Chrome's standard error goes: the kept ends, and
// the whole of it to a file in stderrDirEnv's folder when one is named.
func (b *Browser) stderrSink() io.Writer {
	dir := os.Getenv(stderrDirEnv)
	if dir == "" {
		return &b.said
	}
	name := fmt.Sprintf("chrome-%s.log", time.Now().UTC().Format("150405.000000"))
	//nolint:gosec // the folder the developer names in EMBER_CHROME_STDERR_DIR, as EMBER_CHROME
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return &b.said
	}
	b.stderrFile = f

	return io.MultiWriter(&b.said, f)
}

// closeStderrFile ends the copy, once the browser and its helpers are gone.
func (b *Browser) closeStderrFile() {
	if b.stderrFile == nil {
		return
	}
	_ = b.stderrFile.Close()
	b.stderrFile = nil
}
