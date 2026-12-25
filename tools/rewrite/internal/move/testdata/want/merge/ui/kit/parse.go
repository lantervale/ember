package kit

import "github.com/lantervale/ember/css"

type sheet = css.Sheet

func parse(text string) *sheet { return css.Parse(text) }
