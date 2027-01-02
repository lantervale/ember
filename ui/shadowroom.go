package ui

import "github.com/lantervale/ember/ui/internal/shadowroom"

// DefaultKeptShadows is how many points the meshes of the blurred shadows kept for every
// Document have at most, until KeepShadows says otherwise: about 100 MB when full.
const DefaultKeptShadows = shadowroom.Default

// KeepShadows sets how many points the meshes of the blurred shadows kept for every Document
// may have, all told, DefaultKeptShadows until it is called: memory, up to a hundred bytes a
// point, against the time a shadow drawn before takes to work out again. Past the limit they
// all leave but the last one made, which stays whatever the limit, so that a page of one large
// shadow does not work it out at each paint; past a smaller limit they leave at once.
func KeepShadows(points int) { shadowroom.Set(points) }

// KeptShadows is the limit KeepShadows set, and how many points the kept shadows have now.
func KeptShadows() (int, int) { return shadowroom.Limit(), shadowroom.Held() }
