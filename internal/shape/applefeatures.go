package shape

import (
	"fmt"
	"strings"
	"sync"
)

// appleFeature is what a feature of OpenType is in Apple's tables: a kind of feature, and
// the settings that turn it on and off.
type appleFeature struct {
	kind    uint16
	on, off uint16
}

// Kinds and settings of Apple's features that are read by name.
const (
	appleLetterCase   = 3
	appleSmallCaps    = 3
	appleAlternates   = 17
	appleLowerCase    = 37
	appleLowerCapsSet = 1
)

// appleFeatures is HarfBuzz's list, which is Apple's: each feature, its kind, and the
// settings on and off.
var appleFeatures = sync.OnceValue(func() map[Tag]appleFeature { //nolint:gochecknoglobals // read once
	features := map[Tag]appleFeature{}
	for line := range strings.Lines(appleFeatureList) {
		var tag string
		var f appleFeature
		_, err := fmt.Sscanf(line, "%s %d %d %d", &tag, &f.kind, &f.on, &f.off)
		if err == nil {
			features[MakeTag(tag)] = f
		}
	}

	return features
})

const appleFeatureList = `
afrc 11 1 0
c2pc 38 2 0
c2sc 38 1 0
calt 36 0 1
case 33 0 1
clig 1 18 19
cpsp 33 2 3
cswh 36 4 5
dlig 1 4 5
expt 20 10 16
frac 11 2 0
fwid 22 1 7
halt 22 6 7
hist 40 0 1
hkna 34 0 1
hlig 1 20 21
hngl 23 1 0
hojo 20 12 16
hwid 22 2 7
ital 32 2 3
jp04 20 11 16
jp78 20 2 16
jp83 20 3 16
jp90 20 4 16
liga 1 2 3
lnum 21 1 2
mgrk 15 10 11
nlck 20 13 16
onum 21 0 2
ordn 10 3 0
palt 22 5 7
pcap 37 2 0
pkna 22 0 7
pnum 6 1 4
pwid 22 0 7
qwid 22 4 7
rlig 1 0 1
ruby 28 2 3
sinf 10 4 0
smcp 37 1 0
smpl 20 1 16
ss01 35 2 3
ss02 35 4 5
ss03 35 6 7
ss04 35 8 9
ss05 35 10 11
ss06 35 12 13
ss07 35 14 15
ss08 35 16 17
ss09 35 18 19
ss10 35 20 21
ss11 35 22 23
ss12 35 24 25
ss13 35 26 27
ss14 35 28 29
ss15 35 30 31
ss16 35 32 33
ss17 35 34 35
ss18 35 36 37
ss19 35 38 39
ss20 35 40 41
subs 10 2 0
sups 10 1 0
swsh 36 2 3
titl 19 4 0
tnam 20 14 16
tnum 6 0 4
trad 20 0 16
twid 22 3 7
unic 3 14 15
valt 22 5 7
vert 4 0 1
vhal 22 6 7
vkna 34 2 3
vpal 22 5 7
vrt2 4 0 1
vrtr 4 2 3
zero 14 4 5
`
