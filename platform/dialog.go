package platform

import (
	"slices"
	"strings"
)

// FileDialog is the system's dialog for a file to open or a place to save
// one. The program makes one, asks it over a window with Window.Ask, and
// reads the answer in a DialogAnswered event as a later frame begins: the
// dialog never holds the program's frames.
type FileDialog struct {
	saving   bool
	opts     dialogOptions
	window   *Window
	answered bool
	paths    []string
}

type dialogOptions struct {
	fileTypes     []string
	multiple      bool
	folders       bool
	suggestedName string
	startIn       string
}

// DialogOption sets up a FileDialog.
type DialogOption func(*dialogOptions)

// FileTypes limits the files the user can choose to those with one of
// these extensions, given with or without their dot, in any case. Without
// it, any file.
func FileTypes(extensions ...string) DialogOption {
	return func(o *dialogOptions) {
		for _, ext := range extensions {
			bare := strings.TrimPrefix(ext, ".")
			o.fileTypes = append(o.fileTypes, strings.ToLower(bare))
		}
	}
}

// Multiple lets the user choose several files in an Open dialog.
func Multiple() DialogOption { return func(o *dialogOptions) { o.multiple = true } }

// Folders has an Open dialog choose folders instead of files.
func Folders() DialogOption { return func(o *dialogOptions) { o.folders = true } }

// SuggestedName is the name a Save dialog offers, which the user can
// change.
func SuggestedName(name string) DialogOption {
	return func(o *dialogOptions) { o.suggestedName = name }
}

// StartIn is the folder the dialog opens in. Without it, the system
// chooses, often the last folder the user went to.
func StartIn(dir string) DialogOption { return func(o *dialogOptions) { o.startIn = dir } }

// NewOpenDialog returns a dialog for files, or folders, to open.
func NewOpenDialog(opts ...DialogOption) *FileDialog {
	d := &FileDialog{}
	for _, opt := range opts {
		opt(&d.opts)
	}
	return d
}

// NewSaveDialog returns a dialog for the place to save a file.
func NewSaveDialog(opts ...DialogOption) *FileDialog {
	d := NewOpenDialog(opts...)
	d.saving = true
	return d
}

// Saving reports whether the dialog asks where to save a file, rather
// than what to open.
func (d *FileDialog) Saving() bool { return d.saving }

func (d *FileDialog) FileTypes() []string   { return d.opts.fileTypes }
func (d *FileDialog) Multiple() bool        { return d.opts.multiple }
func (d *FileDialog) Folders() bool         { return d.opts.folders }
func (d *FileDialog) SuggestedName() string { return d.opts.suggestedName }
func (d *FileDialog) StartIn() string       { return d.opts.startIn }

// Window is the window the dialog was asked over, nil before it is.
func (d *FileDialog) Window() *Window { return d.window }

// Answered reports whether the user has answered the dialog, choosing or
// cancelling.
func (d *FileDialog) Answered() bool { return d.answered }

// Paths is what the user chose: the files or folders to open, or the one
// path to save to. Empty when they cancelled, or before they answered.
func (d *FileDialog) Paths() []string { return d.paths }

// Answer records the user's answer, no path for a cancel. Called by
// platform implementations, and by tests in the user's place. The first
// answer stands.
func (d *FileDialog) Answer(paths ...string) {
	if d.answered {
		return
	}
	d.answered = true
	d.paths = paths
}

// DialogShower is a backend that shows the system's file dialogs.
type DialogShower interface {
	// ShowFileDialog shows d over the backend's window and answers it
	// once the user has, without waiting for them.
	ShowFileDialog(d *FileDialog)
}

// DialogAnswered is emitted, as a frame begins, for a dialog the user has
// answered since the last frame: Paths is what they chose, empty when
// they cancelled.
type DialogAnswered struct {
	Window *Window
	Dialog *FileDialog
	Paths  []string
}

// Ask shows d over the window. The answer comes as a DialogAnswered event.
// Where the system has no dialog ember can show, d is answered with no
// path at once. Without a backend, as in a test, d waits for Answer.
func (w *Window) Ask(d *FileDialog) {
	d.window = w
	w.dialogs = append(w.dialogs, d)
	if w.backend == nil {
		return
	}
	shower, ok := w.backend.(DialogShower)
	if !ok {
		d.Answer()
		return
	}
	shower.ShowFileDialog(d)
}

// TakeAnswered returns and forgets the dialogs asked over the window that
// have been answered, in the order they were asked. Called by the World's
// windows.
func (w *Window) TakeAnswered() []*FileDialog {
	var answered []*FileDialog
	for _, d := range w.dialogs {
		if d.answered {
			answered = append(answered, d)
		}
	}
	w.dialogs = slices.DeleteFunc(w.dialogs, (*FileDialog).Answered)
	return answered
}
