package main

// The tiles of tiles.png used here, numbered from 1, left to right then
// top to bottom.
const (
	wall  = 2
	floor = 8
)

func legend() map[rune]int {
	return map[rune]int{'#': wall, '_': floor}
}

// room is a stone floor walled round, with four pillars for the crowd to
// slide along.
const room = `
####################
#__________________#
#__________________#
#___##________##___#
#___##________##___#
#__________________#
#__________________#
#___##________##___#
#___##________##___#
#__________________#
#__________________#
####################`
