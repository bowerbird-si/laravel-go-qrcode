package qrcode

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"

	imagedraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// Format selects a rendered output type.
type Format uint8

const (
	// SVGFormat writes an SVG document, the default in PHP.
	SVGFormat Format = iota
	// PNGFormat writes a PNG image.
	PNGFormat
	// EPSFormat writes an encapsulated PostScript document.
	EPSFormat
)

// ContentType returns the format's MIME type, or an empty string for invalid formats.
func (f Format) ContentType() string {
	switch f {
	case SVGFormat:
		return "image/svg+xml"
	case PNGFormat:
		return "image/png"
	case EPSFormat:
		return "application/postscript"
	default:
		return ""
	}
}

// SVG renders an SVG document, equivalent to PHP generate with format svg.
func (g Generator) SVG(text string) ([]byte, error) {
	return g.Generate(text, SVGFormat)
}

// PNG renders a PNG image, equivalent to PHP generate with format png.
func (g Generator) PNG(text string) ([]byte, error) {
	return g.Generate(text, PNGFormat)
}

// EPS renders an encapsulated PostScript document, equivalent to PHP generate with format eps.
func (g Generator) EPS(text string) ([]byte, error) {
	return g.Generate(text, EPSFormat)
}

// Generate renders text in the chosen format, equivalent to PHP generate.
func (g Generator) Generate(text string, format Format) ([]byte, error) {
	g = g.defaults()
	if err := g.validateFormat(format); err != nil {
		return nil, err
	}
	matrix, err := g.Encode(text)
	if err != nil {
		return nil, err
	}
	return g.renderMatrix(matrix, format)
}

func (g Generator) renderMatrix(matrix Matrix, format Format) ([]byte, error) {
	var out bytes.Buffer
	switch format {
	case SVGFormat:
		g.writeSVG(&out, matrix)
	case EPSFormat:
		g.writeEPS(&out, matrix)
	case PNGFormat:
		raster, err := g.raster(matrix)
		if err != nil {
			return nil, err
		}
		if err := png.Encode(&out, raster); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}

// WriteTo renders to a caller-supplied writer and propagates write errors.
func (g Generator) WriteTo(w io.Writer, text string, format Format) error {
	data, err := g.Generate(text, format)
	if err != nil {
		return err
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

// DataURI renders a PNG or SVG and returns its base64 data URI.
func (g Generator) DataURI(text string, format Format) (string, error) {
	if format != SVGFormat && format != PNGFormat {
		return "", fmt.Errorf("%w: data URIs require SVG or PNG", ErrInvalidOption)
	}
	data, err := g.Generate(text, format)
	if err != nil {
		return "", err
	}
	return "data:" + format.ContentType() + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (g Generator) validateFormat(format Format) error {
	if format.ContentType() == "" {
		return fmt.Errorf("%w: invalid output format", ErrInvalidOption)
	}
	if g.logo != nil && format != PNGFormat {
		return fmt.Errorf("%w: logos require PNG output", ErrInvalidOption)
	}
	if format != EPSFormat {
		return nil
	}
	if g.background.A != 255 || (g.gradient == nil && g.foreground.A != 255) ||
		(g.gradient != nil && (g.gradient.from.A != 255 || g.gradient.to.A != 255)) {
		return fmt.Errorf("%w: EPS requires opaque colors", ErrInvalidOption)
	}
	for _, eye := range g.eyes {
		if eye.set && (eye.outer.A != 255 || eye.inner.A != 255) {
			return fmt.Errorf("%w: EPS requires opaque colors", ErrInvalidOption)
		}
	}
	return nil
}

func (g Generator) raster(matrix Matrix) (*image.NRGBA, error) {
	moduleSize := float64(g.size) / float64(matrix.Size()+2*g.margin)
	if moduleSize < 1 {
		return nil, fmt.Errorf("%w: PNG needs at least one pixel per module at this size and margin", ErrInvalidOption)
	}
	bounds := image.Rect(0, 0, g.size, g.size)
	result := image.NewNRGBA(bounds)
	draw.Draw(result, bounds, image.NewUniform(g.background), image.Point{}, draw.Src)
	for _, layer := range g.layers(matrix) {
		rasterizer := vector.NewRasterizer(g.size, g.size)
		position := func(p point) (float32, float32) {
			return float32((p.x + float64(g.margin)) * moduleSize), float32((p.y + float64(g.margin)) * moduleSize)
		}
		for _, op := range layer.shape {
			x, y := position(op.end)
			switch op.kind {
			case 'M':
				rasterizer.MoveTo(x, y)
			case 'L':
				rasterizer.LineTo(x, y)
			case 'C':
				x1, y1 := position(op.control1)
				x2, y2 := position(op.control2)
				rasterizer.CubeTo(x1, y1, x2, y2, x, y)
			case 'Z':
				rasterizer.ClosePath()
			}
		}
		var source image.Image = image.NewUniform(layer.paint)
		if layer.blend != nil {
			source = gradientImage{
				gradient: *layer.blend, bounds: bounds,
				margin: float64(g.margin) * moduleSize, side: float64(matrix.Size()) * moduleSize,
			}
		}
		rasterizer.Draw(result, bounds, source, image.Point{})
	}
	if g.logo != nil {
		g.logo.composite(result, moduleSize*float64(matrix.Size()))
	}
	return result, nil
}

type gradientImage struct {
	gradient
	bounds       image.Rectangle
	margin, side float64
}

func (g gradientImage) ColorModel() color.Model { return color.NRGBAModel }
func (g gradientImage) Bounds() image.Rectangle { return g.bounds }
func (g gradientImage) At(x, y int) color.Color {
	px := (float64(x) + 0.5 - g.margin) / g.side
	py := (float64(y) + 0.5 - g.margin) / g.side
	var fraction float64
	switch g.kind {
	case Vertical:
		fraction = py
	case Horizontal:
		fraction = px
	case Diagonal:
		fraction = (px + py) / 2
	case InverseDiagonal:
		fraction = (px + 1 - py) / 2
	case Radial:
		fraction = math.Hypot(px-0.5, py-0.5) * 2
	}
	fraction = max(0, min(1, fraction))
	mix := func(from, to uint8) uint8 {
		return uint8(math.Round(float64(from) + (float64(to)-float64(from))*fraction))
	}
	return color.NRGBA{R: mix(g.from.R, g.to.R), G: mix(g.from.G, g.to.G), B: mix(g.from.B, g.to.B), A: mix(g.from.A, g.to.A)}
}

const maxLogoBytes = 16 << 20

type logo struct {
	image    *image.NRGBA
	fraction float64
}

// Logo adds a centered logo to PNG output, equivalent to PHP merge.
// Fraction sets the logo's maximum width relative to the output, typically 0.2.
// The option snapshots the image and can be reused across generators.
func Logo(source image.Image, fraction float64) Option {
	if err := validateLogo(source, fraction); err != nil {
		return invalidLogo(err)
	}
	clone := image.NewNRGBA(image.Rect(0, 0, source.Bounds().Dx(), source.Bounds().Dy()))
	draw.Draw(clone, clone.Bounds(), source, source.Bounds().Min, draw.Src)
	return func(g *Generator) error {
		g.logo = &logo{image: clone, fraction: fraction}
		return nil
	}
}

// LogoBytes decodes PNG, JPEG or the first frame of a GIF, equivalent to PHP mergeString.
func LogoBytes(data []byte, fraction float64) Option {
	if len(data) > maxLogoBytes {
		return invalidLogo(fmt.Errorf("%w: logo file exceeds %d bytes", ErrInvalidOption, maxLogoBytes))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return invalidLogo(fmt.Errorf("%w: decode logo header: %v", ErrInvalidOption, err))
	}
	switch format {
	case "png", "jpeg", "gif":
	default:
		return invalidLogo(fmt.Errorf("%w: unsupported logo format %q", ErrInvalidOption, format))
	}
	if err := validateLogoBounds(cfg.Width, cfg.Height); err != nil {
		return invalidLogo(err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return invalidLogo(fmt.Errorf("%w: decode logo: %v", ErrInvalidOption, err))
	}
	return Logo(img, fraction)
}

func invalidLogo(err error) Option {
	return func(*Generator) error { return err }
}

func validateLogo(img image.Image, fraction float64) error {
	if math.IsNaN(fraction) || fraction <= 0 || fraction > 1 {
		return fmt.Errorf("%w: logo fraction must be greater than zero and at most one", ErrInvalidOption)
	}
	if img == nil {
		return fmt.Errorf("%w: logo is nil", ErrInvalidOption)
	}
	return validateLogoBounds(img.Bounds().Dx(), img.Bounds().Dy())
}

func validateLogoBounds(w, h int) error {
	if w <= 0 || h <= 0 || w > MaxSize || h > MaxSize {
		return fmt.Errorf("%w: invalid logo dimensions", ErrInvalidOption)
	}
	return nil
}

func (l *logo) composite(dst *image.NRGBA, symbolSide float64) {
	bounds := dst.Bounds()
	side := float64(bounds.Dx())
	w, h := float64(l.image.Bounds().Dx()), float64(l.image.Bounds().Dy())
	scale := min(min(side*l.fraction, symbolSide)/w, symbolSide/h)
	width, height := int(w*scale), int(h*scale)
	left, top := (bounds.Dx()-width)/2, (bounds.Dy()-height)/2
	area := image.Rect(left, top, left+width, top+height)
	if !area.Empty() {
		imagedraw.BiLinear.Scale(dst, area, l.image, l.image.Bounds(), draw.Over, nil)
	}
}
