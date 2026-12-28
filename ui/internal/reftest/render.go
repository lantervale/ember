package reftest

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// What a worker replies for a page.
const (
	Drawn   = "drawn"
	Skipped = "skip"
	Failed  = "error"
)

// Render is what became of one page: drawn to Picture, skipped or failed
// for Detail.
type Render struct {
	Kind, Detail, Picture string
}

// Renderer draws pages in worker processes: Binary run with Args is an
// ember program reading "path\tpicture" lines on its standard input
// (command run with -worker). A page whose worker dies fails, and so does
// one that takes longer than Timeout twice; a new worker takes the next.
type Renderer struct {
	Binary  string
	Args    []string
	Root    string
	Out     string
	Workers int
	Timeout time.Duration
	// Progress, when set, is told of each page done.
	Progress func(done, total int)
	// Hung, when set, is told of each page that took longer than Timeout
	// and is drawn once more: its path, and where its worker was.
	Hung func(page, detail string)
	// telling holds Hung to one page at a time.
	telling sync.Mutex
}

// Picture is the file p's picture is drawn to.
func (r *Renderer) Picture(p string) string {
	return filepath.Join(r.Out, strings.ReplaceAll(p, "/", "__")+".png")
}

// Render draws pages, each once.
func (r *Renderer) Render(ctx context.Context, pages []string) map[string]Render {
	queue := make(chan string, len(pages))
	for _, p := range pages {
		queue <- p
	}
	close(queue)
	var (
		mu   sync.Mutex
		got  = make(map[string]Render, len(pages))
		wg   sync.WaitGroup
		done int
	)
	record := func(p string, rd Render) {
		mu.Lock()
		got[p] = rd
		done++
		if r.Progress != nil {
			r.Progress(done, len(pages))
		}
		mu.Unlock()
	}
	for i := range max(1, r.Workers) {
		wg.Go(func() { r.drain(ctx, i, queue, record) })
	}
	wg.Wait()
	return got
}

// worker is one running worker process.
type worker struct {
	cmd     *exec.Cmd
	in      io.WriteCloser
	replies chan string
	stderr  *tail
}

func (r *Renderer) start(ctx context.Context, n int) (*worker, error) {
	cmd := exec.CommandContext(ctx, r.Binary, r.Args...) //nolint:gosec // the runner's own worker
	cmd.Env = append(os.Environ(), "EMBER_HIDDEN=1", "EMBER_SCALE=1",
		"EMBER_CRASH_DIR="+filepath.Join(r.Out, "crash", fmt.Sprint(n)))
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	w := &worker{cmd: cmd, in: in, replies: make(chan string), stderr: &tail{}}
	cmd.Stderr = w.stderr
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		s := bufio.NewScanner(out)
		s.Buffer(make([]byte, 64<<10), 1<<20)
		for s.Scan() {
			w.replies <- s.Text()
		}
		close(w.replies)
	}()
	return w, nil
}

func (w *worker) stop() {
	_ = w.in.Close()
	_ = w.cmd.Process.Kill()
	for range w.replies {
	}
	_ = w.cmd.Wait()
}

// traceWait is the longest a worker that hung is given to say where its goroutines are.
const traceWait = 10 * time.Second

// trace ends the worker and returns what it wrote last: where each of its goroutines was,
// which the Go runtime writes for SIGQUIT, but on Windows, which has no such signal.
func (w *worker) trace() string {
	if err := w.cmd.Process.Signal(syscall.SIGQUIT); err != nil {
		return w.stderr.String()
	}

	giveUp := time.After(traceWait)
	for {
		select {
		case _, open := <-w.replies:
			if !open {
				return w.finalWords()
			}
		case <-giveUp:
			return w.stderr.String()
		}
	}
}

// finalWords is what a worker that closed its output wrote last, once it is gone.
func (w *worker) finalWords() string {
	_ = w.cmd.Wait()

	return w.stderr.String()
}

// writeTrace keeps trace in the file it returns, beside where the picture of p would be.
func (r *Renderer) writeTrace(p, trace string) (string, error) {
	path := strings.TrimSuffix(r.Picture(p), ".png") + ".hung.txt"

	return path, os.WriteFile(path, []byte(trace), 0o600)
}

// drain draws the pages of queue one at a time in worker n, starting a
// new worker after one that died or hung. A page that hung is drawn once
// more: a page seldom hangs for what is in it, and one that does hangs
// again.
func (r *Renderer) drain(ctx context.Context, n int, queue <-chan string, record func(string, Render)) {
	h := &hand{r: r, n: n}
	defer h.letGo()

	for p := range queue {
		drawn, hung := h.draw(ctx, p)
		if hung {
			r.tellHung(p, drawn.Detail)
			drawn, _ = h.draw(ctx, p)
		}
		record(p, drawn)
	}
}

// tellHung tells Hung, when it is set, of a page to draw again.
func (r *Renderer) tellHung(p, detail string) {
	if r.Hung == nil {
		return
	}

	r.telling.Lock()
	defer r.telling.Unlock()
	r.Hung(p, detail)
}

// hand draws pages in one worker at a time, the nth.
type hand struct {
	r *Renderer
	n int
	w *worker
}

// letGo stops the worker, if there is one.
func (h *hand) letGo() {
	if h.w != nil {
		h.w.stop()
	}
	h.w = nil
}

// draw draws page p, and reports whether its worker hung.
func (h *hand) draw(ctx context.Context, p string) (Render, bool) {
	if ctx.Err() != nil {
		return Render{Kind: Failed, Detail: "cancelled"}, false
	}
	if h.w == nil {
		w, err := h.r.start(ctx, h.n)
		if err != nil {
			return Render{Kind: Failed, Detail: "worker: " + err.Error()}, false
		}
		h.w = w
	}

	picture := h.r.Picture(p)
	_ = os.Remove(picture)
	if _, err := fmt.Fprintf(h.w.in, "%s\t%s\n", p, picture); err != nil {
		h.letGo()
		return Render{Kind: Failed, Detail: "worker: " + err.Error()}, false
	}

	select {
	case line, open := <-h.w.replies:
		if !open {
			said := h.w.stderr
			h.letGo()
			return Render{Kind: Failed, Detail: "crashed: " + lastLine(said.String())}, false
		}
		return readReply(line, picture), false
	case <-time.After(h.r.Timeout):
		detail := fmt.Sprintf("timed out after %s", h.r.Timeout)
		if trace, err := h.r.writeTrace(p, h.w.trace()); err == nil {
			detail += ", its worker's goroutines in " + trace
		}
		h.letGo()
		return Render{Kind: Failed, Detail: detail}, true
	}
}

// readReply is what a worker's line says of the page drawn to picture.
func readReply(line, picture string) Render {
	kind, rest, _ := strings.Cut(line, "\t")
	_, detail, _ := strings.Cut(rest, "\t")
	drawn := Render{Kind: kind, Detail: detail}
	if kind == Drawn {
		drawn.Picture = picture
	}

	return drawn
}

// tailKept is how much a tail keeps: the trace of a worker's goroutines whole.
const tailKept = 1 << 20

// tail keeps the last tailKept bytes written to it.
type tail struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.buf.String()
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf.Write(p)
	if t.buf.Len() > 2*tailKept {
		b := t.buf.Bytes()
		keep := append([]byte(nil), b[len(b)-tailKept:]...)
		t.buf.Reset()
		t.buf.Write(keep)
	}
	return len(p), nil
}

// lastLine is the panic s tells of, or else its last line that says
// something, as a reason.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "panic: ") {
			return strings.TrimSpace(l)
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" && !strings.HasPrefix(l, "desktop: saved") {
			return l
		}
	}
	return "the worker exited"
}
