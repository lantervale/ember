//ember:token-free
package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// Where the computed style holds the gap rules.

func columnRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.ColumnRuleWidths }

func rowRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.RowRuleWidths }

func columnRuleColors(c *computed.Computed) *computed.RuleList[color.Color] {
	return &c.ColumnRuleColors
}

func rowRuleColors(c *computed.Computed) *computed.RuleList[color.Color] { return &c.RowRuleColors }

func columnRuleWidth(c *computed.Computed) *float32 { return &c.ColumnRuleWidth }

func rowRuleWidth(c *computed.Computed) *float32 { return &c.RowRuleWidth }

func columnRuleColor(c *computed.Computed) *color.Color { return &c.ColumnRuleColor }

func rowRuleColor(c *computed.Computed) *color.Color { return &c.RowRuleColor }

func columnRuleStyle(c *computed.Computed) computed.BorderStyle { return c.ColumnRuleStyle }

func rowRuleStyle(c *computed.Computed) computed.BorderStyle { return c.RowRuleStyle }

// insetLonghands are the inset longhands of the column and the row
// rules, with the field each is held in.
//
//nolint:gochecknoglobals // the inset longhands' fields
var insetLonghands = map[string]func(*computed.Computed) *computed.RuleInset{
	"column-rule-inset-cap-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.CapStart
	},
	"column-rule-inset-cap-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.CapEnd
	},
	"column-rule-inset-junction-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.JunctionStart
	},
	"column-rule-inset-junction-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.ColumnRuleInsets.JunctionEnd
	},
	"row-rule-inset-cap-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.CapStart
	},
	"row-rule-inset-cap-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.CapEnd
	},
	"row-rule-inset-junction-start": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.JunctionStart
	},
	"row-rule-inset-junction-end": func(c *computed.Computed) *computed.RuleInset {
		return &c.RowRuleInsets.JunctionEnd
	},
}
