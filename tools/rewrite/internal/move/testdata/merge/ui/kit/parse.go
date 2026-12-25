package kit

import uicss "github.com/lantervale/ember/ui/css"

type sheet = uicss.Sheet

func parse(text string) *sheet { return uicss.Parse(text) }
