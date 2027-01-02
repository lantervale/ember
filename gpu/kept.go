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
	// told, when set, is kept up with how many are held and the bytes of each, as size has them.
	told *heldCache
	size func(V) int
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
	k.tell(key, -1)
	k.live[key] = g
	k.tell(key, 1)
}

// tell counts what is held for key in, or out where by is -1.
func (k *kept[K, V]) tell(key weak.Pointer[K], by int) {
	if g, ok := k.live[key]; ok && k.told != nil {
		k.told.changed(by, by*k.size(g))
	}
}

// letGo is what has the next sweep drop what is held of of, before of is collected. It does not hold of.
func (k *kept[K, V]) letGo(of *K) func() {
	key := weak.Make(of)

	return func() { k.collected(key) }
}

// collected runs once a key is, or is let go of, off the frame.
func (k *kept[K, V]) collected(key weak.Pointer[K]) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.gone = append(k.gone, key)
}

// sweep drops what is held of the keys collected since the last one,
// and reports whether there was any: a key that was let go of is
// collected later, and holds nothing then.
func (k *kept[K, V]) sweep(drop func(V)) bool {
	k.mu.Lock()
	gone := k.gone
	k.gone = nil
	k.mu.Unlock()
	dropped := false
	for _, key := range gone {
		if g, ok := k.live[key]; ok {
			k.tell(key, -1)
			drop(g)
			delete(k.live, key)
			dropped = true
		}
	}
	return dropped
}
