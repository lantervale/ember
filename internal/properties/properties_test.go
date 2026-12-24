package properties_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

func TestTheOrderHoldsEachLonghandOnceTheLeadingOnesFirst(t *testing.T) {
	t.Parallel()

	assert.Len(t, properties.Order, len(properties.Known))
	assert.Equal(t, properties.Leading, properties.Order[:len(properties.Leading)])
	for place, name := range properties.Order {
		assert.Contains(t, properties.Known, name)
		assert.Equal(t, place, properties.Index[name], name)
	}
}

func TestAShorthandSetsKnownLonghands(t *testing.T) {
	t.Parallel()

	for shorthand, longhands := range properties.Shorthands {
		for _, name := range longhands {
			assert.Contains(t, properties.Known, name, shorthand)
		}
	}
	assert.Equal(t, []string{"row-gap", "column-gap"}, properties.Longhands("gap"))
	assert.Equal(t, []string{"color"}, properties.Longhands("color"))
}

func TestALogicalPropertyStandsWhereTheTextFlows(t *testing.T) {
	t.Parallel()
	leftToRight := properties.Flow{}
	rightToLeft := properties.Flow{RTL: true}
	vertical := properties.Flow{Mode: computed.VerticalRL}

	cases := []struct {
		name string
		flow properties.Flow
		want string
	}{
		{"margin-inline-start", leftToRight, "margin-left"},
		{"margin-inline-start", rightToLeft, "margin-right"},
		{"margin-inline-start", vertical, "margin-top"},
		{"margin-block-start", vertical, "margin-right"},
		{"inline-size", leftToRight, "width"},
		{"inline-size", vertical, "height"},
		{"border-start-start-radius", rightToLeft, "border-top-right-radius"},
		{"color", vertical, "color"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, properties.Physical(c.name, c.flow), "%s in %+v", c.name, c.flow)
	}
}

func TestOnlyALogicalDeclarationFollowsTheFlow(t *testing.T) {
	t.Parallel()
	rightToLeft := properties.Flow{RTL: true}
	logical := rules.NewDeclaration(rules.Parts{Name: "margin-left", Logical: "margin-inline-start", Flow: true})
	physical := rules.NewDeclaration(rules.Parts{Name: "margin-left"})

	assert.Equal(t, "margin-right", rightToLeft.Place("margin-left", &logical))
	assert.Equal(t, "margin-left", rightToLeft.Key("margin-right", &logical))
	assert.Equal(t, "margin-left", rightToLeft.Place("margin-left", &physical))
	assert.Equal(t, "margin-right", rightToLeft.Key("margin-right", &physical))
}
