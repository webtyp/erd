//go:build !wasm

package erd

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func (d *Diagram) WidgetName() widget.Name { return nameDiagram }
func (d *Diagram) WidgetKind() widget.Kind { return widget.Region }

// RenderCSS colours the drawing from the app's theme: tables as panels with a Primary head,
// relations in Primary (dashed when soft), errors in Danger, outside tables dashed. Standalone embeds the same sheet.
func (d *Diagram) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(d).
		Root(widgetstyle.Typeface(), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(partBand, widgetstyle.Paint(widgetstyle.Inset)).
		Part(partBandTitle, widgetstyle.Glyph(widgetstyle.Primary), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(partBox, widgetstyle.Paint(widgetstyle.Panel)).
		Part(partBoxExternal, widgetstyle.Paint(widgetstyle.Page), widgetstyle.Dashed()).
		Part(partBoxError, widgetstyle.Paint(widgetstyle.DangerWash)).
		Part(partHead, widgetstyle.Paint(widgetstyle.Primary)).
		Part(partName, widgetstyle.Ink(widgetstyle.Primary), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(partColumn, widgetstyle.Ink(widgetstyle.Panel)).
		Part(partColumnError, widgetstyle.Glyph(widgetstyle.Danger)).
		Part(partColumnType, widgetstyle.Ink(widgetstyle.Subtle)).
		Part(partColumnKey, widgetstyle.Glyph(widgetstyle.Primary), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(partEdge, widgetstyle.Line(widgetstyle.Primary)).
		Part(partEdgeSoft, widgetstyle.Line(widgetstyle.Primary), widgetstyle.Dashed()).
		Part(partEdgeError, widgetstyle.Line(widgetstyle.Danger)).
		Stylesheet()
}
