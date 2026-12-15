//go:build !darwin && !linux

package fonts

import "os"

// mapFile is the file at path read whole, where light maps no file.
func mapFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
