package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// change is a property of an element that is not what it was, was and is empty where that
// side has no such element.
type change struct{ option, element, property, was, is string }

// report is what two sides differ by: each change with the containers it is in.
type report struct {
	elements int
	changes  map[change]map[string]bool
}

// element is a line of the styles: whose it is, and its properties.
type element struct {
	part, container, option, place string
	properties                     map[string]string
}

// name is the part, with the place in it of what it holds.
func (e element) name() string {
	if strings.HasPrefix(e.place, "1 ") {
		return e.part
	}

	return e.part + " > " + e.place
}

// follows reports whether a property has the element's colour, as an outline's has unless a
// rule says otherwise: with the colour it changes too, which is said once.
func (e element) follows(property string) bool {
	colour, known := e.properties["color"]

	return known && e.properties[property] == colour
}

// differences reads both sides together, one part in one container at a time, as together
// they are more than a gigabyte.
func differences(was, is io.Reader) (report, error) {
	found := report{changes: map[change]map[string]bool{}}
	before, after := newGroups(was), newGroups(is)
	for {
		old, fresh := before.next(), after.next()
		if len(old) == 0 && len(fresh) == 0 {
			break
		}
		for key := range keysOf(old, fresh) {
			found.elements++
			found.compare(old[key], fresh[key])
		}
	}

	if err := before.lines.Err(); err != nil {
		return found, err
	}

	return found, after.lines.Err()
}

func keysOf(old, fresh map[string]element) map[string]bool {
	keys := map[string]bool{}
	for key := range old {
		keys[key] = true
	}
	for key := range fresh {
		keys[key] = true
	}

	return keys
}

func (r *report) compare(old, fresh element) {
	either := old
	if old.part == "" {
		either = fresh
	}
	if old.part == "" || fresh.part == "" {
		r.add(either, change{property: "the element", was: old.place, is: fresh.place})
		return
	}

	unchanged := true
	for property, value := range fresh.properties {
		before, known := old.properties[property]
		if !known || before == value || sized[property] {
			continue
		}
		if property != "color" && old.follows(property) && fresh.follows(property) {
			continue
		}
		r.add(either, change{property: property, was: before, is: value})
		unchanged = false
	}
	if !unchanged {
		return
	}

	for _, side := range []string{"width", "height"} {
		if before, value := old.properties[side], fresh.properties[side]; before != value {
			r.add(either, change{property: side, was: before, is: value})
		}
	}
}

func (r *report) add(e element, c change) {
	c.option, c.element = e.option, e.name()
	if r.changes[c] == nil {
		r.changes[c] = map[string]bool{}
	}
	r.changes[c][e.container] = true
}

// sized are the properties layout answers for, which follow from the others. A width or a
// height is a change where nothing else of its element is one.
//
//nolint:gochecknoglobals // lookup table
var sized = map[string]bool{
	"width": true, "height": true, "inline-size": true, "block-size": true,
	"top": true, "right": true, "bottom": true, "left": true,
	"transform-origin": true, "perspective-origin": true,
	"grid-template-columns": true, "grid-template-rows": true,
}

// lines says each change once, with the parts and the containers it is in, those of no
// option first.
func (r *report) lines() []string {
	type same struct{ option, property, was, is, containers string }
	elements := map[same][]string{}
	for c, in := range r.changes {
		containers := strings.Join(slices.Sorted(maps.Keys(in)), ", ")
		key := same{c.option, c.property, c.was, c.is, containers}
		elements[key] = append(elements[key], c.element)
	}

	said := make([]string, 0, len(elements))
	for key, names := range elements {
		slices.Sort(names)
		line := fmt.Sprintf("[%s] %s: %s -> %s | %s | in %s",
			key.option, key.property, key.was, key.is, strings.Join(names, ", "), key.containers)
		said = append(said, line)
	}
	slices.Sort(said)

	return said
}

// groups reads the lines of one part in one container at a time.
type groups struct {
	lines *bufio.Scanner
	ahead *element
}

func newGroups(r io.Reader) *groups {
	const longest = 1 << 20
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, longest)

	return &groups{lines: lines}
}

// next is the elements of the next group by option and place, none after the last.
func (g *groups) next() map[string]element {
	group := map[string]element{}
	first := g.take()
	for e := first; e != nil; e = g.take() {
		if e.part != first.part || e.container != first.container {
			g.ahead = e
			break
		}
		group[e.option+"\t"+e.place] = *e
	}

	return group
}

func (g *groups) take() *element {
	if e := g.ahead; e != nil {
		g.ahead = nil
		return e
	}
	if !g.lines.Scan() {
		return nil
	}

	const heading = 4
	cells := strings.Split(g.lines.Text(), "\t")
	e := &element{
		part:       cells[0],
		container:  cells[1],
		option:     cells[2],
		place:      cells[3],
		properties: map[string]string{},
	}
	for _, cell := range cells[heading:] {
		property, value, _ := strings.Cut(cell, ": ")
		e.properties[property] = value
	}

	return e
}
