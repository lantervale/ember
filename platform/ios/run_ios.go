package ios

/*
#cgo LDFLAGS: -framework UIKit -framework QuartzCore -framework CoreGraphics -framework Foundation
#include <stdint.h>
#include "view_ios.h"
*/
import "C"

import (
	"errors"
	"image/png"
	"os"
	"runtime"
	"slices"
	"strconv"
	"time"
	"unsafe"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/audiodevice"
	"github.com/lantervale/ember/internal/errlog"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/sysprefs"
	"github.com/lantervale/ember/internal/wgpu"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

//nolint:gochecknoinits // UIKit must run on the main OS thread, locked before main runs
func init() { runtime.LockOSThread() }

// Plugin makes the app's screen the World's runner.
type Plugin struct{}

func (Plugin) Build(w *world.World) {
	r := &runner{world: w, sound: audiodevice.New()}
	w.AddView(r.sound)
	w.AddView(&r.preferences)
	w.SetRunner(func(*world.World) error { return r.run() })
}

type runner struct {
	world   *world.World
	sound   *audiodevice.Output
	window  *platform.Window
	fingers *fingers
	typing  *typing
	demand  *demand
	// preferences are the World's, kept as system has them.
	preferences world.Group[platform.Preferred]
	system      sysprefs.System
	// writing is whether the screen's keyboard shows, for a text field with the caret.
	writing bool
	shot    shot

	device  *wgpu.Device
	shared  *wgpu.Shared
	surface *wgpu.Surface
	format  wgpu.TextureFormat

	size, pixels geom.Vec2
	configured   geom.Vec2
	focused      bool
	// resting is whether the screen's refreshes are stopped, for want of a frame to run.
	resting bool

	frames int
	last   time.Time
}

// shot is the picture a capture takes: where it goes, and of which frame.
type shot struct {
	path  string
	frame int
}

// app is the runner UIKit calls: a process has one app and one main thread.
var app *runner //nolint:gochecknoglobals // UIKit calls back with no state of ours

func (r *runner) run() error {
	if app != nil {
		return errors.New("ios: an app runs one World")
	}

	r.window = wm.Primary(r.world)
	if r.window == nil {
		r.window = platform.NewWindow()
		r.world.AddEntity(r.window)
	}
	in := r.window.Input()
	inputfeed.Of(in).SetTouchOnly()
	r.fingers = newFingers(in)
	r.typing = newTyping(in)
	r.demand = &demand{win: r.window}
	r.window.Attach(screen{in: in})
	r.shot = shotFromEnv()

	keepLogs(logsFolder())

	app = r
	C.ember_run()

	return nil
}

func shotFromEnv() shot {
	frame, err := strconv.Atoi(os.Getenv("EMBER_CAPTURE_FRAME"))
	if err != nil {
		frame = 120
	}

	return shot{path: os.Getenv("EMBER_CAPTURE"), frame: frame}
}

// open makes the device and the surface that draws into the view's layer.
func (r *runner) open(layer unsafe.Pointer) error {
	instance, err := wgpu.NewInstance()
	if err != nil {
		return err
	}
	surface, err := instance.Surface(wgpu.MetalLayer{Layer: layer})
	if err != nil {
		return err
	}
	adapter, err := instance.RequestAdapter(surface)
	if err != nil {
		return err
	}
	device, err := adapter.RequestDevice()
	if err != nil {
		return err
	}

	r.device = device
	r.surface = surface
	r.shared = wgpu.Share(r.world, device, adapter.Info())
	r.format = wgpu.BGRA8Unorm
	formats := surface.Formats(adapter)
	if len(formats) > 0 && !slices.Contains(formats, r.format) {
		r.format = formats[0]
	}

	return nil
}

// frame runs the World once and shows it.
func (r *runner) frame() error {
	if r.surface == nil || r.pixels.X < 1 || r.pixels.Y < 1 {
		return nil
	}
	if !r.due() && r.rest() {
		return nil
	}

	r.frames++
	if r.frames == 1 && r.shot.path == "" {
		r.sound.Start()
	}

	r.tellSettings()
	r.world.Tick(r.elapsed())
	r.fingers.frameSeen()
	r.showKeyboard()
	if r.world.ShouldQuit() {
		r.quit()
	}

	if r.shot.path != "" && r.frames == r.shot.frame {
		if err := r.capture(); err != nil {
			return err
		}
		r.quit()
	}
	err := r.show()
	r.world.EndFrame()

	return err
}

// due reports whether a frame is run at this refresh of the screen. A capture runs them all.
func (r *runner) due() bool {
	changed := inputfeed.Of(r.window.Input()).Changed()
	waiting := changed || r.world.EventsWaiting()

	return r.demand.due(time.Now(), waiting) || r.shot.path != ""
}

// rest stops the screen's refreshes until something wants a frame, and reports whether it
// did: not when a frame was asked for just now, by a goroutine that saw the loop awake.
func (r *runner) rest() bool {
	r.window.LoopSleeps(true)
	if r.due() {
		r.window.LoopSleeps(false)
		return false
	}

	r.resting = true
	wait := r.demand.wait(time.Now())
	C.ember_rest(C.double(wait.Seconds()))

	return true
}

// awake has the screen's refreshes come again.
func (r *runner) awake() {
	if !r.resting {
		return
	}

	r.resting = false
	r.window.LoopSleeps(false)
	C.ember_awake()
}

// heard notes that the system said something, which a frame reads.
func (r *runner) heard() {
	r.demand.heard()
	r.awake()
}

// tellSettings gives the World the user's settings. A capture says nothing of them, so that
// it plays the same on any device.
func (r *runner) tellSettings() {
	if r.shot.path != "" {
		return
	}

	r.system.Tell(r.preferences.All())
}

// showKeyboard has the screen's keyboard follow the text field that has the caret.
func (r *runner) showKeyboard() {
	_, writing := inputfeed.Of(r.window.Input()).TextCaret()
	if writing == r.writing {
		return
	}

	r.writing = writing
	shown := C.int(0)
	if writing {
		shown = 1
	}
	C.ember_keyboard(shown)
}

// elapsed is the time since the frame before: none for the first one and the first back
// from the background, and a fixed step in a capture.
func (r *runner) elapsed() float32 {
	const step = 1.0 / 60

	now := time.Now()
	since := now.Sub(r.last)
	first := r.last.IsZero()
	r.last = now
	if first || r.shot.path != "" {
		return step
	}

	return float32(since.Seconds())
}

// show draws the World into the surface's next texture and presents it. A surface that has
// none, the view hidden or of a new size, skips the frame and asks for another.
func (r *runner) show() error {
	r.device.BeginFrame()
	if r.configured != r.pixels {
		r.surface.Configure(r.device, int(r.pixels.X), int(r.pixels.Y), r.format, true)
		r.configured = r.pixels
	}

	target, err := r.surface.Current()
	if errors.Is(err, wgpu.ErrOccluded) {
		r.window.RequestFrame()
		return nil
	}
	if err != nil {
		return err
	}
	if target == nil {
		r.window.RequestFrame()
		r.configured = geom.Vec2{}
		return nil
	}
	defer target.Release()

	if err = r.draw(target); err != nil {
		return err
	}
	r.surface.Present()

	return nil
}

// draw draws the World's frame into target, and gives the error no scope caught.
func (r *runner) draw(target *wgpu.Texture) error {
	r.shared.SetTarget(r.window, target)
	defer r.shared.SetTarget(r.window, nil)

	wm.SetCurrent(r.world, r.window)
	r.world.Present()
	wm.SetCurrent(r.world, nil)

	return wgpu.TakeError()
}

// capture draws the frame into a texture of its own, as the surface's can only be shown,
// and saves it.
func (r *runner) capture() error {
	target := r.device.CreateTexture(
		int(r.pixels.X),
		int(r.pixels.Y),
		r.format,
		wgpu.UsageRenderAttachment|wgpu.UsageCopySrc,
	)
	defer target.Release()

	if err := r.draw(target); err != nil {
		return err
	}
	img, err := r.device.Read(target)
	if err != nil {
		return err
	}

	file, err := os.Create(r.shot.path)
	if err != nil {
		return err
	}
	if err = png.Encode(file, img); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}

// quit ends the app: UIKit's own loop never returns.
func (r *runner) quit() {
	r.sound.Close()
	os.Exit(0)
}

// sync tells the window its size and whether it is in front.
func (r *runner) sync() {
	r.window.Sync(r.size, r.pixels, r.focused)
}

// must ends the app for an error no frame gets past, saying it in errors.log and where
// Xcode reads it.
func must(err error) {
	if err == nil {
		return
	}

	errlog.Print("ios: " + err.Error())
	os.Exit(1)
}

//export emberLaidOut
func emberLaidOut(layer unsafe.Pointer, width, height, scale C.double) {
	app.heard()
	app.size = geom.V2(float32(width), float32(height))
	app.pixels = geom.V2(float32(int(width*scale+0.5)), float32(int(height*scale+0.5)))
	app.sync()

	if app.surface == nil {
		must(app.open(layer))
	}
}

//export emberCovered
func emberCovered(left, top, right, bottom C.double) {
	app.heard()
	area := app.window.SafeArea()
	area.Left, area.Top = float32(left), float32(top)
	area.Right, area.Bottom = float32(right), float32(bottom)
	app.window.SyncSafeArea(area)
}

//export emberSettings
func emberSettings(appearance, motion, contrast C.int, languages *C.char) {
	app.heard()
	app.system = settings(int(appearance), int(motion), int(contrast), C.GoString(languages))
}

//export emberKeyboardCovers
func emberKeyboardCovers(height C.double) {
	app.heard()
	area := app.window.SafeArea()
	area.Keyboard = float32(height)
	app.window.SyncSafeArea(area)
}

//export emberFrame
func emberFrame() { must(app.frame()) }

//export emberWoken
func emberWoken() { app.awake() }

//export emberFocused
func emberFocused(on C.int) {
	app.heard()
	app.focused = on != 0
	app.sync()
}

//export emberBack
func emberBack() {
	app.last = time.Time{}
	app.heard()
}

//export emberTouchDown
func emberTouchDown(key C.uintptr_t, x, y C.double) {
	app.heard()
	app.fingers.down(uintptr(key), geom.V2(float32(x), float32(y)))
}

//export emberTouchMove
func emberTouchMove(key C.uintptr_t, x, y C.double) {
	app.heard()
	app.fingers.move(uintptr(key), geom.V2(float32(x), float32(y)))
}

//export emberTouchUp
func emberTouchUp(key C.uintptr_t, x, y C.double) {
	app.heard()
	app.fingers.up(uintptr(key), geom.V2(float32(x), float32(y)))
}

//export emberTouchCancel
func emberTouchCancel(key C.uintptr_t) {
	app.heard()
	app.fingers.cancel(uintptr(key))
}

//export emberInsert
func emberInsert(text *C.char) {
	app.heard()
	app.typing.insert(C.GoString(text))
}

//export emberErase
func emberErase() {
	app.heard()
	app.typing.erase()
}

//export emberKey
func emberKey(usage, down C.int) {
	app.heard()
	app.typing.key(int(usage), down != 0)
}
