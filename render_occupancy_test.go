package qrcode

import (
	"encoding/xml"
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestVectorModuleOccupancy(t *testing.T) {
	const text = "QR CODE"
	g := configured(t, Size(145), Margin(4))
	matrix, err := g.Encode(text)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := g.SVG(text)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		ViewBox string `xml:"viewBox,attr"`
		Group   struct {
			Transform string `xml:"transform,attr"`
			Paths     []struct {
				Fill string `xml:"fill,attr"`
				Data string `xml:"d,attr"`
			} `xml:"path"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(svg, &document); err != nil {
		t.Fatal(err)
	}
	if document.ViewBox != "0 0 29 29" || document.Group.Transform != "translate(4 4)" ||
		len(document.Group.Paths) != 1 || document.Group.Paths[0].Fill != "#000000" {
		t.Fatalf("unexpected SVG viewport or foreground layer: %+v", document)
	}
	svgPath := document.Group.Paths[0].Data
	svgCommands := regexp.MustCompile(`([ML])(-?[0-9]+) (-?[0-9]+)|(Z)`)
	var commands []string
	var reconstructed strings.Builder
	for _, match := range svgCommands.FindAllStringSubmatch(svgPath, -1) {
		reconstructed.WriteString(match[0])
		switch match[1] {
		case "M":
			commands = append(commands, match[2]+" "+match[3]+" moveto")
		case "L":
			commands = append(commands, match[2]+" "+match[3]+" lineto")
		default:
			commands = append(commands, "closepath")
		}
	}
	if reconstructed.String() != svgPath {
		t.Fatal("unexpected command in square-module SVG path")
	}
	assertVectorOccupancy(t, "SVG", matrix, vectorEdges(t, commands))

	eps, err := g.EPS(text)
	if err != nil {
		t.Fatal(err)
	}
	_, foreground, ok := strings.Cut(string(eps), "0 145 translate\n5 -5 scale\n4 4 translate\nnewpath\n")
	path, _, filled := strings.Cut(foreground, "0 0 0 setrgbcolor fill\n")
	if !ok || !filled {
		t.Fatal("EPS lacks expected foreground transformation or fill")
	}
	assertVectorOccupancy(t, "EPS", matrix, vectorEdges(t, strings.Split(strings.TrimSpace(path), "\n")))
}

type testEdge struct{ x1, y1, x2, y2 int }

// Read the emitted absolute polygon commands and collect their directed edges.
func vectorEdges(t *testing.T, commands []string) []testEdge {
	t.Helper()
	var edges []testEdge
	var x, y, startX, startY int
	for _, command := range commands {
		if command == "closepath" {
			edges = append(edges, testEdge{x, y, startX, startY})
			continue
		}
		var nextX, nextY int
		var verb string
		if _, err := fmt.Sscan(command, &nextX, &nextY, &verb); err != nil {
			t.Fatalf("invalid polygon command %q: %v", command, err)
		}
		switch verb {
		case "moveto":
			startX, startY = nextX, nextY
		case "lineto":
			if x != nextX && y != nextY {
				t.Fatalf("non-axis-aligned square module edge %q", command)
			}
			edges = append(edges, testEdge{x, y, nextX, nextY})
		default:
			t.Fatalf("unexpected polygon operation %q", verb)
		}
		x, y = nextX, nextY
	}
	return edges
}

// Use a horizontal ray from each module center to evaluate the nonzero fill rule.
func assertVectorOccupancy(t *testing.T, format string, matrix Matrix, edges []testEdge) {
	t.Helper()
	for y := range matrix.Size() {
		for x := range matrix.Size() {
			winding := 0
			for _, edge := range edges {
				if edge.x1 != edge.x2 || edge.x1 <= x {
					continue
				}
				if edge.y1 <= y && edge.y2 > y {
					winding++
				} else if edge.y2 <= y && edge.y1 > y {
					winding--
				}
			}
			if (winding != 0) != matrix.At(x, y) {
				t.Fatalf("%s occupancy differs from the QR matrix at %d,%d", format, x, y)
			}
		}
	}
}

func TestPNGPhysicalStyles(t *testing.T) {
	const text, scale, margin = "QR CODE", 20, 4
	g := configured(t, Size(580), Margin(margin))
	matrix, err := g.Encode(text)
	if err != nil {
		t.Fatal(err)
	}
	ink := color.NRGBA{A: 255}
	paper := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for _, style := range []Style{Square, Dot, Round} {
		t.Run(strconv.Itoa(int(style)), func(t *testing.T) {
			styled, err := g.With(ModuleStyle(style, .8), EyeStyle(EyeSquare))
			if err != nil {
				t.Fatal(err)
			}
			im := pngImage(t, styled, text)
			// These two adjacent dark cells share a vertical edge. Rounded
			// modules join at the edge, while separate dots leave a gap.
			if !matrix.At(16, 8) || !matrix.At(17, 8) {
				t.Fatal("fixture no longer has the expected adjacent dark modules")
			}
			edge := ink
			if style == Dot {
				edge = paper
			}
			if got := color.NRGBAModel.Convert(im.At(419, 250)); got != edge {
				t.Fatalf("style %d at shared edge = %v, want %v", style, got, edge)
			}
			for y := 8; y < matrix.Size()-1; y++ {
				for x := 8; x < matrix.Size()-1; x++ {
					if !matrix.At(x, y) || matrix.At(x-1, y) || matrix.At(x, y-1) {
						continue
					}
					left, top := (x+margin)*scale, (y+margin)*scale
					corner := paper
					if style == Square {
						corner = ink
					}
					for _, sample := range []struct {
						x, y int
						want color.NRGBA
					}{
						{left, top, corner},
						{left + scale/2, top + scale/2, ink},
					} {
						if got := color.NRGBAModel.Convert(im.At(sample.x, sample.y)); got != sample.want {
							t.Fatalf("style %d at %d,%d = %v, want %v", style, sample.x, sample.y, got, sample.want)
						}
					}
					return
				}
			}
			t.Fatal("fixture has no eligible outside corner")
		})
	}
	circle, err := g.With(EyeStyle(EyeCircle))
	if err != nil {
		t.Fatal(err)
	}
	im := pngImage(t, circle, text)
	if got := color.NRGBAModel.Convert(im.At(121, 121)); got != paper {
		t.Fatalf("circular finder center corner = %v, want background", got)
	}
	if got := color.NRGBAModel.Convert(im.At(150, 150)); got != ink {
		t.Fatalf("circular finder center = %v, want foreground", got)
	}
}

func TestPNGGradientColorsDarkModules(t *testing.T) {
	g := configured(t, Size(580), Margin(4), Gradient(
		color.NRGBA{A: 255}, color.NRGBA{B: 200, A: 255}, Horizontal,
	))
	im := pngImage(t, g, "QR CODE")
	left := color.NRGBAModel.Convert(im.At(90, 90)).(color.NRGBA)
	right := color.NRGBAModel.Convert(im.At(490, 90)).(color.NRGBA)
	if left.R != 0 || right.R != 0 || left.G != 0 || right.G != 0 ||
		left.A != 255 || right.A != 255 || left.B >= 15 || right.B <= 185 {
		t.Fatalf("dark module gradient: left %v, right %v", left, right)
	}
}
