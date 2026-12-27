//go:build !darwin && !linux

package fonts

import "os"

// fileBytes is the file at path read whole, where ember maps no file.
func fileBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}
