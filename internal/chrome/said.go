//go:build chrome

package chrome

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// keptWords is how much of what Chrome prints is kept, its last bytes.
const keptWords = 2048

// words is the end of what a Chrome printed on its standard error, kept for the
// error that says it gave no port: the refusal or the crash that explains it is
// among its last lines.
type words struct {
	mu   sync.Mutex
	tail []byte
}

func (w *words) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.tail = append(w.tail, p...)
	if over := len(w.tail) - keptWords; over > 0 {
		w.tail = w.tail[over:]
	}

	return len(p), nil
}

// Said is what Chrome printed, its last keptWords bytes at most, without the
// blank around them.
func (w *words) Said() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return strings.TrimSpace(string(w.tail))
}

// noPort is the error of a Chrome that wrote no DevTools port within wait,
// with what it printed instead.
func noPort(wait time.Duration, said string) error {
	if said == "" {
		return fmt.Errorf("chrome: no DevTools port in %s, and Chrome printed nothing", wait)
	}

	return fmt.Errorf("chrome: no DevTools port in %s; Chrome printed:\n%s", wait, said)
}
