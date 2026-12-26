package computed

import (
	"github.com/lantervale/ember/color"
)

// Where the computed style holds the gap rules.

func ColumnRuleWidths(c *Computed) *RuleList[float32] { return &c.ColumnRuleWidths }

func RowRuleWidths(c *Computed) *RuleList[float32] { return &c.RowRuleWidths }

func ColumnRuleColors(c *Computed) *RuleList[color.Color] {
	return &c.ColumnRuleColors
}

func RowRuleColors(c *Computed) *RuleList[color.Color] { return &c.RowRuleColors }

func ColumnRuleWidth(c *Computed) *float32 { return &c.ColumnRuleWidth }

func RowRuleWidth(c *Computed) *float32 { return &c.RowRuleWidth }

func ColumnRuleColor(c *Computed) *color.Color { return &c.ColumnRuleColor }

func RowRuleColor(c *Computed) *color.Color { return &c.RowRuleColor }

func ColumnRuleStyle(c *Computed) BorderStyle { return c.ColumnRuleStyle }

func RowRuleStyle(c *Computed) BorderStyle { return c.RowRuleStyle }

// RuleInsetLonghands are the inset longhands of the column and the row
// rules, with the field each is held in.
//
//nolint:gochecknoglobals // the inset longhands' fields
var RuleInsetLonghands = map[string]func(*Computed) *RuleInset{
	"column-rule-inset-cap-start": func(c *Computed) *RuleInset {
		return &c.ColumnRuleInsets.CapStart
	},
	"column-rule-inset-cap-end": func(c *Computed) *RuleInset {
		return &c.ColumnRuleInsets.CapEnd
	},
	"column-rule-inset-junction-start": func(c *Computed) *RuleInset {
		return &c.ColumnRuleInsets.JunctionStart
	},
	"column-rule-inset-junction-end": func(c *Computed) *RuleInset {
		return &c.ColumnRuleInsets.JunctionEnd
	},
	"row-rule-inset-cap-start": func(c *Computed) *RuleInset {
		return &c.RowRuleInsets.CapStart
	},
	"row-rule-inset-cap-end": func(c *Computed) *RuleInset {
		return &c.RowRuleInsets.CapEnd
	},
	"row-rule-inset-junction-start": func(c *Computed) *RuleInset {
		return &c.RowRuleInsets.JunctionStart
	},
	"row-rule-inset-junction-end": func(c *Computed) *RuleInset {
		return &c.RowRuleInsets.JunctionEnd
	},
}
