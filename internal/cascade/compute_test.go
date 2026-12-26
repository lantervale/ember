package cascade //nolint:testpackage // reads the longhands' tables

import (
	"reflect"
	"testing"

	"github.com/lantervale/ember/internal/properties"
)

func TestEveryLonghandIsAppliedFromItsOwnTables(t *testing.T) {
	if len(longhands) != len(properties.Order) {
		t.Fatalf("%d longhands for %d in order", len(longhands), len(properties.Order))
	}
	same := func(a, b any) bool { return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer() }
	for i, l := range longhands {
		name := properties.Order[i]
		p, known := engineProps[name]
		switch {
		case l.name != name:
			t.Fatalf("longhand %d is %s, not %s", i, l.name, name)
		case !known || !same(p.place, l.prop.place) || !same(p.inherit, l.prop.inherit):
			t.Errorf("%s is not set and inherited as its property", name)
		case l.inherited != properties.Known[name].Inherited:
			t.Errorf("%s inherited: %v", name, l.inherited)
		case l.current != (properties.Known[name].Initial == "currentcolor"):
			t.Errorf("%s starts as currentcolor: %v", name, l.current)
		}
	}
}
