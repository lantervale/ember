//go:build chrome

package chrome

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// keptWords is how much of what Chrome prints is kept at each end: its first
// bytes, where a crash names its cause, and its last, where a refusal lands.
const keptWords = 2048

// dropped stands between the two ends for what fell out between them.
const dropped = "\n[…]\n"

// words is what a Chrome printed on its standard error, its first and last
// keptWords bytes, kept for the error that says it gave no port.
type words struct {
	mu   sync.Mutex
	head []byte
	tail []byte
	// cut says that something fell between head and tail.
	cut bool
}

func (w *words) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	rest := w.fillHead(p)
	w.keepTail(rest)

	return len(p), nil
}

// fillHead takes from p what the head still holds and returns the rest.
func (w *words) fillHead(p []byte) []byte {
	room := keptWords - len(w.head)
	if room <= 0 {
		return p
	}
	if len(p) <= room {
		w.head = append(w.head, p...)

		return nil
	}
	w.head = append(w.head, p[:room]...)

	return p[room:]
}

// keepTail keeps the last keptWords bytes of what came after the head.
func (w *words) keepTail(p []byte) {
	if len(p) == 0 {
		return
	}
	w.tail = append(w.tail, p...)
	if over := len(w.tail) - keptWords; over > 0 {
		w.tail = w.tail[over:]
		w.cut = true
	}
}

// Said is what Chrome printed, its two ends, without the blank around them.
// Said is what Chrome wrote on its standard error so far, head and tail.
func (b *Browser) Said() string {
	return b.said.Said()
}

func (w *words) Said() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	said := string(w.head)
	if w.cut {
		said += dropped
	}
	said += string(w.tail)

	return strings.TrimSpace(said)
}

// noPort is the error of a Chrome that wrote no DevTools port within wait,
// with what it printed instead.
func noPort(wait time.Duration, said string) error {
	if said == "" {
		return fmt.Errorf("chrome: no DevTools port in %s, and Chrome printed nothing", wait)
	}

	return fmt.Errorf("chrome: no DevTools port in %s; Chrome printed:\n%s", wait, said)
}
