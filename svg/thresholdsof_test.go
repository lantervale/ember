package svg_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// thresholdsOf is the most each picture of dir may differ from Chrome's,
// by file and shot: dir's chrome.txt, recorded on macOS, and over it the
// rows of chrome-<goos>.txt where there is one, for the pictures whose
// difference depends on the system, the text ones, which Chrome draws
// with that system's fonts.
func thresholdsOf(dir, goos string) (map[string]float64, error) {
	out := map[string]float64{}
	for _, name := range []string{"chrome.txt", "chrome-" + goos + ".txt"} {
		if err := readThresholds(filepath.Join(dir, name), out); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// readThresholds adds path's rows to out, a file that is not there adding
// none: "file shot threshold", a # for a comment.
func readThresholds(path string, out map[string]float64) error {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) != 3 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		v, parseErr := strconv.ParseFloat(fields[2], 64)
		if parseErr != nil {
			return fmt.Errorf("%s: %q: %w", path, sc.Text(), parseErr)
		}
		out[fields[0]+" "+fields[1]] = v
	}

	return sc.Err()
}
