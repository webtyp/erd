// Package buildassets is the build-time side of erd: the stylesheet sitec serves with the drawing, and the
// standalone file repo writes. Nothing of it ships.
package buildassets

import (
	"strings"

	"webtyp.com/css"
	"webtyp.com/erd"
	"webtyp.com/widgetstyle"
)

// RenderCSS colours the drawing from the app's theme: tables as panels with a Primary head,
// relations in Primary (dashed when soft), errors in Danger, outside tables dashed. Standalone embeds the same sheet.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&erd.Diagram{}).
		Root(widgetstyle.Typeface(), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(erd.PartBand, widgetstyle.Paint(widgetstyle.Inset)).
		Part(erd.PartBandTitle, widgetstyle.Glyph(widgetstyle.Primary), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(erd.PartBox, widgetstyle.Paint(widgetstyle.Panel)).
		Part(erd.PartBoxExternal, widgetstyle.Paint(widgetstyle.Page), widgetstyle.Dashed()).
		Part(erd.PartBoxError, widgetstyle.Paint(widgetstyle.DangerWash)).
		Part(erd.PartHead, widgetstyle.Paint(widgetstyle.Primary)).
		Part(erd.PartName, widgetstyle.Ink(widgetstyle.Primary), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(erd.PartColumn, widgetstyle.Ink(widgetstyle.Panel)).
		Part(erd.PartColumnError, widgetstyle.Glyph(widgetstyle.Danger)).
		Part(erd.PartColumnType, widgetstyle.Ink(widgetstyle.Subtle)).
		Part(erd.PartColumnKey, widgetstyle.Glyph(widgetstyle.Primary), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(erd.PartEdge, widgetstyle.Line(widgetstyle.Primary)).
		Part(erd.PartEdgeSoft, widgetstyle.Line(widgetstyle.Primary), widgetstyle.Dashed()).
		Part(erd.PartEdgeError, widgetstyle.Line(widgetstyle.Danger)).
		Stylesheet()
}

// Standalone is the diagram as a file opened outside any app (docs/diagrams/database.svg on GitHub): d.SVG() with
// one <style> first inside <svg>, generated from the theme's tokens and RenderCSS, the same sheet an app serves.
// Nothing in it is written by hand.
//
//	os.WriteFile(repo.File, []byte(buildassets.Standalone(d)), 0o644)
func Standalone(d erd.Diagram) string {
	sheet := css.Theme(css.DefaultLight()).String() + RenderCSS().String()
	svg := d.SVG()
	open := strings.IndexByte(svg, '>') + 1 // the end of the opening <svg …> tag
	return svg[:open] + "<style>" + sheet + "</style>" + svg[open:]
}
