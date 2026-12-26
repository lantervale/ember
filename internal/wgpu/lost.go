package wgpu

// lostNote is what a read-back's error adds when the device was lost: the
// browser's or the driver's reason and message, "" while the device lives.
func lostNote(lost string) string {
	if lost == "" {
		return ""
	}

	return "; the device was lost: " + lost
}
