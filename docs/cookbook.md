# Cookbook

Complete, tested Go recipes for styled PNG codes with centered logos, guest Wi-Fi cards, Laravel HTTP responses and view overrides, structured payment/contact payloads and custom matrix renderers.

Runnable versions of these recipes are verified by `go test ./...` in `cookbook_test.go` and `laravelqr/cookbook_test.go`.

## Branded PNG with gradient, custom eyes and centered logo

Combine `ModuleStyle`, `EyeStyle`, `EyeColor`, `Gradient`, `ErrorCorrection(qrcode.High)` and `LogoBytes` (or `Logo` for an already decoded `image.Image`) to produce a branded PNG code.

```go
logoPNG, err := os.ReadFile("resources/logo.png")
if err != nil {
	return err
}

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
	return err
}

pngBytes, err := g.PNG("https://example.test/brand")
if err != nil {
	return err
}
```

`EyeColor` takes the outer ring color first and the inner center color second; explicit eye colors stay intact when a `Gradient` replaces the main foreground. Always use `qrcode.High` with a logo and scan the printed size to confirm the logo does not obscure too many modules.

## Guest Wi-Fi card

Build a validated WPA Wi-Fi payload and render both a scalable SVG and a scannable PNG data URI using UTF-8 encoding.

```go
password := "coffee:2026;guest"
hidden := false
payload, err := qrcode.WiFi{
	SSID:     "Studio;Guest",
	Auth:     qrcode.WiFiWPA,
	Password: &password,
	Hidden:   &hidden,
}.Payload()
if err != nil {
	return err
}

g, err := qrcode.New(
	qrcode.Size(240),
	qrcode.Margin(4),
	qrcode.Encoding("UTF-8"),
	qrcode.ErrorCorrection(qrcode.Medium),
)
if err != nil {
	return err
}

svg, err := g.SVG(payload)
if err != nil {
	return err
}
pngSrc, err := g.DataURI(payload, qrcode.PNGFormat)
if err != nil {
	return err
}
```

Delimiters (`\`, `;`, `,`, `:`, `"`) in `SSID` and `Password` are escaped automatically. Use `qrcode.WiFiSAE` for WPA3 networks or `qrcode.WiFiNoPassword` for open networks.

## Serve PNG and EPS responses in Laravel for Go

Install `laravelqr.New(...)` with 240-pixel, 4-module-margin, UTF-8 defaults, serve format-specific routes via `laravelqr.Response`, and reuse `laravelqr.From(r.Context())` to generate PNG bytes (for example to attach inline as shown in [Laravel for Go](laravel.md#in-email)).

```go
pkg, err := laravelqr.New(
	qrcode.Size(240),
	qrcode.Margin(4),
	qrcode.Encoding("UTF-8"),
)
if err != nil {
	return err
}

// Inside your web routes:
router.Get("/tickets/42.png", func(r *web.Request) *web.Response {
	resp, err := laravelqr.Response(
		r.Context(),
		"https://example.test/tickets/42",
		qrcode.PNGFormat,
		qrcode.Size(320),
	)
	if err != nil {
		return web.Fail(err)
	}
	return resp
})

// Generating raw PNG bytes inside a handler:
pngBytes, err := laravelqr.From(r.Context()).PNG("https://example.test/tickets/42")
if err != nil {
	return err
}
```

Do not attach `qrcode.Logo` or `qrcode.LogoBytes` to `laravelqr.New(...)` if your application also renders inline SVG with `{{ qrcode ... }}` in views. Pass the logo option only to `qrcodeSrc`, `laravelqr.Response(..., qrcode.PNGFormat, ...)` or `laravelqr.From(r.Context()).With(...)`.

## Per-code styling overrides in a Laravel view

Keep size 240, margin 4 and UTF-8 as app defaults on `laravelqr.New`, and pass extra `qrcode.Option` values through template data for one-off colors, sizes or PNG logos.

```go
logoPNG, err := os.ReadFile("resources/logo.png")
if err != nil {
	return web.Fail(err)
}

return web.View("badge", map[string]any{
	"URL":     "https://example.test/check-in/42",
	"Rounded": qrcode.ModuleStyle(qrcode.Round, 0.5),
	"Logo":    qrcode.LogoBytes(logoPNG, 0.2),
})
```

```html
<div class="qr-svg">{{ qrcode .URL .Rounded }}</div>
<img src="{{ qrcodeSrc .URL .Logo }}" alt="Branded check-in QR">
```

`qrcode` emits trusted `template.HTML` SVG markup, while `qrcodeSrc` emits a `template.URL` PNG data URI that accepts PNG-only options such as `qrcode.LogoBytes`.

## SEPA invoice payment QR code (EPC069-12)

**Goal:** Render an EPC069-12 SEPA credit transfer QR code on an invoice, using raw UTF-8 and error correction level M as required by the EPC standard, with either a structured reference (such as a Belgian OGM/VCS) or a plain remittance note.

**Setup:** Requires `laravel-go-qrcode@v0.1.1`. Pair with `laravel-go-iban` and `laravel-go-ogm` if you also want to validate IBANs and generate OGM references in the same handler.

```go
g, err := qrcode.New(qrcode.Size(385), qrcode.Margin(4))
if err != nil {
	return err
}

// Structured payment reference (e.g. Belgian OGM/VCS or ISO 11649 RF):
png, err := g.GenerateSEPA(qrcode.SEPATransfer{
	Beneficiary:         "Example Shop",
	IBAN:                "BE59000000012326",
	Amount:              new("12.34"),
	StructuredReference: "+++000/0000/12326+++",
}, qrcode.PNGFormat)
if err != nil {
	return err
}

// Or a plain invoice note instead of a structured reference:
notePNG, err := g.GenerateSEPA(qrcode.SEPATransfer{
	Beneficiary:    "Café Test",
	IBAN:           "BE59000000012326",
	Amount:         new("12.34"),
	RemittanceText: "Invoice 123",
}, qrcode.PNGFormat)
if err != nil {
	return err
}
```

**How it works and pitfalls:**
- `GenerateSEPA` overrides only the generator's `Encoding` (raw UTF-8) and `ErrorCorrection` (`Medium`) while preserving your configured `Size`, `Margin`, colors, and styling.
- Pass `Amount` as a plain decimal string without `"EUR"` (from `"0.01"` to `"999999999.99"`, up to two fractional digits), or leave it `nil` for an open amount.
- Set either `StructuredReference` or `RemittanceText`, never both; setting both or exceeding the 331 UTF-8 byte ceiling returns `qrcode.ErrInvalidPayload`. See [SEPA credit transfers](payloads.md#sepa-credit-transfers) and [Payment data](security.md#payment-data).

## Contact, SMS, location and Bitcoin payment payloads

Each structured payload validates its inputs and returns `qrcode.ErrInvalidPayload` on invalid fields:

```go
subject := "Invoice 1042"
body := "Line 1\nLine 2"
mailText, err := qrcode.Email{
	Subject: &subject,
	Body:    &body,
}.Payload() // check err

callText, err := qrcode.PhoneNumber{Number: "+32 9 123 45 67"}.Payload() // check err

smsBody := "Arriving at 8"
smsText, err := qrcode.SMS{Number: "+32 9 123 45 67", Body: &smsBody}.Payload() // check err

geoText, err := qrcode.Geo{Latitude: 51.0543, Longitude: 3.7174}.Payload() // check err

amount := "0.0025"
label := "Coffee"
btcText, err := qrcode.Bitcoin{
	Address: "bc1qexampleaddress",
	Amount:  &amount,
	Label:   &label,
}.Payload() // check err
```

Optional pointer fields left `nil` are omitted (with no trailing `?` when all query parameters are unset). `Bitcoin` accepts a non-negative decimal string with at most eight fractional places and checks nonempty ASCII alphanumeric characters without checksum validation, so validate untrusted wallet addresses separately.

## Custom renderer using the read-only `Matrix`

Call `g.Encode(text)` when you want to draw QR modules onto a terminal, PDF or custom graphics canvas:

```go
g, err := qrcode.New(qrcode.ErrorCorrection(qrcode.Medium))
if err != nil {
	return err
}

m, err := g.Encode("HI")
if err != nil {
	return err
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
```

`m.Size()` excludes the quiet zone, so draw your own four-module margin around the matrix. `m.At(x, y)` returns `false` for out-of-bounds coordinates.

## Next steps

- Review all styling options, bounds and encodings in [Options and styles](options.md).
- Look up sentinel errors and subtle edge cases in [Troubleshooting](troubleshooting.md).
