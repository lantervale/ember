//go:build chrome

package uichrome

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/geom"
	browser "github.com/lantervale/ember/internal/chrome"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/export"
)

// Session is a page open in headless Chrome, driven step by step in real
// time through its DevTools pipe, where a page given to the other calls
// runs on a virtual clock until it settles: what a test watches change
// as time passes or as the page is scrolled, resized or asked for other
// media, with lazy pictures loading as a desktop Chrome loads them.
type Session struct {
	t       testing.TB
	cmd     *exec.Cmd
	in      *os.File
	out     *bufio.Reader
	id      int
	session string
	size    geom.Vec2
	scale   float32
	// dragged is the data of the drag Chrome began since the last Drop,
	// once InterceptDrags has it hand its drags over.
	dragged json.RawMessage
}

// Serve serves d, exported, at the root of a server on 127.0.0.1, and
// the files of files under their names, each after delay; the func it
// returns tells the paths of those files asked for so far, in order.
func Serve(t testing.TB, d *ui.Document, files map[string][]byte,
	delay time.Duration) (*httptest.Server, func() []string) {
	t.Helper()
	var page bytes.Buffer
	if err := export.Write(&page, d); err != nil {
		t.Fatal(err)
	}
	asked := make(chan string, 1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page.Bytes())
			return
		}
		data, ok := files[r.URL.Path[1:]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		asked <- r.URL.RequestURI()
		time.Sleep(delay)
		w.Header().Set("Content-Type", http.DetectContentType(data))
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	var seen []string
	return srv, func() []string {
		for {
			select {
			case p := <-asked:
				seen = append(seen, p)
			default:
				return seen
			}
		}
	}
}

// Open opens url, served from this machine, in a viewport of size points
// at scale device pixels a point, Chrome run with flags besides its own,
// and waits for its load event.
func Open(t testing.TB, url string, size geom.Vec2, scale float32, flags ...string) *Session {
	t.Helper()
	unlock, err := lockChrome()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	dir, err := os.MkdirTemp("", "ember-chrome-session-")
	if err != nil {
		t.Fatal(err)
	}
	toChrome, theirIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	theirOut, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	args := append(browser.Unattended(), flags...)
	args = append(args,
		"--remote-debugging-pipe",
		"--disable-extensions",
		"--user-data-dir="+filepath.Join(dir, "profile"),
		// Headless Chrome loads lazy pictures at once unless told.
		"--blink-settings=lazyLoadEnabled=true",
		fmt.Sprintf("--window-size=%d,%d", int(size.X), int(size.Y)),
		// The page's own scale, and not the emulated one alone: a picture drops the emulation for a moment, and
		// Chrome then reads the pointer's place at the scale it was started with (ember#2205).
		fmt.Sprintf("--force-device-scale-factor=%g", scale),
		"about:blank",
	)
	//nolint:gosec // the Chrome found on this machine, run on our own page
	cmd := exec.CommandContext(ctx, browser.Checked(), args...)
	if err = handPipes(cmd, toChrome, fromChrome); err != nil {
		cancel()
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	s := &Session{t: t, cmd: cmd, in: theirIn, out: bufio.NewReader(theirOut), size: size, scale: scale}
	t.Cleanup(func() {
		s.close(closeWait)
		cancel()
		theirOut.Close()
		if rmErr := removeProfile(dir, profileWait); rmErr != nil {
			t.Logf("chrome: %v", rmErr)
		}
	})
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	s.call("Target.getTargets", nil, &targets)
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			s.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached)
			s.session = attached.SessionID
			break
		}
	}
	if s.session == "" {
		t.Fatal("chrome: no page to drive")
	}
	// Blink hovers nothing in a page whose window isn't active, as
	// headless Chrome's on Linux is: the page is told it has the focus.
	s.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil)
	s.Resize(size, scale)
	s.Navigate(url)
	var agent string
	s.Eval(`navigator.userAgent`, &agent)
	knowAgent(agent)
	return s
}

// Navigate opens url, served from this machine, in the session's page
// and waits for its load event.
func (s *Session) Navigate(url string) {
	s.t.Helper()
	s.Eval(`void (window.emberLeft = true)`, nil)

	var opened struct {
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	for range 100 {
		opened.ErrorText = ""
		s.call("Page.navigate", map[string]any{"url": url}, &opened)
		if opened.ErrorText != "net::ERR_ABORTED" {
			break
		}
		// Chrome on Windows may still be opening its own first page, which takes the place of this one
		time.Sleep(50 * time.Millisecond)
	}
	if opened.ErrorText != "" {
		s.t.Fatalf("chrome: %s: %s", url, opened.ErrorText)
	}

	// the page being left is complete too, and may answer for a while yet
	loaded := `document.readyState === "complete" && !window.emberLeft`
	if opened.LoaderID == "" { // a place in the same page
		loaded = `document.readyState === "complete"`
	}
	for range 500 {
		var ready bool
		s.Eval(loaded, &ready)
		if ready {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.t.Fatal("chrome: the page never loaded")
}

// closeWait is how long Chrome may take to close its pages and helpers
// once asked, before it is killed; profileWait how long its profile may
// stay written once it has.
const (
	closeWait   = 5 * time.Second
	profileWait = 10 * time.Second
)

// close asks Chrome to close, which takes its helpers down with it where
// a kill leaves them writing in its profile, and kills it after wait.
func (s *Session) close(wait time.Duration) {
	_, _ = s.in.Write([]byte(`{"id":0,"method":"Browser.close"}` + "\x00"))
	s.in.Close()
	exited := make(chan struct{})
	go func() {
		_ = s.cmd.Wait()
		close(exited)
	}()
	select {
	case <-exited:
	case <-time.After(wait):
		_ = s.cmd.Process.Kill()
		<-exited
	}
}

// removeProfile removes the profile at dir, trying again for up to wait
// while what Chrome left running still writes in it.
func removeProfile(dir string, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		err := os.RemoveAll(dir)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// call sends method with params and decodes its result into out.
func (s *Session) call(method string, params, out any) {
	s.t.Helper()
	s.id++
	msg := map[string]any{"id": s.id, "method": method, "params": params}
	if params == nil {
		msg["params"] = map[string]any{}
	}
	if s.session != "" {
		msg["sessionId"] = s.session
	}
	b, err := json.Marshal(msg)
	if err != nil {
		s.t.Fatal(err)
	}
	if _, err = s.in.Write(append(b, 0)); err != nil {
		s.t.Fatal(err)
	}
	for {
		var line []byte
		if line, err = s.out.ReadBytes(0); err != nil {
			s.t.Fatalf("chrome: %s: %v", method, err)
		}
		var resp struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
			Params struct {
				Data json.RawMessage `json:"data"`
			} `json:"params"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err = json.Unmarshal(line[:len(line)-1], &resp); err != nil || resp.ID != s.id {
			if resp.Method == "Input.dragIntercepted" {
				s.dragged = resp.Params.Data
			}
			continue
		}
		if resp.Error != nil {
			s.t.Fatalf("chrome: %s: %s", method, resp.Error.Message)
		}
		if out != nil {
			if err = json.Unmarshal(resp.Result, out); err != nil {
				s.t.Fatal(err)
			}
		}
		return
	}
}

// Eval evaluates the JavaScript expr in the page, waiting for a promise
// it gives, and decodes its value into out (nil to drop it).
func (s *Session) Eval(expr string, out any) {
	s.t.Helper()
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	s.call("Runtime.evaluate", map[string]any{"expression": expr, "awaitPromise": true, "returnByValue": true}, &res)
	if res.ExceptionDetails != nil {
		s.t.Fatalf("chrome: %s: %s", expr, res.ExceptionDetails.Text)
	}
	if out != nil && res.Result.Value != nil {
		if err := json.Unmarshal(res.Result.Value, out); err != nil {
			s.t.Fatal(err)
		}
	}
}

// Fonts are the families of the installed fonts Chrome draws the text of each element that selector finds
// with, in the order of the page: "" for one it draws with a web font, or not at all.
func (s *Session) Fonts(selector string) []string {
	s.t.Helper()
	s.call("DOM.enable", nil, nil)
	s.call("CSS.enable", nil, nil)

	var page struct {
		Root struct {
			NodeID int `json:"nodeId"`
		} `json:"root"`
	}
	s.call("DOM.getDocument", nil, &page)

	var found struct {
		NodeIDs []int `json:"nodeIds"`
	}
	s.call("DOM.querySelectorAll", map[string]any{"nodeId": page.Root.NodeID, "selector": selector}, &found)

	families := make([]string, len(found.NodeIDs))
	for i, id := range found.NodeIDs {
		var drawn struct {
			Fonts []struct {
				FamilyName   string `json:"familyName"`
				IsCustomFont bool   `json:"isCustomFont"`
			} `json:"fonts"`
		}
		s.call("CSS.getPlatformFontsForNode", map[string]any{"nodeId": id}, &drawn)
		if len(drawn.Fonts) > 0 && !drawn.Fonts[0].IsCustomFont {
			families[i] = drawn.Fonts[0].FamilyName
		}
	}

	return families
}

// Resize gives the viewport size points at scale device pixels a point,
// as moving the window to another screen or resizing it would.
func (s *Session) Resize(size geom.Vec2, scale float32) {
	s.t.Helper()
	s.size, s.scale = size, scale
	s.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": int(size.X), "height": int(size.Y), "deviceScaleFactor": scale, "mobile": false}, nil)
}

// Media has the page answer the media feature name with value, as the
// system changing it would (prefers-color-scheme: dark…).
func (s *Session) Media(name, value string) {
	s.t.Helper()
	s.call("Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{{"name": name, "value": value}}}, nil)
}

// FastConnection has the page take its connection for a fast one, "4g", from its next load.
// Chrome else judges it by itself, and on one it takes for slower it loads lazy pictures from
// further away.
func (s *Session) FastConnection() {
	s.t.Helper()
	const (
		milliseconds   = 20 // with none, Chrome keeps its own judgement
		bytesPerSecond = 10_000_000
	)
	s.call("Network.enable", nil, nil)
	s.call("Network.emulateNetworkConditions", map[string]any{
		"offline":            false,
		"latency":            milliseconds,
		"downloadThroughput": bytesPerSecond,
		"uploadThroughput":   bytesPerSecond,
	}, nil)
}

// Mouse sends Chrome's input a mouse event of kind (mousePressed,
// mouseReleased, mouseMoved) at at, in the viewport's points: the left
// button, a press or a release the clicks'th of a run, a move holding the
// button where clicks is not 0.
func (s *Session) Mouse(kind string, at geom.Vec2, clicks int) {
	s.t.Helper()
	ev := map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "clickCount": clicks}
	if kind == "mouseMoved" {
		ev["clickCount"] = 0
		if clicks == 0 {
			ev["button"] = "none"
		} else {
			ev["buttons"] = 1
		}
	}
	s.call("Input.dispatchMouseEvent", ev, nil)
}

// darwin is macOS's GOOS.
const darwin = "darwin"

// Wheel turns the wheel over at, in the viewport's points, by delta
// points, as a mouse's wheel: a y above zero scrolls down, an x above
// zero right.
func (s *Session) Wheel(at, delta geom.Vec2) {
	s.t.Helper()
	s.call("Input.dispatchMouseEvent", map[string]any{kindField: "mouseWheel", "x": at.X, "y": at.Y,
		"deltaX": delta.X, "deltaY": delta.Y}, nil)
}

// ShiftArrow presses and lets go the arrow key named key (ArrowDown…)
// with Shift held, as extending a selection by the keyboard does.
func (s *Session) ShiftArrow(key string) {
	s.t.Helper()
	s.Key(key, Shift)
}

// Compose has an input method show text in the focused field, the part from up to to, in
// UTF-16 units, being converted; no text gives it up.
func (s *Session) Compose(text string, from, to int) {
	s.t.Helper()
	params := map[string]any{
		"text":           text,
		"selectionStart": from,
		"selectionEnd":   to,
	}
	s.call("Input.imeSetComposition", params, nil)
}

// Shot is the viewport as Chrome shows it now, in device pixels.
func (s *Session) Shot() image.Image {
	s.t.Helper()
	var shot struct {
		Data string `json:"data"`
	}
	s.call("Page.captureScreenshot", map[string]any{"format": "png"}, &shot)
	b, err := base64.StdEncoding.DecodeString(shot.Data)
	if err != nil {
		s.t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		s.t.Fatal(err)
	}
	return img
}

// Modifier keys held through a Session's Press, Release, Move and Key,
// as DevTools numbers them.
const (
	Alt   = 1
	Ctrl  = 2
	Meta  = 4
	Shift = 8
)

// kindField and modifiers are the fields of DevTools' input events
// naming the event and the modifiers held.
const (
	kindField = "type"
	modifiers = "modifiers"
)

// Press presses the left button at (x, y), in CSS pixels, with the
// modifier keys mods held.
func (s *Session) Press(x, y float32, mods int) {
	s.t.Helper()
	s.mouse("mousePressed", x, y, mods, 1)
}

// Release lets the left button go at (x, y).
func (s *Session) Release(x, y float32, mods int) {
	s.t.Helper()
	s.mouse("mouseReleased", x, y, mods, 0)
}

// Move moves the pointer to (x, y), the left button held while pressed.
func (s *Session) Move(x, y float32, mods int, pressed bool) {
	s.t.Helper()
	buttons := 0
	if pressed {
		buttons = 1
	}
	s.mouse("mouseMoved", x, y, mods, buttons)
}

// Click presses and lets go the left button at (x, y).
func (s *Session) Click(x, y float32, mods int) {
	s.t.Helper()
	s.Press(x, y, mods)
	s.Release(x, y, mods)
}

func (s *Session) mouse(kind string, x, y float32, mods, buttons int) {
	s.t.Helper()
	params := map[string]any{kindField: kind, "x": x, "y": y, modifiers: mods, "buttons": buttons}
	if kind != "mouseMoved" || buttons != 0 {
		params["button"], params["clickCount"] = "left", 1
	}
	s.call("Input.dispatchMouseEvent", params, nil)
}

const enter = "Enter"

// keyCodes are the named keys Key presses, by the DOM's key, with their
// Windows virtual key codes and DOM codes, and for the keys that scroll a
// page the editing command macOS's key bindings send Chrome with them,
// which a key DevTools sends lacks (PageKey).
//
//nolint:gochecknoglobals // a fixed table
var keyCodes = map[string]struct {
	vk        int
	code, mac string
}{
	"ArrowUp": {38, "ArrowUp", ""}, "ArrowDown": {40, "ArrowDown", ""}, "ArrowLeft": {37, "ArrowLeft", ""},
	"ArrowRight": {39, "ArrowRight", ""}, "Home": {36, "Home", "scrollToBeginningOfDocument"},
	"End": {35, "End", "scrollToEndOfDocument"}, "PageUp": {33, "PageUp", "scrollPageUp"},
	"PageDown": {34, "PageDown", "scrollPageDown"}, enter: {13, enter, ""}, "Escape": {27, "Escape", ""},
	"Tab": {9, "Tab", ""}, " ": {32, "Space", ""},
}

// Key presses and lets go the key the DOM's KeyboardEvent.key names,
// with mods held: a named key of keyCodes, or a letter or a digit, which
// types itself unless a modifier other than Shift is held.
func (s *Session) Key(key string, mods int) {
	s.t.Helper()
	s.KeyAt(key, mods, time.Time{})
}

// KeyAt is Key with the events stamped at, what the page reads as their
// time where it times keys apart (a select's type-ahead); now when zero.
func (s *Session) KeyAt(key string, mods int, at time.Time) {
	s.t.Helper()
	s.key(key, mods, at, nil)
}

// PageKey is Key for a key that scrolls the page: PageUp, PageDown, Home
// or End, sent on macOS with the command its key bindings give it, by
// which Chrome there scrolls what nothing focused takes the key for.
func (s *Session) PageKey(key string) {
	s.t.Helper()
	var commands []string
	if k := keyCodes[key]; k.mac != "" && runtime.GOOS == darwin {
		commands = []string{k.mac}
	}
	s.key(key, 0, time.Time{}, commands)
}

func (s *Session) key(key string, mods int, at time.Time, commands []string) {
	s.t.Helper()
	down := map[string]any{kindField: "rawKeyDown", "key": key, modifiers: mods}
	if !at.IsZero() {
		down["timestamp"] = float64(at.UnixMicro()) / 1e6
	}
	if k, ok := keyCodes[key]; ok {
		down["windowsVirtualKeyCode"], down["code"] = k.vk, k.code
	} else if len(key) == 1 {
		up := strings.ToUpper(key)
		down["windowsVirtualKeyCode"], down["code"] = int(up[0]), "Key"+up
		if up[0] >= '0' && up[0] <= '9' {
			down["code"] = "Digit" + up
		}
	}
	if len(key) == 1 && mods&^Shift == 0 {
		down[kindField], down["text"] = "keyDown", key
	}
	if key == enter {
		// what presses a button and submits a form is the character it types
		down[kindField], down["text"] = "keyDown", "\r"
	}
	if len(commands) > 0 {
		down["commands"] = commands
	}
	s.call("Input.dispatchKeyEvent", down, nil)
	up := map[string]any{kindField: "keyUp", "key": key, modifiers: mods}
	for _, f := range []string{"windowsVirtualKeyCode", "code", "timestamp"} {
		if v, ok := down[f]; ok {
			up[f] = v
		}
	}
	s.call("Input.dispatchKeyEvent", up, nil)
}

// InterceptDrags has Chrome hand over the drags it begins, which headless
// it can't carry itself: a press and moves that drag the selected text
// leave the drag for Drop.
func (s *Session) InterceptDrags() {
	s.t.Helper()
	s.call("Input.setInterceptDrags", map[string]any{"enabled": true}, nil)
}

// Dragging reports whether Chrome began a drag since the last Drop: it
// tells its drag a moment after the move that began it.
func (s *Session) Dragging() bool {
	s.t.Helper()
	s.Eval("0", nil)
	return s.dragged != nil
}

// Drop carries the drag Chrome began over (x, y) and drops it there with
// mods held, then lets the left button go; without a drag it only lets
// the button go.
func (s *Session) Drop(x, y float32, mods int) {
	s.t.Helper()
	if s.Dragging() {
		for _, kind := range []string{"dragEnter", "dragOver", "drop"} {
			s.call("Input.dispatchDragEvent", map[string]any{kindField: kind, "x": x, "y": y, "data": s.dragged,
				modifiers: mods}, nil)
		}
		s.dragged = nil
	}
	s.Release(x, y, mods)
}

// CopiedHTML is the markup Chrome's copy writes of the page's selection,
// read where no clipboard is: dragging a selection carries the same
// markup, which a dragstart listener reads before calling the drag off.
// The drag starts over the selection off any link where it can, as a
// press makes a link :active; macOS starts a text drag only after a pause.
func (s *Session) CopiedHTML() string {
	s.t.Helper()
	var at []float64
	s.Eval(`(() => {
	window.emberCopied = null;
	addEventListener("dragstart", e => { window.emberCopied = e.dataTransfer.getData("text/html"); e.preventDefault(); },
		{once: true});
	const at = [...getSelection().getRangeAt(0).getClientRects()].filter(r => r.width > 2 && r.height > 2)
		.map(r => [r.x + r.width / 2, r.y + r.height / 2]);
	return at.find(([x, y]) => !document.elementFromPoint(x, y)?.closest("a")) ?? at[0] ?? null; })()`, &at)
	if len(at) != 2 {
		s.t.Fatal("chrome: no place to drag the selection from")
	}
	from := geom.V2(float32(at[0]), float32(at[1]))
	s.Mouse("mousePressed", from, 1)
	time.Sleep(250 * time.Millisecond)
	for i := float32(1); i <= 8; i++ {
		s.Mouse("mouseMoved", from.Add(geom.V2(5*i, 5*i)), 1)
	}
	s.Mouse("mouseReleased", from.Add(geom.V2(40, 40)), 1)
	var html *string
	s.Eval(`window.emberCopied`, &html)
	if html == nil {
		s.t.Fatal("chrome: the selection did not drag")
	}
	return *html
}
