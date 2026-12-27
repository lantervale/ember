package ios

import (
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/lantervale/ember/internal/errlog"
)

// logsFolder is where an app keeps its logs: EMBER_CRASH_DIR, as on a desktop, else the
// Application Support folder of the app, which it shares with no other.
func logsFolder() string {
	if folder := os.Getenv("EMBER_CRASH_DIR"); folder != "" {
		return folder
	}

	folder, err := os.UserConfigDir()
	if err != nil {
		return os.TempDir()
	}

	return folder
}

// keepLogs has the errors the engine prints written to errors.log in folder, and what the Go
// runtime says of a crash to crash.log; the crash of a run before is then in crash.last.log.
// stop ends both: an app that iOS ends never calls it, and loses nothing.
func keepLogs(folder string) func() {
	stopErrors := errlog.To(filepath.Join(folder, "errors.log"))

	crash, err := openCrashLog(folder)
	if err != nil {
		return stopErrors
	}

	return func() {
		stopErrors()
		_ = debug.SetCrashOutput(nil, debug.CrashOptions{}) // nil only stops it
		_ = crash.Close()
	}
}

// openCrashLog has the runtime write a crash to crash.log. It is opened before there is one:
// a program that crashes opens no file.
func openCrashLog(folder string) (*os.File, error) {
	err := os.MkdirAll(folder, 0o750)
	if err != nil {
		return nil, err
	}

	path := filepath.Join(folder, "crash.log")
	last, err := os.Stat(path)
	if err == nil && last.Size() > 0 {
		_ = os.Rename(path, filepath.Join(folder, "crash.last.log")) // best effort: a log to read later
	}

	crash, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	err = debug.SetCrashOutput(crash, debug.CrashOptions{})
	if err != nil {
		_ = crash.Close()
		return nil, err
	}

	return crash, nil
}
