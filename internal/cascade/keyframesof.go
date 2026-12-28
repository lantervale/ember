package cascade

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// keyframesOf are the keyframes of sets, written in Go in the sheet named sheet, without
// what an animation cannot run, and a warning of each thing left out.
func keyframesOf(sheet string, sets []rules.KeyframeSet) ([]rules.SheetKeyframes, []rules.Warning) {
	var (
		kept  []rules.SheetKeyframes
		warns []rules.Warning
	)
	warn := func(said string) {
		warns = append(warns, rules.Warning{
			File: sheet,
			Msg:  said,
		})
	}

	for _, set := range sets {
		if set.Name() == "" {
			warn("@keyframes: a set has no name, so no animation can run it; set dropped")

			continue
		}

		var frames []rules.Keyframe
		for _, frame := range scriptFrames(rules.FramesOf(set)) {
			at := frame.At()
			if inOrder := at >= 0 && at <= 1; !inOrder {
				warn(fmt.Sprintf("@keyframes %s: a frame stands at %v, not from 0 to 1; frame dropped", set.Name(), at))

				continue
			}

			declarations, refused := frameDeclarations(frame.Declarations())
			for _, said := range refused {
				warn(said)
			}
			frames = append(frames, rules.NewKeyframe(at, declarations))
		}
		kept = append(kept, rules.SheetKeyframes{Keyframes: rules.NewKeyframes(set.Name(), frames)})
	}

	return kept, warns
}

// frameDeclarations are the declarations of given a keyframe can set, and what to say of
// each other.
func frameDeclarations(given []rules.Declaration) ([]rules.Declaration, []string) {
	var (
		moving []rules.Declaration
		said   []string
	)
	for _, d := range given {
		if why := NoKeyframeSets(&d); why != "" {
			said = append(said, why)

			continue
		}
		moving = append(moving, d)
	}

	kept, refused := withoutRefused(moving)
	for _, r := range refused {
		said = append(said, r.said)
	}

	return kept, said
}

// NoKeyframeSets says why no keyframe can set d, "" where one can: !important, which
// Chrome ignores there, or a property that does not animate.
func NoKeyframeSets(d *rules.Declaration) string {
	switch {
	case d.Important():
		return fmt.Sprintf("!important in a keyframe is ignored, as in Chrome: %s dropped", d.Name())
	case !Animates(d.Name()):
		return d.Name() + " does not animate in a keyframe"
	default:
		return ""
	}
}

// Animates reports whether a keyframe may set the property name: one of
// its longhands takes part in animations.
func Animates(name string) bool {
	if name == computed.PropAnimationTiming || name == computed.PropAnimationComposition {
		return true
	}
	if strings.HasPrefix(name, "--") {
		return true
	}
	if name == properties.All {
		return false // Chrome passes it over
	}

	return slices.ContainsFunc(properties.Longhands(name), TakesPart)
}
