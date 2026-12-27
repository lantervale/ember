package ios

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lantervale/ember/internal/errlog"
)

func TestAnErrorIsKeptInTheAppsFolder(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "Application Support")

	stop := keepLogs(folder)
	errlog.Print("no such picture")
	stop()

	if kept := read(t, folder, "errors.log"); kept != "no such picture\n" {
		t.Fatalf("errors.log holds %q", kept)
	}
}

func TestTheLastCrashOutlivesTheNextRun(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "crash.log", "panic: it broke")

	keepLogs(folder)()
	keepLogs(folder)()

	if kept := read(t, folder, "crash.last.log"); kept != "panic: it broke" {
		t.Fatalf("crash.last.log holds %q", kept)
	}
	if now := read(t, folder, "crash.log"); now != "" {
		t.Fatalf("crash.log holds %q, and nothing crashed", now)
	}
}

func TestAnAppWithNoFolderToWriteInRunsWithoutLogs(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "file", "")

	stop := keepLogs(filepath.Join(folder, "file", "logs"))

	stop()
}

func read(t *testing.T, folder, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(folder, name))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func write(t *testing.T, folder, name, text string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWhoStartsTheAppChoosesWhereItsLogsGo(t *testing.T) {
	chosen := t.TempDir()
	t.Setenv("EMBER_CRASH_DIR", chosen)

	if folder := logsFolder(); folder != chosen {
		t.Fatalf("the logs go in %s, want %s", folder, chosen)
	}
}
