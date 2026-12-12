package platform

// FilesOpened is emitted, as a frame begins, when the system hands the
// program files to open: a double click on one in the Finder, files
// dropped on its Dock icon, or those it was started with, which come with
// its first frame. Paths are every file handed over since the last frame.
// macOS only for now, and only for a program bundled as an app whose
// Info.plist declares the files it opens.
type FilesOpened struct {
	Paths []string
}

// LinkOpened is emitted, as a frame begins, for each link the system
// hands the program to open, such as one clicked in another program,
// before or after the program started. macOS only for now, and only for a
// program bundled as an app whose Info.plist declares the link's scheme.
type LinkOpened struct {
	URL string
}
