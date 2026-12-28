package cascade //nolint:testpackage // reads the engineProps table and the longhands order

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// styleGroup is one of the parts of style.Computed a longhand writes
// (decision 0285): the inherited text and font, the box layout reads,
// its flex and grid parts, the look paint reads, or Computed's own
// fields.
type styleGroup string

const (
	groupText styleGroup = "text"
	groupBox  styleGroup = "box"
	groupFlex styleGroup = "flex"
	groupGrid styleGroup = "grid"
	groupLook styleGroup = "look"
	groupTop  styleGroup = "top"
)

// groupsWritten are the groups a longhand's inherit writes: those of a
// zero style that are no longer zero once the longhand is inherited
// from a style whose every field is set, and those of that full style
// that change once the longhand is inherited from a zero one (a field
// of bits whose full value reads as none).
func groupsWritten(name string, filled *computed.Computed) []styleGroup {
	zero, intoZero := computed.Blank(), computed.Blank()
	engineProps[name].inherit(intoZero, filled)
	intoFull := filled.Clone()
	engineProps[name].inherit(intoFull, zero)

	var written []styleGroup
	for _, g := range []struct {
		group      styleGroup
		a, b, c, d any
	}{
		{groupText, intoZero.Text, zero.Text, intoFull.Text, filled.Text},
		{groupBox, intoZero.Box, zero.Box, intoFull.Box, filled.Box},
		{groupFlex, intoZero.Flex, zero.Flex, intoFull.Flex, filled.Flex},
		{groupGrid, intoZero.Grid, zero.Grid, intoFull.Grid, filled.Grid},
		{groupLook, intoZero.Look, zero.Look, intoFull.Look, filled.Look},
		{groupTop, ownFields(intoZero), ownFields(zero), ownFields(intoFull), ownFields(filled)},
	} {
		if !reflect.DeepEqual(g.a, g.b) || !reflect.DeepEqual(g.c, g.d) {
			written = append(written, g.group)
		}
	}

	return written
}

// ownFields are Computed's fields outside its groups.
func ownFields(c *computed.Computed) any {
	return []any{c.ColorInherited, c.CurrentColor, c.Customs}
}

// filledStyle is a style whose every settable field holds a value other
// than zero, so that copying any one field out of it shows.
func filledStyle() *computed.Computed {
	c := computed.Blank()
	fill(reflect.ValueOf(c).Elem(), 0)

	return c
}

// fill sets v's fields, down to depth 8, to values other than zero.
func fill(v reflect.Value, depth int) {
	if !v.CanSet() || depth > 8 {
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// every bit set, as a longhand of one bit field copies its own
		v.SetInt(-1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(1<<v.Type().Bits() - 1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1)
	case reflect.String:
		v.SetString("x")
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), depth+1)
		}
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i), depth+1)
		}
	case reflect.Slice:
		one := reflect.MakeSlice(v.Type(), 1, 1)
		fill(one.Index(0), depth+1)
		v.Set(one)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		key := reflect.New(v.Type().Key()).Elem()
		fill(key, depth+1)
		value := reflect.New(v.Type().Elem()).Elem()
		fill(value, depth+1)
		m.SetMapIndex(key, value)
		v.Set(m)
	case reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		fill(p.Elem(), depth+1)
		v.Set(p)
	case reflect.Interface, reflect.Func, reflect.Chan, reflect.Complex64, reflect.Complex128, reflect.UnsafePointer,
		reflect.Invalid:
	}
}

// longhandGroups is the group each longhand writes, by name.
func longhandGroups(tb testing.TB) map[string]styleGroup {
	tb.Helper()
	filled := filledStyle()
	groups := make(map[string]styleGroup, len(properties.Order))
	var odd []string
	for _, name := range properties.Order {
		written := groupsWritten(name, filled)
		own := slices.DeleteFunc(slices.Clone(written), func(g styleGroup) bool { return g == groupTop })
		if len(own) != 1 {
			odd = append(odd, fmt.Sprintf("%s writes %v", name, written))
			continue
		}
		groups[name] = own[0]
	}
	if len(odd) > 0 {
		tb.Fatalf("each longhand writes one group besides Computed's own fields:\n%s", strings.Join(odd, "\n"))
	}

	return groups
}

// Every longhand writes one group of the computed style, a colour also
// its currentColor flag among Computed's own fields, so a group is
// copied whole where no longhand of it is set (decision 0285).
func TestEveryLonghandWritesOneGroup(t *testing.T) {
	groups := longhandGroups(t)

	counts := make(map[styleGroup]int)
	inherited := make(map[styleGroup]int)
	for name, g := range groups {
		counts[g]++
		if properties.Known[name].Inherited {
			inherited[g]++
		}
	}
	for _, g := range []styleGroup{groupText, groupBox, groupFlex, groupGrid, groupLook} {
		t.Logf("%-5s %3d longhands, %3d inherited", g, counts[g], inherited[g])
	}
	filled := filledStyle()
	flagged := 0
	for _, name := range properties.Order {
		if slices.Contains(groupsWritten(name, filled), groupTop) {
			flagged++
		}
	}
	t.Logf("%d longhands also write a currentColor flag", flagged)

	var outside []string
	for name, g := range groups {
		if properties.Known[name].Inherited && g != groupText || !properties.Known[name].Inherited && g == groupText {
			outside = append(outside, name)
		}
	}
	slices.Sort(outside)
	t.Logf("inherited outside text, or not inherited in it: %v", outside)
}

// Every inherited longhand writes the text group, and no other longhand
// does (decision 0285): an element whose rules set no inherited longhand
// can share its parent's text group whole.
func TestTheTextGroupIsTheInheritedLonghands(t *testing.T) {
	for name, group := range longhandGroups(t) {
		inherited := longhands[properties.Index[name]].inherited
		if inherited != (group == groupText) {
			t.Errorf("%s: inherited %v, writes the %s group", name, inherited, group)
		}
	}
}
