package gpu

import (
	"runtime"
	"sync"
	"weak"
)

// kept is what the GPU holds of pictures, fonts or recordings, each for
// as long as the thing itself lives: it is keyed weakly, so one the game
// or a Document let go is collected, and what was held released at the
// next sweep.
type kept[K, V any] struct {
	live map[weak.Pointer[K]]V
	mu   sync.Mutex
	// gone are the keys collected since the last sweep.
	gone []weak.Pointer[K]
}

func newKept[K, V any]() *kept[K, V] { return &kept[K, V]{live: map[weak.Pointer[K]]V{}} }

func (k *kept[K, V]) len() int { return len(k.live) }

func (k *kept[K, V]) get(of *K) (V, bool) {
	g, ok := k.live[weak.Make(of)]
	return g, ok
}

// set makes g what the GPU holds of of, in place of what it held.
func (k *kept[K, V]) set(of *K, g V) {
	key := weak.Make(of)
	if _, ok := k.live[key]; !ok {
		runtime.AddCleanup(of, k.collected, key)
	}
	k.live[key] = g
}

// collected runs once a key is, off the frame.
func (k *kept[K, V]) collected(key weak.Pointer[K]) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.gone = append(k.gone, key)
}

// sweep drops what is held of the keys collected since the last one,
// and reports whether there was any.
func (k *kept[K, V]) sweep(drop func(V)) bool {
	k.mu.Lock()
	gone := k.gone
	k.gone = nil
	k.mu.Unlock()
	for _, key := range gone {
		if g, ok := k.live[key]; ok {
			drop(g)
			delete(k.live, key)
		}
	}
	return len(gone) > 0
}
