package qrcode

import (
	"fmt"
	"image/color"
	"math"
)

// Style determines the geometry of the symbol's dark modules.
type Style uint8

const (
	// Square uses full square modules.
	Square Style = iota
	// Dot draws circular modules.
	Dot
	// Round rounds corners along the outlines of connected groups of modules.
	Round
)

// EyeShape determines the geometry of a finder pattern.
type EyeShape uint8

const (
	// EyeFollowsModule uses the selected module style for the finder pattern.
	EyeFollowsModule EyeShape = iota
	// EyeSquare draws a square ring and center.
	EyeSquare
	// EyeCircle draws a square outer ring with a round center.
	EyeCircle
)

// Eye identifies one of the symbol's three finder patterns.
type Eye uint8

const (
	// TopLeft is the first finder pattern.
	TopLeft Eye = iota
	// TopRight is the second finder pattern.
	TopRight
	// BottomLeft is the third finder pattern.
	BottomLeft
)

// GradientType determines the orientation of a two-color foreground gradient.
type GradientType uint8

const (
	// Vertical runs from top to bottom.
	Vertical GradientType = iota
	// Horizontal runs from left to right.
	Horizontal
	// Diagonal runs from top left to bottom right.
	Diagonal
	// InverseDiagonal runs from bottom left to top right.
	InverseDiagonal
	// Radial runs from the center to the outer edge.
	Radial
)

type gradient struct {
	from color.NRGBA
	to   color.NRGBA
	kind GradientType
}

type eyePaint struct {
	set          bool
	outer, inner color.NRGBA
}

// ModuleStyle sets the shape and diameter or roundness, equivalent to PHP style.
// Square ignores amount. Use 0.5 for PHP's default amount.
func ModuleStyle(style Style, amount float64) Option {
	return func(g *Generator) error {
		if style > Round || math.IsNaN(amount) || amount < 0 || amount >= 1 || (style != Square && amount == 0) {
			return fmt.Errorf("%w: invalid module style or amount", ErrInvalidOption)
		}
		g.style, g.styleSize = style, amount
		return nil
	}
}

// EyeStyle sets finder geometry, equivalent to PHP eye.
func EyeStyle(shape EyeShape) Option {
	return func(g *Generator) error {
		if shape > EyeCircle {
			return fmt.Errorf("%w: invalid eye style", ErrInvalidOption)
		}
		g.eyeShape = shape
		return nil
	}
}

// EyeColor colors one finder pattern's outer ring and inner center, equivalent to PHP eyeColor.
// The arguments are named for their physical positions.
func EyeColor(eye Eye, outer, inner color.NRGBA) Option {
	return func(g *Generator) error {
		if eye > BottomLeft {
			return fmt.Errorf("%w: invalid eye index", ErrInvalidOption)
		}
		g.eyes[eye] = eyePaint{set: true, outer: outer, inner: inner}
		return nil
	}
}

// Gradient applies a two-color foreground blend, equivalent to PHP gradient.
// Explicit finder colors override it.
func Gradient(from, to color.NRGBA, kind GradientType) Option {
	return func(g *Generator) error {
		if kind > Radial {
			return fmt.Errorf("%w: invalid gradient type", ErrInvalidOption)
		}
		g.gradient = &gradient{from: from, to: to, kind: kind}
		return nil
	}
}

type point struct {
	x, y float64
}

type pathOp struct {
	kind          byte
	end, control1 point
	control2      point
}

type path []pathOp

func (p *path) move(x, y float64) {
	*p = append(*p, pathOp{kind: 'M', end: point{x, y}})
}

func (p *path) line(x, y float64) {
	*p = append(*p, pathOp{kind: 'L', end: point{x, y}})
}

func (p *path) curve(c1, c2, end point) {
	*p = append(*p, pathOp{kind: 'C', end: end, control1: c1, control2: c2})
}

func (p *path) close() {
	*p = append(*p, pathOp{kind: 'Z'})
}

func (p *path) circle(x, y, radius float64) {
	const magic = 0.5522847498307936
	arm := radius * magic
	p.move(x+radius, y)
	p.curve(point{x + radius, y + arm}, point{x + arm, y + radius}, point{x, y + radius})
	p.curve(point{x - arm, y + radius}, point{x - radius, y + arm}, point{x - radius, y})
	p.curve(point{x - radius, y - arm}, point{x - arm, y - radius}, point{x, y - radius})
	p.curve(point{x + arm, y - radius}, point{x + radius, y - arm}, point{x + radius, y})
	p.close()
}

type gridPoint struct {
	x, y int
}

func (p gridPoint) scaled() point {
	return point{float64(p.x), float64(p.y)}
}

type edge struct {
	at  gridPoint
	dir int
}

// Edges run clockwise around each dark cell. At a shared vertex of diagonally
// touching cells, a right turn keeps the two contours separate.
var steps = [...]gridPoint{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func appendModulePath(out *path, min, max gridPoint, dark func(int, int) bool, style Style, amount float64) {
	if style == Dot {
		for y := min.y; y < max.y; y++ {
			for x := min.x; x < max.x; x++ {
				if dark(x, y) {
					out.circle(float64(x)+0.5, float64(y)+0.5, amount/2)
				}
			}
		}
		return
	}

	edges := make([]edge, 0)
	available := make(map[edge]bool)
	for y := min.y; y < max.y; y++ {
		for x := min.x; x < max.x; x++ {
			if !dark(x, y) {
				continue
			}
			cell := [...]edge{
				{gridPoint{x, y}, 0}, {gridPoint{x + 1, y}, 1},
				{gridPoint{x + 1, y + 1}, 2}, {gridPoint{x, y + 1}, 3},
			}
			for dir, step := range steps {
				if !dark(x+step.y, y-step.x) {
					edges = append(edges, cell[dir])
					available[cell[dir]] = true
				}
			}
		}
	}
	for _, start := range edges {
		if !available[start] {
			continue
		}
		outline := traceOutline(available, start)
		if style == Square {
			appendPolygon(out, outline)
			continue
		}
		appendRoundedPolygon(out, outline, amount/2)
	}
}

func traceOutline(available map[edge]bool, start edge) []gridPoint {
	outline := []gridPoint{start.at}
	current := start
	for {
		available[current] = false
		step := steps[current.dir]
		at := gridPoint{current.at.x + step.x, current.at.y + step.y}
		for _, turn := range [...]int{1, 0, 3} {
			next := edge{at, (current.dir + turn) % len(steps)}
			if next == start {
				return outline
			}
			if _, exists := available[next]; exists {
				if turn != 0 {
					outline = append(outline, at)
				}
				current = next
				break
			}
		}
	}
}

func appendPolygon(out *path, points []gridPoint) {
	out.move(float64(points[0].x), float64(points[0].y))
	for _, p := range points[1:] {
		out.line(float64(p.x), float64(p.y))
	}
	out.close()
}

func appendRoundedPolygon(out *path, points []gridPoint, radius float64) {
	const controlFraction = 0.5522847498307936
	for i, current := range points {
		vertex := current.scaled()
		prev := points[(i+len(points)-1)%len(points)].scaled()
		next := points[(i+1)%len(points)].scaled()
		entry := point{vertex.x + sign(prev.x-vertex.x)*radius, vertex.y + sign(prev.y-vertex.y)*radius}
		exit := point{vertex.x + sign(next.x-vertex.x)*radius, vertex.y + sign(next.y-vertex.y)*radius}
		if i == 0 {
			out.move(entry.x, entry.y)
		} else {
			out.line(entry.x, entry.y)
		}
		out.curve(interpolate(entry, vertex, controlFraction), interpolate(exit, vertex, controlFraction), exit)
	}
	out.close()
}

func sign(x float64) float64 {
	if x == 0 {
		return 0
	}
	return math.Copysign(1, x)
}

func interpolate(from, to point, fraction float64) point {
	return point{from.x + (to.x-from.x)*fraction, from.y + (to.y-from.y)*fraction}
}

type layer struct {
	shape path
	paint color.NRGBA
	blend *gradient
}

func (g Generator) layers(matrix Matrix) []layer {
	n := matrix.Size()
	origins := [...]gridPoint{{0, 0}, {n - 7, 0}, {0, n - 7}}
	main := layer{paint: g.foreground, blend: g.gradient}
	appendModulePath(&main.shape, gridPoint{}, gridPoint{n, n}, func(x, y int) bool {
		for _, at := range origins {
			if x >= at.x && x < at.x+7 && y >= at.y && y < at.y+7 {
				return false
			}
		}
		return matrix.At(x, y)
	}, g.style, g.styleSize)

	custom := make([]layer, 0, len(origins)*2)
	for i, at := range origins {
		outer, inner := g.finderPaths(at)
		paint := g.eyes[i]
		if paint.set {
			custom = append(custom, layer{shape: outer, paint: paint.outer}, layer{shape: inner, paint: paint.inner})
		} else {
			main.shape = append(main.shape, outer...)
			main.shape = append(main.shape, inner...)
		}
	}
	return append([]layer{main}, custom...)
}

func (g Generator) finderPaths(at gridPoint) (outer, inner path) {
	style := g.style
	if g.eyeShape != EyeFollowsModule {
		style = Square
	}
	appendModulePath(&outer, at, gridPoint{at.x + 7, at.y + 7}, func(x, y int) bool {
		dx, dy := x-at.x, y-at.y
		return dx >= 0 && dx < 7 && dy >= 0 && dy < 7 && (dx == 0 || dx == 6 || dy == 0 || dy == 6)
	}, style, g.styleSize)
	if g.eyeShape == EyeCircle {
		inner.circle(float64(at.x)+3.5, float64(at.y)+3.5, 1.5)
		return outer, inner
	}
	min, max := gridPoint{at.x + 2, at.y + 2}, gridPoint{at.x + 5, at.y + 5}
	appendModulePath(&inner, min, max, func(x, y int) bool {
		return x >= min.x && x < max.x && y >= min.y && y < max.y
	}, style, g.styleSize)
	return outer, inner
}
