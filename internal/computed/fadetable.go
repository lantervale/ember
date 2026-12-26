package computed

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unique"

	"github.com/lantervale/ember/color"
)

// A cross-fade()'s composed picture is named by an address of its own,
// "fade:" and a key, wherever an image's address goes, as a data URL
// would: the same pictures, as resolved, give the same address, and the
// table keeps the pictures behind each address for the one who composes
// them. The key is a hash of the resolved pictures, none of their text;
// pictures that hash alike and differ are told apart by a rank after the
// key. The table holds fadeTableCap addresses, the least recently asked
// for forgotten first: an element whose address is forgotten draws no
// picture until its next restyle gives it again.
const (
	fadeAddressPrefix = "fade:"
	fadeTableCap      = 1024
)

type fadeEntry struct {
	fades []Fade
	used  uint64
}

type fadeTable struct {
	mu      sync.Mutex
	tick    uint64
	count   int
	entries map[uint64][]*fadeEntry
}

//nolint:gochecknoglobals // the one table of a process
var fades = fadeTable{entries: map[uint64][]*fadeEntry{}}

// FadeAddress is the address of the composed picture of fades, which the
// table then holds for FadesAt.
func FadeAddress(fades []Fade) string {
	return fadesTable().address(fades)
}

// FadesAt is the pictures behind a cross-fade()'s address, as FadeAddress
// took them; false for any other address, and for one forgotten.
func FadesAt(address string) ([]Fade, bool) {
	return fadesTable().at(address)
}

// IsFadeAddress reports whether address names a cross-fade()'s composed
// picture.
func IsFadeAddress(address string) bool {
	return strings.HasPrefix(address, fadeAddressPrefix)
}

func fadesTable() *fadeTable {
	return &fades
}

func (t *fadeTable) address(list []Fade) string {
	key := fadeKeyOf(list)

	t.mu.Lock()
	defer t.mu.Unlock()
	t.tick++
	for rank, e := range t.entries[key] {
		if e != nil && sameFades(e.fades, list) {
			e.used = t.tick

			return fadeAddressOf(key, rank)
		}
	}
	if t.count >= fadeTableCap {
		t.forgetOldest()
	}
	kept := make([]Fade, len(list))
	copy(kept, list)
	rank := t.place(key, &fadeEntry{fades: kept, used: t.tick})

	return fadeAddressOf(key, rank)
}

// place puts e in key's chain, in a place a forgotten entry left where
// there is one, else at the end, and gives its rank. It reads the chain
// after any forgetting, which may have dropped the key.
func (t *fadeTable) place(key uint64, e *fadeEntry) int {
	chain := t.entries[key]
	rank := slices.Index(chain, (*fadeEntry)(nil))
	if rank < 0 {
		rank = len(chain)
		chain = append(chain, e)
	} else {
		chain[rank] = e
	}
	t.entries[key] = chain
	t.count++

	return rank
}

func (t *fadeTable) at(address string) ([]Fade, bool) {
	key, rank, ok := fadeKeyAndRank(address)
	if !ok {
		return nil, false
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	chain := t.entries[key]
	if rank >= len(chain) || chain[rank] == nil {
		return nil, false
	}
	t.tick++
	chain[rank].used = t.tick

	return chain[rank].fades, true
}

// forgetOldest drops the entry asked for the longest ago; its place in
// its chain stays, nil, so the ranks after it keep their addresses, until
// place fills it again; a chain of nothing but places goes with its key.
func (t *fadeTable) forgetOldest() {
	var oldestKey uint64
	oldestRank := -1
	oldest := uint64(math.MaxUint64)
	for key, chain := range t.entries {
		for rank, e := range chain {
			if e != nil && e.used < oldest {
				oldest, oldestKey, oldestRank = e.used, key, rank
			}
		}
	}
	if oldestRank < 0 {
		return
	}
	chain := t.entries[oldestKey]
	chain[oldestRank] = nil
	t.count--
	for _, e := range chain {
		if e != nil {
			return
		}
	}
	delete(t.entries, oldestKey)
}

func fadeAddressOf(key uint64, rank int) string {
	address := fadeAddressPrefix + strconv.FormatUint(key, 16)
	if rank > 0 {
		address += "/" + strconv.Itoa(rank)
	}

	return address
}

func fadeKeyAndRank(address string) (uint64, int, bool) {
	if !IsFadeAddress(address) {
		return 0, 0, false
	}
	rest := address[len(fadeAddressPrefix):]
	keyText, rankText, ranked := strings.Cut(rest, "/")
	key, err := strconv.ParseUint(keyText, 16, 64)
	if err != nil {
		return 0, 0, false
	}
	rank := 0
	if ranked {
		rank, err = strconv.Atoi(rankText)
		if err != nil || rank < 0 {
			return 0, 0, false
		}
	}

	return key, rank, true
}

func sameFades(a, b []Fade) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].equal(&b[i]) {
			return false
		}
	}

	return true
}

// fadeKeyOf hashes the pictures of a cross-fade() as resolved: an address,
// a gradient's kind, line, centre, shape and stops, a colour, and the
// share of each.
func fadeKeyOf(list []Fade) uint64 {
	h := fnv.New64a()
	w := fieldWriter{h: h}
	w.int(len(list))
	for _, f := range list {
		w.text(f.Source)
		w.gradient(f.Gradient)
		w.colour(f.Color)
		w.flag(f.Colored)
		w.float(f.Share)
		w.flag(f.Shared)
	}

	return h.Sum64()
}

type fieldWriter struct {
	h   interface{ Write([]byte) (int, error) }
	buf [8]byte
}

func (w *fieldWriter) int(v int) {
	binary.LittleEndian.PutUint64(w.buf[:], uint64(v)) //nolint:gosec // a length, never negative
	w.h.Write(w.buf[:])                                //nolint:errcheck // a hash never fails
}

func (w *fieldWriter) float(v float32) {
	binary.LittleEndian.PutUint32(w.buf[:4], math.Float32bits(v))
	w.h.Write(w.buf[:4]) //nolint:errcheck // a hash never fails
}

func (w *fieldWriter) flag(v bool) {
	w.buf[0] = 0
	if v {
		w.buf[0] = 1
	}
	w.h.Write(w.buf[:1]) //nolint:errcheck // a hash never fails
}

func (w *fieldWriter) text(s string) {
	w.int(len(s))
	w.h.Write([]byte(s)) //nolint:errcheck // a hash never fails
}

func (w *fieldWriter) colour(c color.Color) {
	w.float(c.R)
	w.float(c.G)
	w.float(c.B)
	w.float(c.A)
}

func (w *fieldWriter) length(l Length) {
	w.int(int(l.Kind))
	w.float(l.Px)
	w.float(l.Percent)
	w.flag(l.IsPercent)
	w.flag(l.Calc != unique.Handle[Calc]{})
	if l.Calc != (unique.Handle[Calc]{}) {
		w.text(l.Calc.Value().code)
	}
	w.flag(l.Sized)
	w.float(l.Scale)
}

func (w *fieldWriter) gradient(g *Gradient) {
	w.flag(g != nil)
	if g == nil {
		return
	}
	w.int(int(g.Kind))
	w.flag(g.Repeating)
	w.float(g.Angle)
	w.int(int(g.Corner[0]))
	w.int(int(g.Corner[1]))
	w.length(g.At.X)
	w.length(g.At.Y)
	w.flag(g.At.FromRight)
	w.flag(g.At.FromBottom)
	w.flag(g.Circle)
	w.int(int(g.Size))
	w.flag(g.Sized)
	w.length(g.Radii[0])
	w.length(g.Radii[1])
	w.int(len(g.Stops))
	for _, s := range g.Stops {
		w.colour(s.Color)
		w.length(s.At)
		w.flag(s.Placed)
		w.flag(s.Hint)
	}
}
