package dom //nolint:testpackage // tests unexported internals

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// TestANodeTakesNoMoreThanItsSize holds what every node of a page costs, in memory and in each
// walk. A field few nodes use goes in rare; one that many use, or that every restyle or layout
// reads, is a reason to change the figure, with the time of a restyle beside it.
func TestANodeTakesNoMoreThanItsSize(t *testing.T) {
	assert.Equal(t, uintptr(240), unsafe.Sizeof(Node{}))
}

// TestWhatAWalkReadsStandsTogether holds that what a walk of a page reads of a node, what it
// is, its links, its marks and its style, is no wider than one fetch of memory.
func TestWhatAWalkReadsStandsTogether(t *testing.T) {
	const fetched = 64
	var n Node
	read := map[string]uintptr{
		"tag":         unsafe.Offsetof(n.tag),
		"is":          unsafe.Offsetof(n.is),
		"state":       unsafe.Offsetof(n.state),
		"count":       unsafe.Offsetof(n.count),
		"parent":      unsafe.Offsetof(n.parent),
		"first":       unsafe.Offsetof(n.first),
		"next":        unsafe.Offsetof(n.next),
		"before":      unsafe.Offsetof(n.before),
		"Dirty":       unsafe.Offsetof(n.pipe) + unsafe.Offsetof(n.pipe.Dirty),
		"StyledState": unsafe.Offsetof(n.pipe) + unsafe.Offsetof(n.pipe.StyledState),
		"Style":       unsafe.Offsetof(n.pipe) + unsafe.Offsetof(n.pipe.Style),
	}

	for name, at := range read {
		assert.GreaterOrEqual(t, at, read["tag"], name)
		assert.Less(t, at, read["tag"]+fetched, name)
	}
}

// TestTheRarePartTakesNoMoreThanItsSize holds what an element pays for a typed style, or for
// the answers of a :has(): Go gives 128 for it. A field another kind of element uses goes in
// a part of its own.
func TestTheRarePartTakesNoMoreThanItsSize(t *testing.T) {
	assert.Equal(t, uintptr(128), unsafe.Sizeof(rare{}))
}

func TestATypedStyleAloneMakesNoOtherPart(t *testing.T) {
	data := Data(NewElement(Div))
	data.SetStyled("kept", 1, 0)
	alone := *data.rare

	for _, a := range accessors(t, data) {
		if a.name != "Styled" {
			a.set.Call([]reflect.Value{reflect.Zero(a.set.Type().In(0))})
			assert.Equal(t, alone, *data.rare, "Set%s of a zero", a.name)
		}
	}
}

// accessor is a field of rare by the methods of Pipeline that read and set it.
type accessor struct {
	name      string
	read, set reflect.Value
}

// accessors are the methods of p that set one value of its rare part, each with the one
// that reads it.
func accessors(t *testing.T, p *Pipeline) []accessor {
	t.Helper()
	methods := reflect.ValueOf(p)

	var all []accessor
	for i := range methods.NumMethod() {
		name, isSetter := strings.CutPrefix(methods.Type().Method(i).Name, "Set")
		isSetter = isSetter && !strings.HasPrefix(name, "tle") // Settle
		if !isSetter || methods.Method(i).Type().NumIn() != 1 {
			continue
		}

		read := methods.MethodByName(name)
		require.True(t, read.IsValid(), "Set%s has no method %s to read it", name, name)
		all = append(all, accessor{name, read, methods.Method(i)})
	}
	require.NotEmpty(t, all)

	return all
}

// some is a value of a type rare keeps, one that is not zero.
func some(t *testing.T, kind reflect.Type) reflect.Value {
	t.Helper()
	switch kind {
	case reflect.TypeFor[any]():
		return reflect.ValueOf("kept")
	case reflect.TypeFor[error]():
		return reflect.ValueOf(errors.New("broken"))
	}

	value := reflect.New(kind).Elem()
	switch kind.Kind() { //nolint:exhaustive // the kinds rare has
	case reflect.Bool:
		value.SetBool(true)
	case reflect.String:
		value.SetString("some")
	case reflect.Int:
		value.SetInt(7)
	case reflect.Uint8, reflect.Uint64:
		value.SetUint(7)
	case reflect.Pointer:
		value.Set(reflect.New(kind.Elem()))
	case reflect.Slice:
		value.Set(reflect.MakeSlice(kind, 1, 1))
	case reflect.Struct:
		first := value.Field(0)
		if first.CanFloat() {
			first.SetFloat(7)
		} else {
			first.SetUint(7)
		}
	default:
		require.Fail(t, "no value to try", kind.String())
	}

	return value
}

func TestANodeWithoutARarePartReadsAsZeroAndKeepsNone(t *testing.T) {
	data := Data(NewElement(Div))
	for _, a := range accessors(t, data) {
		assert.True(t, a.read.Call(nil)[0].IsZero(), a.name)

		a.set.Call([]reflect.Value{reflect.Zero(a.set.Type().In(0))})
		assert.Nil(t, data.rare, "Set%s of a zero", a.name)
	}

	data.SetStyled(nil, 0, 0)
	assert.Nil(t, data.rare)
}

func TestWhatIsSetInTheRarePartIsReadBackAndTakenOut(t *testing.T) {
	data := &Pipeline{}
	all := accessors(t, data)
	for _, a := range all {
		*data = Pipeline{}
		value := some(t, a.set.Type().In(0))
		a.set.Call([]reflect.Value{value})
		assert.Equal(t, value.Interface(), a.read.Call(nil)[0].Interface(), a.name)
		for _, other := range all {
			assert.Equal(t, other.name != a.name, other.read.Call(nil)[0].IsZero(), "%s, once %s is set", other.name, a.name)
		}

		a.set.Call([]reflect.Value{reflect.Zero(a.set.Type().In(0))})
		assert.True(t, a.read.Call(nil)[0].IsZero(), "%s set back to zero", a.name)
	}
}

func TestReadingAndSettingZeroesAllocatesNothing(t *testing.T) {
	n := NewElement(Div)
	data := Data(n)
	allocated := testing.AllocsPerRun(100, func() {
		data.SetScroll(data.Scroll())
		data.SetShadow(data.Shadow())
		data.SetMarker(data.Marker())
		data.SetStyledDir(data.StyledDir())
		data.SetHasAnswers(data.HasAnswers())
		data.SetBarsStale(computed.BarStale{})
		_, _ = Chosen(n)
		_ = ChosenSource(n)
		_ = Density(n)
		_ = Carried(n)
		Unchoose(n)
		Forget(n)
	})

	assert.Zero(t, allocated)
	assert.Nil(t, data.rare)
}

func TestAChangeOfATextNodeMakesNoRarePart(t *testing.T) {
	block, text := NewElement(P), NewText("one")
	block.Append(text)
	text.SetText("two")
	block.SetAttr("class", "a")
	text.Remove()

	assert.Nil(t, Data(block).rare)
	assert.Nil(t, Data(text).rare)
}
