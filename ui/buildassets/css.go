//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS styles the multi-role assignments screen using the widget style DSL.
func (v *AssignmentsView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.KeepSize(),
		).
		Part(PartAssignHeader,
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(PartAssignInvite,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(PartAssignList,
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(PartAssignCard,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartAssignPerson,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(PartAssignEmail,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartAssignChips,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Part(PartAssignChip,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(PartAssignToggle,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartAssignInput,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.ControlBox(),
		).
		Part(PartAssignBtn,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(PartAssignError,
			widgetstyle.As(widgetstyle.DangerWash),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
