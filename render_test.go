package qrcode

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	decoder "github.com/makiuchi-d/gozxing/qrcode"
)

func TestPNGDecodes(t *testing.T) {
	const payload = "https://example.test/ticket/42"
	for _, test := range []struct {
		name string
		opts []Option
	}{
		{name: "square"},
		{name: "dots", opts: []Option{ModuleStyle(Dot, 0.8), EyeStyle(EyeSquare)}},
		{name: "rounded", opts: []Option{ModuleStyle(Round, 0.7), EyeStyle(EyeCircle)}},
		{name: "gradient", opts: []Option{Gradient(color.NRGBA{A: 255}, color.NRGBA{B: 120, A: 255}, Diagonal)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := configured(t, append([]Option{Size(280), Margin(4)}, test.opts...)...)
			bitmap := pngImage(t, g, payload)
			binary, err := gozxing.NewBinaryBitmapFromImage(bitmap)
			if err != nil {
				t.Fatal(err)
			}
			result, err := decoder.NewQRCodeReader().Decode(binary, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := result.GetText(); got != payload {
				t.Fatalf("decoded %q, want %q", got, payload)
			}
		})
	}
}

func TestSquarePNGMatrixAndQuietZone(t *testing.T) {
	const text = "QR CODE"
	g := configured(t, Size(145), Margin(4))
	matrix, err := g.Encode(text)
	if err != nil {
		t.Fatal(err)
	}
	im := pngImage(t, g, text)
	if im.Bounds().Size() != (image.Point{X: 145, Y: 145}) {
		t.Fatalf("dimensions %v", im.Bounds())
	}
	for y := -4; y < matrix.Size()+4; y++ {
		for x := -4; x < matrix.Size()+4; x++ {
			red, _, _, _ := im.At((x+4)*5+2, (y+4)*5+2).RGBA()
			if (red < 0x8000) != matrix.At(x, y) {
				t.Fatalf("PNG module (%d,%d) disagrees with matrix", x, y)
			}
		}
	}
}

func TestFinderOuterAndInnerColors(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	g := configured(t, Size(145), Margin(4), EyeStyle(EyeCircle), EyeColor(TopLeft, red, blue))
	im := pngImage(t, g, "QR CODE")
	for _, sample := range []struct {
		x, y int
		want color.NRGBA
	}{
		{22, 22, red},
		{37, 37, blue},
		{27, 27, color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		if got := color.NRGBAModel.Convert(im.At(sample.x, sample.y)); got != sample.want {
			t.Errorf("at (%d,%d): %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

func TestVectorFormats(t *testing.T) {
	g := configured(t, Size(240), Margin(4), ModuleStyle(Round, 0.5), Gradient(
		color.NRGBA{A: 255}, color.NRGBA{B: 127, A: 255}, Radial,
	))
	svg, err := g.SVG("<text>&")
	if err != nil {
		t.Fatal(err)
	}
	var root struct{ XMLName xml.Name }
	if err := xml.Unmarshal(svg, &root); err != nil {
		t.Fatal(err)
	}
	if root.XMLName.Local != "svg" || !bytes.Contains(svg, []byte("<radialGradient")) || bytes.Contains(svg, []byte("<text>")) {
		t.Fatal("expected an SVG with generated gradient and no literal payload")
	}
	eps, err := g.EPS("<text>&")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(eps), "%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 240 240\n") ||
		!bytes.Contains(eps, []byte("/ShadingType 3")) {
		t.Fatal("expected EPS bounding box and radial shading")
	}
}

func TestLogoSnapshotsAndMerges(t *testing.T) {
	img := image.NewNRGBA(image.Rect(10, 10, 30, 20))
	red := color.NRGBA{R: 255, A: 255}
	draw.Draw(img, img.Bounds(), image.NewUniform(red), image.Point{}, draw.Src)
	g := configured(t, Size(220), Margin(4), ErrorCorrection(High), Logo(img, 0.2))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	out := pngImage(t, g, "LOGO")
	for _, at := range []image.Point{{88, 99}, {131, 120}, {110, 110}} {
		if got := color.NRGBAModel.Convert(out.At(at.X, at.Y)); got != red {
			t.Errorf("logo pixel at %v = %v", at, got)
		}
	}
	if got := color.NRGBAModel.Convert(out.At(87, 110)); got == red {
		t.Error("logo extends past its bounds")
	}
	if _, err := g.SVG("LOGO"); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("SVG logo error = %v", err)
	}
}

func TestInvalidInputAndOptions(t *testing.T) {
	for _, opt := range []Option{Size(0), Margin(-1), ErrorCorrection(4), Encoding("nonsense"), ModuleStyle(Dot, 0)} {
		if _, err := New(opt); !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("invalid option error = %v", err)
		}
	}
	var g Generator
	for _, test := range []struct {
		input  string
		target error
	}{
		{"", ErrInvalidPayload},
		{"\xff", ErrUnencodable},
		{"Asia 日本", ErrUnencodable},
		{strings.Repeat("x", 4000), ErrDataTooLong},
	} {
		if _, err := g.Encode(test.input); !errors.Is(err, test.target) {
			t.Errorf("input length %d: error %v, want %v", len(test.input), err, test.target)
		}
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }

func TestWriteToReturnsShortWrite(t *testing.T) {
	if err := (Generator{}).WriteTo(shortWriter{}, "QR", SVGFormat); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("WriteTo: got %v, want io.ErrShortWrite", err)
	}
}

func configured(t *testing.T, opts ...Option) Generator {
	t.Helper()
	g, err := New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func pngImage(t *testing.T, g Generator, text string) image.Image {
	t.Helper()
	data, err := g.PNG(text)
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestGradientDirections(t *testing.T) {
	from, to := color.NRGBA{A: 255}, color.NRGBA{R: 200, A: 255}
	for _, test := range []struct {
		kind       GradientType
		start, end image.Point
	}{
		{Vertical, image.Pt(50, 0), image.Pt(50, 100)},
		{Horizontal, image.Pt(0, 50), image.Pt(100, 50)},
		{Diagonal, image.Pt(0, 0), image.Pt(100, 100)},
		{InverseDiagonal, image.Pt(0, 100), image.Pt(100, 0)},
		{Radial, image.Pt(50, 50), image.Pt(100, 50)},
	} {
		source := gradientImage{
			gradient: gradient{from: from, to: to, kind: test.kind},
			bounds:   image.Rect(0, 0, 101, 101), side: 101,
		}
		if fade := source.At(test.start.X, test.start.Y).(color.NRGBA).R; fade > 3 {
			t.Errorf("gradient %d start red = %d, want near 0", test.kind, fade)
		}
		if fade := source.At(test.end.X, test.end.Y).(color.NRGBA).R; fade < 197 {
			t.Errorf("gradient %d end red = %d, want near 200", test.kind, fade)
		}
	}
}

func TestAlphaAndRasterDimensions(t *testing.T) {
	foreground := color.NRGBA{R: 200, B: 100, A: 128}
	g := configured(t, Size(211), Margin(4), Foreground(foreground), Background(color.NRGBA{}))
	im := pngImage(t, g, "QR CODE")
	if got := im.Bounds().Size(); got != (image.Point{X: 211, Y: 211}) {
		t.Errorf("PNG dimensions = %v", got)
	}
	if _, _, _, a := im.At(0, 0).RGBA(); a != 0 {
		t.Errorf("quiet zone alpha = %d, want zero", a)
	}
	if got := color.NRGBAModel.Convert(im.At(32, 32)).(color.NRGBA); got != foreground {
		t.Errorf("foreground = %v, want %v", got, foreground)
	}
	svg, err := g.SVG("QR CODE")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(svg, []byte(`fill="#c80064" fill-opacity="0.5019607843137255"`)) {
		t.Error("SVG lost foreground opacity")
	}
	if _, err := g.EPS("QR CODE"); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("EPS alpha error = %v", err)
	}
}

func TestFormatAndWriter(t *testing.T) {
	var g Generator
	if _, err := g.Generate("QR", Format(255)); !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("invalid format: %v", err)
	}
	var out bytes.Buffer
	if err := g.WriteTo(&out, "QR", PNGFormat); err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(&out)
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Size() != (image.Point{X: 100, Y: 100}) {
		t.Errorf("default size = %v", im.Bounds().Size())
	}
}

func TestLogoBytes(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 7, 5))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{G: 200, A: 255}), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	out := pngImage(t, configured(t, ErrorCorrection(High), LogoBytes(data.Bytes(), 0.2)), "LOGO")
	if c := color.NRGBAModel.Convert(out.At(50, 50)).(color.NRGBA); c.G != 200 {
		t.Errorf("merged pixel = %v", c)
	}
	if _, err := New(LogoBytes([]byte("not an image"), 0.2)); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("invalid bytes error = %v", err)
	}
}
