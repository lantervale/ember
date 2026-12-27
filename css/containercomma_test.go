package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An @container rule of several queries, a comma between, holds where one
// of them does: a style query of a named container once the name is set, a
// size query once the element becomes a size container; each change
// restyles what the rule styles.
func TestACommaSeparatedContainerRuleMatchesAsItsContainerChanges(t *testing.T) {
	d := usual.Document(css.CSS(`
#container { --match: no; --container: yes }
@container style(--container: no), --container style(--container: yes) {
	#t1 { --match: yes }
}
@container (height), (width > 0px) {
	#t2 { --match: yes }
}
`))
	t1 := html.Div(ui.ID("t1"))
	t2 := html.Div(ui.ID("t2"))
	container := html.Div(ui.ID("container"), t1, t2)
	d.Body().Append(container)
	d.Layout(geom.V2(400, 300))
	match := func(n *ui.Node) string {
		v, _ := css.ComputedValue(d, n, "--match")
		return v
	}

	assert.Equal(t, "no", match(t1), "t1 before any container")
	assert.Equal(t, "no", match(t2), "t2 before any container")

	css.SetStyle(container, "container-name: --container")
	d.Layout(geom.V2(400, 300))
	assert.Equal(t, "yes", match(t1), "t1 once the container is named")
	assert.Equal(t, "no", match(t2), "t2 once the container is named")

	css.SetStyle(container, "container-name: --container; container-type: inline-size")
	d.Layout(geom.V2(400, 300))
	assert.Equal(t, "yes", match(t1), "t1 once the container has a size")
	assert.Equal(t, "yes", match(t2), "t2 once the container has a size")
}
