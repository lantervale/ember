//go:build chrome

package chrome

import (
	"fmt"
	"io"
	"os"
	"time"
)

// stderrDirEnv names a folder that gets a whole copy of what each Chrome
// prints on its standard error, chrome-<time>-<random>.log, beside the two ends the
// launcher keeps in memory: a job keeps the folder as an artifact when a
// page's fate is in Chrome's own log (#1324).
const stderrDirEnv = "EMBER_CHROME_STDERR_DIR"

// StderrFile is a new file for the whole of one Chrome's standard error
// in the folder EMBER_CHROME_STDERR_DIR names, chrome-<time>-<random>.log
// (two Chromes started in one clock tick get two files), nil when no
// folder is named or the file cannot be made: the one-shot Chromes of
// uichrome keep theirs there too, as the browser does.
func StderrFile() *os.File {
	dir := os.Getenv(stderrDirEnv)
	if dir == "" {
		return nil
	}
	pattern := fmt.Sprintf("chrome-%s-*.log", time.Now().UTC().Format("150405.000000"))
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return nil
	}

	return f
}

// stderrSink is where a Chrome's standard error goes: the kept ends, and
// the whole of it to a file in stderrDirEnv's folder when one is named.
func (b *Browser) stderrSink() io.Writer {
	f := StderrFile()
	if f == nil {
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
