package qrcode

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/color"
	"strconv"
)

func number(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func svgColor(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func (g Generator) writeSVG(out *bytes.Buffer, matrix Matrix) {
	total := matrix.Size() + 2*g.margin
	fmt.Fprintf(out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, g.size, g.size, total, total)
	if g.background.A != 0 {
		fmt.Fprintf(out, `<path fill="%s" fill-opacity="%s" d="M0 0H%dV%dH0Z"/>`,
			svgColor(g.background), number(float64(g.background.A)/255), total, total)
	}
	fmt.Fprintf(out, `<g transform="translate(%d %d)">`, g.margin, g.margin)
	for _, layer := range g.layers(matrix) {
		if layer.blend == nil {
			fmt.Fprintf(out, `<path fill="%s" fill-opacity="%s" d="`, svgColor(layer.paint), number(float64(layer.paint.A)/255))
		} else {
			// Identical IDs name identical definitions, even when multiple SVGs
			// are embedded in the same HTML document.
			sum := sha256.Sum256(fmt.Appendf(nil, "%v/%d", *layer.blend, matrix.Size()))
			id := fmt.Sprintf("qr-gradient-%x", sum[:8])
			writeSVGGradient(out, *layer.blend, float64(matrix.Size()), id)
			fmt.Fprintf(out, `<path fill="url(#%s)" d="`, id)
		}
		for _, op := range layer.shape {
			out.WriteByte(op.kind)
			switch op.kind {
			case 'M', 'L':
				fmt.Fprintf(out, "%s %s", number(op.end.x), number(op.end.y))
			case 'C':
				fmt.Fprintf(out, "%s %s %s %s %s %s", number(op.control1.x), number(op.control1.y),
					number(op.control2.x), number(op.control2.y), number(op.end.x), number(op.end.y))
			}
		}
		out.WriteString(`"/>`)
	}
	out.WriteString("</g></svg>")
}

func gradientEnds(kind GradientType, size float64) (point, point) {
	switch kind {
	case Horizontal:
		return point{}, point{size, 0}
	case Vertical:
		return point{}, point{0, size}
	case InverseDiagonal:
		return point{0, size}, point{size, 0}
	default:
		return point{}, point{size, size}
	}
}

func writeSVGGradient(out *bytes.Buffer, g gradient, size float64, id string) {
	tag := "linearGradient"
	out.WriteString("<defs>")
	if g.kind == Radial {
		tag = "radialGradient"
		fmt.Fprintf(out, `<radialGradient id="%s" gradientUnits="userSpaceOnUse" cx="%s" cy="%s" r="%s">`,
			id, number(size/2), number(size/2), number(size/2))
	} else {
		from, to := gradientEnds(g.kind, size)
		fmt.Fprintf(out, `<linearGradient id="%s" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s">`,
			id, number(from.x), number(from.y), number(to.x), number(to.y))
	}
	fmt.Fprintf(out, `<stop offset="0" stop-color="%s" stop-opacity="%s"/><stop offset="1" stop-color="%s" stop-opacity="%s"/></%s></defs>`,
		svgColor(g.from), number(float64(g.from.A)/255), svgColor(g.to), number(float64(g.to.A)/255), tag)
}

func (g Generator) writeEPS(out *bytes.Buffer, matrix Matrix) {
	fmt.Fprintf(out, "%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 %d %d\n%%%%LanguageLevel: 3\n%%%%EndComments\ngsave\n", g.size, g.size)
	fmt.Fprintf(out, "%s setrgbcolor\n0 0 %d %d rectfill\n", epsColor(g.background), g.size, g.size)
	scale := float64(g.size) / float64(matrix.Size()+2*g.margin)
	fmt.Fprintf(out, "0 %d translate\n%s %s scale\n%d %d translate\n", g.size, number(scale), number(-scale), g.margin, g.margin)
	for _, layer := range g.layers(matrix) {
		out.WriteString("newpath\n")
		for _, op := range layer.shape {
			switch op.kind {
			case 'M':
				fmt.Fprintf(out, "%s %s moveto\n", number(op.end.x), number(op.end.y))
			case 'L':
				fmt.Fprintf(out, "%s %s lineto\n", number(op.end.x), number(op.end.y))
			case 'C':
				fmt.Fprintf(out, "%s %s %s %s %s %s curveto\n", number(op.control1.x), number(op.control1.y),
					number(op.control2.x), number(op.control2.y), number(op.end.x), number(op.end.y))
			case 'Z':
				out.WriteString("closepath\n")
			}
		}
		if layer.blend != nil {
			writeEPSGradient(out, *layer.blend, float64(matrix.Size()))
		} else {
			fmt.Fprintf(out, "%s setrgbcolor fill\n", epsColor(layer.paint))
		}
	}
	out.WriteString("grestore\n%%EOF\n")
}

func epsColor(c color.NRGBA) string {
	return number(float64(c.R)/255) + " " + number(float64(c.G)/255) + " " + number(float64(c.B)/255)
}

func writeEPSGradient(out *bytes.Buffer, g gradient, size float64) {
	kind := 2
	from, to := gradientEnds(g.kind, size)
	coords := number(from.x) + " " + number(from.y) + " " + number(to.x) + " " + number(to.y)
	if g.kind == Radial {
		kind = 3
		half := number(size / 2)
		coords = half + " " + half + " 0 " + half + " " + half + " " + half
	}
	fmt.Fprintf(out, "gsave clip newpath\n<< /ShadingType %d /ColorSpace /DeviceRGB /Coords [%s]\n", kind, coords)
	fmt.Fprintf(out, "/Function << /FunctionType 2 /Domain [0 1] /C0 [%s] /C1 [%s] /N 1 >> /Extend [true true] >> shfill\ngrestore\n",
		epsColor(g.from), epsColor(g.to))
}
