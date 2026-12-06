package qrcode_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-qrcode"
)

func sampleLogoPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 37, G: 99, B: 235, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode sample logo: %v", err)
	}
	return buf.Bytes()
}

func TestCookbookBrandedLogoPNG(t *testing.T) {
	logoPNG := sampleLogoPNG(t)
	g, err := qrcode.New(
		qrcode.Size(360),
		qrcode.Margin(4),
		qrcode.ErrorCorrection(qrcode.High),
		qrcode.ModuleStyle(qrcode.Round, 0.5),
		qrcode.EyeStyle(qrcode.EyeCircle),
		qrcode.EyeColor(
			qrcode.TopLeft,
			color.NRGBA{R: 15, G: 23, B: 42, A: 255},
			color.NRGBA{R: 37, G: 99, B: 235, A: 255},
		),
		qrcode.Gradient(
			color.NRGBA{R: 30, G: 64, B: 175, A: 255},
			color.NRGBA{R: 124, G: 58, B: 237, A: 255},
			qrcode.Diagonal,
		),
		qrcode.LogoBytes(logoPNG, 0.2),
	)
	if err != nil {
		t.Fatalf("qrcode.New failed: %v", err)
	}

	pngBytes, err := g.PNG("https://example.test/brand")
	if err != nil {
		t.Fatalf("PNG render failed: %v", err)
	}
	if !bytes.HasPrefix(pngBytes, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatalf("expected PNG signature")
	}
}

func TestCookbookWiFiAndStructuredPayloads(t *testing.T) {
	password := "coffee:2026;guest"
	hidden := false
	payload, err := qrcode.WiFi{
		SSID:     "Studio;Guest",
		Auth:     qrcode.WiFiWPA,
		Password: &password,
		Hidden:   &hidden,
	}.Payload()
	if err != nil {
		t.Fatalf("WiFi.Payload failed: %v", err)
	}

	g, err := qrcode.New(
		qrcode.Size(240),
		qrcode.Margin(4),
		qrcode.Encoding("UTF-8"),
		qrcode.ErrorCorrection(qrcode.Medium),
	)
	if err != nil {
		t.Fatalf("qrcode.New failed: %v", err)
	}
	svg, err := g.SVG(payload)
	if err != nil || !strings.HasPrefix(string(svg), "<svg ") {
		t.Fatalf("SVG failed: %v", err)
	}
	pngSrc, err := g.DataURI(payload, qrcode.PNGFormat)
	if err != nil || !strings.HasPrefix(pngSrc, "data:image/png;base64,") {
		t.Fatalf("DataURI failed: %v", err)
	}

	subject := "Invoice 1042"
	body := "Line 1\nLine 2"
	if mailText, err := (qrcode.Email{
		Subject: &subject,
		Body:    &body,
	}).Payload(); err != nil || !strings.Contains(mailText, "subject=Invoice%201042") {
		t.Fatalf("Email.Payload = %q, %v", mailText, err)
	}

	if callText, err := (qrcode.PhoneNumber{Number: "+32 9 123 45 67"}).Payload(); err != nil || callText != "tel:+32-9-123-45-67" {
		t.Fatalf("PhoneNumber.Payload = %q, %v", callText, err)
	}

	smsBody := "Arriving at 8"
	if smsText, err := (qrcode.SMS{Number: "+32 9 123 45 67", Body: &smsBody}).Payload(); err != nil || !strings.Contains(smsText, "body=Arriving%20at%208") {
		t.Fatalf("SMS.Payload = %q, %v", smsText, err)
	}

	if geoText, err := (qrcode.Geo{Latitude: 51.0543, Longitude: 3.7174}).Payload(); err != nil || geoText != "geo:51.0543,3.7174" {
		t.Fatalf("Geo.Payload = %q, %v", geoText, err)
	}

	amount := "0.0025"
	label := "Coffee"
	if btcText, err := (qrcode.Bitcoin{
		Address: "bc1qexampleaddress",
		Amount:  &amount,
		Label:   &label,
	}).Payload(); err != nil || !strings.HasPrefix(btcText, "bitcoin:bc1qexampleaddress?") {
		t.Fatalf("Bitcoin.Payload = %q, %v", btcText, err)
	}
}

func TestCookbookCustomMatrixRenderer(t *testing.T) {
	g, err := qrcode.New(qrcode.ErrorCorrection(qrcode.Medium))
	if err != nil {
		t.Fatalf("qrcode.New failed: %v", err)
	}
	m, err := g.Encode("HI")
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	var buf strings.Builder
	for y := 0; y < m.Size(); y++ {
		for x := 0; x < m.Size(); x++ {
			if m.At(x, y) {
				buf.WriteString("##")
			} else {
				buf.WriteString("  ")
			}
		}
		buf.WriteByte('\n')
	}
	if lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n"); len(lines) != m.Size() {
		t.Fatalf("got %d lines, want %d", len(lines), m.Size())
	}
}
