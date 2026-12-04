package qrcode

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

type helperFixture struct {
	Helper     string
	Args       []json.RawMessage
	Payload    string
	PayloadB64 []byte `json:"payload_b64"`
	Error      *struct{ Message string }
}

type oracleCase[T any] struct {
	ID  string
	Out T
}

func readCases[T any](t *testing.T, group string) []oracleCase[T] {
	t.Helper()
	data, err := os.ReadFile("testdata/conformance/" + group + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct{ Cases []oracleCase[T] }
	if err := json.Unmarshal(data, &oracle); err != nil {
		t.Fatal(err)
	}
	if len(oracle.Cases) == 0 {
		t.Fatalf("no PHP cases in %s", group)
	}
	return oracle.Cases
}

func TestOracleHelpers(t *testing.T) {
	// PHP outputs are preserved in the oracle. These cases intentionally
	// use unambiguous fields, decimal formatting, or standard URI escaping.
	differences := map[string]string{
		"btc-full":               "bitcoin:addr?amount=0.125&label=A%20%26%20B&message=hi%20there&r=https%3A%2F%2Fexample.test%2Freturn%3Fx%3D1",
		"btc-empty-query":        "bitcoin:addr",
		"email-fields":           "mailto:person@example.test?subject=Hi%20%26%20there&body=First%20line%0D%0ASecond",
		"geo-small":              "geo:0.00000001,-0.00000002",
		"sms-reserved-body":      "sms:+15550100?body=a%2Bb%20%26%20c%3F",
		"wifi-hidden-bool":       "WIFI:S:Cafe;H:true;",
		"wifi-visible-bool":      "WIFI:S:Cafe;H:false;",
		"wifi-delimiter-in-ssid": `WIFI:S:a\;P\:b;`,
		"wifi-reserved":          `WIFI:S:a\,b\:c\;d\"e\\f;P:p\;\:\\q;`,
	}
	for _, fixture := range readCases[helperFixture](t, "helpers") {
		t.Run(fixture.ID, func(t *testing.T) {
			f := fixture.Out
			got, err := helperFromFixture(t, f)
			if f.Error != nil || fixture.ID == "sms-body-only" {
				if !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("Payload: %v, want invalid payload", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if f.Payload != string(f.PayloadB64) {
				t.Fatal("PHP payload disagrees with its recorded bytes")
			}
			want := f.Payload
			if divergence, ok := differences[fixture.ID]; ok {
				if divergence == f.Payload {
					t.Fatal("recorded difference duplicates PHP output")
				}
				want = divergence
			}
			if got != want {
				t.Fatalf("payload = %q, want %q (PHP %q)", got, want, f.Payload)
			}
		})
	}
}

func helperFromFixture(t *testing.T, f helperFixture) (string, error) {
	t.Helper()
	switch f.Helper {
	case "email":
		return Email{
			To: argument[string](t, f.Args, 0), Subject: argument[*string](t, f.Args, 1),
			Body: argument[*string](t, f.Args, 2),
		}.Payload()
	case "phone":
		return PhoneNumber{Number: argument[string](t, f.Args, 0)}.Payload()
	case "sms":
		return SMS{Number: argument[string](t, f.Args, 0), Body: argument[*string](t, f.Args, 1)}.Payload()
	case "geo":
		return Geo{Latitude: argument[float64](t, f.Args, 0), Longitude: argument[float64](t, f.Args, 1)}.Payload()
	case "btc":
		opts := argument[struct{ Label, Message, ReturnAddress *string }](t, f.Args, 2)
		amt := argument[*json.Number](t, f.Args, 1)
		var amount *string
		if amt != nil {
			amount = new(amt.String())
		}
		return Bitcoin{
			Address: argument[string](t, f.Args, 0), Amount: amount, Label: opts.Label,
			Message: opts.Message, ReturnURL: opts.ReturnAddress,
		}.Payload()
	case "wifi":
		opts := argument[struct {
			SSID       string
			Encryption WiFiAuth
			Password   *string
			Hidden     json.RawMessage
		}](t, f.Args, 0)
		var hidden *bool
		if len(opts.Hidden) > 0 && string(opts.Hidden) != "null" {
			value, err := strconv.ParseBool(strings.Trim(string(opts.Hidden), "\""))
			if err != nil {
				t.Fatal(err)
			}
			hidden = &value
		}
		return WiFi{SSID: opts.SSID, Auth: opts.Encryption, Password: opts.Password, Hidden: hidden}.Payload()
	default:
		t.Fatalf("unhandled PHP helper %q", f.Helper)
		return "", nil
	}
}

func argument[T any](t *testing.T, args []json.RawMessage, index int) T {
	t.Helper()
	var value T
	if index < len(args) {
		if err := json.Unmarshal(args[index], &value); err != nil {
			t.Fatalf("decode argument %d: %v", index, err)
		}
	}
	return value
}

type renderingFixture struct {
	Input struct {
		Text, Format           string
		Size, Margin           *int
		Foreground, Background []int
		EyeColor               []int `json:"eye_color"`
	}
	Width, Height int
	Samples       [][]json.RawMessage `json:"samples_gd"`
	Error         *struct{ Message string }
}

func TestOracleRendering(t *testing.T) {
	for _, fixture := range readCases[renderingFixture](t, "render") {
		t.Run(fixture.ID, func(t *testing.T) {
			f := fixture.Out
			var opts []Option
			if f.Input.Size != nil {
				opts = append(opts, Size(*f.Input.Size))
			}
			if f.Input.Margin != nil {
				opts = append(opts, Margin(*f.Input.Margin))
			}
			if c := f.Input.Foreground; len(c) > 0 {
				opts = append(opts, Foreground(phpOptionColor(c)))
			}
			if c := f.Input.Background; len(c) > 0 {
				opts = append(opts, Background(phpOptionColor(c)))
			}
			if c := f.Input.EyeColor; len(c) == 7 {
				opts = append(opts, EyeColor(Eye(c[0]), phpOptionColor(c[1:4]), phpOptionColor(c[4:7])))
			}
			g := configured(t, opts...)
			formats := map[string]Format{"svg": SVGFormat, "png": PNGFormat, "eps": EPSFormat}
			format, ok := formats[f.Input.Format]
			if !ok {
				format = Format(255)
			}
			data, err := g.Generate(f.Input.Text, format)
			if f.Error != nil {
				if !errors.Is(err, ErrInvalidOption) {
					t.Fatalf("Generate = %v, want invalid format error", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			switch format {
			case SVGFormat:
				var doc struct {
					XMLName xml.Name `xml:"svg"`
					Width   int      `xml:"width,attr"`
					Height  int      `xml:"height,attr"`
				}
				if err := xml.Unmarshal(data, &doc); err != nil {
					t.Fatal(err)
				}
				if doc.Width != f.Width || doc.Height != f.Height {
					t.Fatalf("SVG = %dx%d, PHP = %dx%d", doc.Width, doc.Height, f.Width, f.Height)
				}
			case EPSFormat:
				bounds := fmt.Sprintf("%%%%BoundingBox: 0 0 %d %d\n", f.Width, f.Height)
				if !bytes.Contains(data, []byte(bounds)) {
					t.Fatalf("EPS lacks PHP bounding box %q", bounds)
				}
			case PNGFormat:
				checkPHPPixels(t, data, f)
			}
		})
	}
}

func phpOptionColor(c []int) color.NRGBA {
	alpha := uint8(255)
	if len(c) == 4 {
		alpha = uint8(math.Round(float64(c[3]) * 255 / 100))
	}
	return color.NRGBA{R: uint8(c[0]), G: uint8(c[1]), B: uint8(c[2]), A: alpha}
}

func checkPHPPixels(t *testing.T, data []byte, f renderingFixture) {
	t.Helper()
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Dx() != f.Width || im.Bounds().Dy() != f.Height {
		t.Fatalf("PNG dimensions = %v, PHP = %dx%d", im.Bounds().Size(), f.Width, f.Height)
	}
	for _, s := range f.Samples {
		x, y := argument[int](t, s, 0), argument[int](t, s, 1)
		rgba := argument[[4]uint8](t, s, 2)
		want := color.NRGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: uint8(math.Round(float64(127-rgba[3]) * 255 / 127))}
		got := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
		if got.R != want.R || got.G != want.G || got.B != want.B ||
			math.Abs(float64(got.A)-float64(want.A)) > 2 {
			t.Errorf("pixel (%d,%d) = %v, PHP = %v allowing GD alpha quantization", x, y, got, want)
		}
	}
}
