package cascade

import (
	"github.com/lantervale/ember/color"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// The ctx of an element answers the writer of an image's text (imageElement).

func (x *ctx) Length(s values.Size) computed.Length { return x.resolveLength(s) }

func (x *ctx) Filters(list []values.Filter) []computed.Filter { return x.resolveFilters(list) }

func (x *ctx) CurrentColor() color.Color { return x.c.Color }

func (x *ctx) Dark() bool { return x.c.Dark }

func (x *ctx) Origin() *rules.Origin { return x.base }
