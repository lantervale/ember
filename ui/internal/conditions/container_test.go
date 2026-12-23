package conditions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/conditions"
	"github.com/lantervale/ember/ui/internal/dom"
)

// widths are the containers laid out, by their width.
type widths map[*dom.Node]float32

func (w widths) Subject(container *dom.Node) *conditions.Subject {
	st := dom.Data(container).Style
	s := containerOf(st, reader{})
	if width, laid := w[container]; laid {
		s.Sized(width, 100, conditions.AxesOf(st.ContainerType))
	}

	return s
}

func container(name string, kids ...*dom.Node) *dom.Node {
	n := dom.NewElement(dom.Div)
	n.Append(kids...)

	st := computed.Blank()
	st.ContainerType = computed.ContainerInlineSize
	st.ContainerNames = []string{name}
	dom.Data(n).Style = st

	return n
}

func widerThan(width float64) *conditions.Condition {
	bound := conditions.NewBound(conditions.Greater, conditions.Number(width))
	c := conditions.Within(conditions.Width, bound)

	return &c
}

func TestAContainerRuleAsksTheNearestContainerOfItsName(t *testing.T) {
	item := dom.NewElement(dom.Div)
	card := container("card", item)
	page := container("page", card)
	in := widths{card: 200, page: 800}

	contained := func(name string, c *conditions.Condition) bool {
		rule := conditions.NewContainerRule("", conditions.NewContainerQuery(name, c))

		return conditions.Contained(rule, item, false, in)
	}

	assert.False(t, contained("", widerThan(500)), "the card is the nearest")
	assert.True(t, contained("page", widerThan(500)))
	assert.True(t, contained("card", nil), "a name alone")
	assert.False(t, contained("menu", nil))
}

func TestAPseudoElementMayAskItsOwnElement(t *testing.T) {
	card := container("card")
	in := widths{card: 200}
	rule := conditions.NewContainerRule("", conditions.NewContainerQuery("", widerThan(100)))

	assert.False(t, conditions.Contained(rule, card, false, in))
	assert.True(t, conditions.Contained(rule, card, true, in))
}

func TestAContainerWithoutTheAxisIsPassedOver(t *testing.T) {
	item := dom.NewElement(dom.Div)
	card := container("card", item)
	in := widths{card: 200}
	tall := conditions.Within(conditions.Height, conditions.NewBound(conditions.Greater, conditions.Number(50)))
	rule := conditions.NewContainerRule("", conditions.NewContainerQuery("", &tall))

	assert.False(t, conditions.Contained(rule, item, false, in))
}

func TestAnswersMovedOnlyAcrossABound(t *testing.T) {
	card := container("card")
	rule := conditions.NewContainerRule("", conditions.NewContainerQuery("", widerThan(300)))
	at := func(width float32) *conditions.Subject {
		return widths{card: width}.Subject(card)
	}

	assert.False(t, conditions.AnswersMoved(rule, at(100), at(200)))
	assert.True(t, conditions.AnswersMoved(rule, at(200), at(400)))
}

func TestARuleReadsTheViewportThroughItsLengths(t *testing.T) {
	asks := func(viewport bool) *conditions.ContainerRule {
		bound := conditions.NewBound(conditions.Greater, conditions.Measured("50vw", viewport))
		inner := conditions.Within(conditions.Width, bound)
		outer := conditions.Not(inner)

		return conditions.NewContainerRule("", conditions.NewContainerQuery("", &outer))
	}

	assert.True(t, conditions.ReadsViewport(asks(true)))
	assert.False(t, conditions.ReadsViewport(asks(false)))
}

func TestAScrollStateFollowsTheDirection(t *testing.T) {
	stuckAtStart := conditions.Scroll(conditions.Stuck, "inline-start")
	state := conditions.ScrollState{Stuck: conditions.SideRight}
	in := func(st *computed.Computed) *conditions.Subject {
		s := containerOf(st, reader{})
		s.Scrolled(state)

		return s
	}

	leftToRight := computed.Blank()
	rightToLeft := computed.Blank()
	rightToLeft.Dir = computed.RTL

	assert.False(t, holds(stuckAtStart, in(leftToRight)))
	assert.True(t, holds(stuckAtStart, in(rightToLeft)))
	assert.False(t, holds(stuckAtStart, containerOf(rightToLeft, reader{})), "no scroll state")
}
