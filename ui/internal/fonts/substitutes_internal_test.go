package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAFamilyTheMachineLacksIsDrawnInOneOfItsWidths(t *testing.T) {
	const has = "Go Medium"
	machine := func(twins bool, families ...string) *Set {
		idx := Scan(fontDir(t, nil))
		idx.twins = twins
		for _, name := range families {
			family := *idx.family(has)
			family.name = name
			idx.families[name] = &family
		}
		s := Builtin()
		s.SetInstalled(idx)

		return s
	}
	drawnIn := func(s *Set, families ...string) string {
		return s.Face(computed.Font{Family: families, Size: 16, Weight: 400}).Family
	}

	linux := machine(true, "liberation sans", "liberation mono", "tinos")
	assert.Equal(t, "liberation sans", drawnIn(linux, "Arial"))
	assert.Equal(t, "liberation sans", drawnIn(linux, "helvetica", has), "before the next name")
	assert.Equal(t, "liberation mono", drawnIn(linux, "Courier New"))
	assert.Equal(t, "tinos", drawnIn(linux, "Times New Roman"))
	assert.Equal(t, has, drawnIn(linux, "Verdana", has), "a font of no such row")

	full := machine(true, "liberation sans", "arial")
	assert.Equal(t, "arial", drawnIn(full, "Arial"), "the font itself, where the machine has it")
	assert.Equal(t, has, drawnIn(machine(true), "Arial", has), "none of its row")
	assert.Equal(t, has, drawnIn(machine(false, "liberation sans"), "Arial", has), "not on Linux")
}
