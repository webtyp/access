package buildassets

import (
	"webtyp.com/access/ui"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS runs in sitec at build time: none of this reaches the browser. It styles the
// multi-role assignments screen.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.AssignmentsView{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.KeepSize(),
		).
		Part(ui.PartAssignHeader,
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(ui.PartAssignInvite,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(ui.PartAssignList,
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(ui.PartAssignCard,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(ui.PartAssignPerson,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(ui.PartAssignEmail,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartAssignChips,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Part(ui.PartAssignChip,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(ui.PartAssignToggle,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(ui.PartAssignInput,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.ControlBox(),
		).
		Part(ui.PartAssignBtn,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(ui.PartAssignError,
			widgetstyle.As(widgetstyle.DangerWash),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
