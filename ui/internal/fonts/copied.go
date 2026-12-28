//go:build !darwin

package fonts

import "os"

// mapFont maps no font of a collection here: false, for copyFont to copy it.
func mapFont(*os.File, uint32, []tableRecord) ([]byte, bool) { return nil, false }
