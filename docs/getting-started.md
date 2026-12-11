# Getting started

Install the module, create a generator and render your first QR code as SVG, PNG or EPS.

This module needs Go 1.27. The `laravelqr` adapter needs `go.laravel.com` v0.3.0.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-qrcode@v0.2.0
```

Create a generator, then render text in the format you need:

```go
g, err := qrcode.New(qrcode.Size(200), qrcode.Margin(4))
if err != nil {
	return err
}

svgBytes, err := g.SVG("https://example.com") // check err; image/svg+xml
pngBytes, err := g.PNG("https://example.com") // check err; image/png
epsBytes, err := g.EPS("https://example.com") // check err; application/postscript
```

`Generate(text, format)` does the same with a `qrcode.Format` value (`SVGFormat`, `PNGFormat`,
`EPSFormat`), and `format.ContentType()` gives its MIME type:

```go
format := qrcode.PNGFormat
raw, err := g.Generate("https://example.test/", format)
if err != nil {
	return err
}
fmt.Printf("%s (%d bytes)\n", format.ContentType(), len(raw))
```

## Use with Laravel for Go

Register `laravelqr.New(...)` in `laravel.Options.Packages` to get `{{ qrcode .URL }}` (inline SVG), `{{ qrcodeSrc .URL }}` (PNG data URI) and `laravelqr.Response(ctx, text, format)` HTTP responses:

```go
qr, err := laravelqr.New(qrcode.Size(200), qrcode.Margin(4), qrcode.Encoding("UTF-8"))
if err != nil {
	return err
}
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{qr},
})
```

See [Laravel for Go](laravel.md) for route responses, email attachments and per-call template overrides.

## Save to a file

```go
f, err := os.Create("ticket.svg")
if err != nil {
	return err
}
defer f.Close()
err = g.WriteTo(f, "https://example.com", qrcode.SVGFormat)
```

`WriteTo` accepts any `io.Writer`, such as an HTTP response or a buffer. For a small file,
`os.WriteFile("ticket.png", png, 0o644)` works too.

## Embed in HTML

`DataURI` returns a base64 `data:` URI for SVG or PNG, for use in an image source attribute.

```go
src, err := g.DataURI("https://example.com", qrcode.PNGFormat)
// data:image/png;base64,iVBOR…
```

## Reuse and override

A `Generator` is a value. `With` returns a copy with more options applied, and leaves the original
untouched, so you can share one configured generator:

```go
base, _ := qrcode.New(qrcode.Size(200))
large, err := base.With(qrcode.Size(600))
```

The zero value `qrcode.Generator{}` uses the defaults: 100 pixels, no margin, error correction level L,
ISO-8859-1, black on white, square modules. These match PHP.

## Errors

| Error | When |
| --- | --- |
| `qrcode.ErrInvalidOption` | An option value is out of range, or options don't fit the format (a logo with SVG, transparent colors with EPS) |
| `qrcode.ErrInvalidPayload` | The text is empty, or a payload helper got an invalid field |
| `qrcode.ErrUnencodable` | The text has characters the chosen encoding can't represent |
| `qrcode.ErrDataTooLong` | The text doesn't fit in a QR code at the chosen error correction level |

Check them with `errors.Is`.

## Next steps

- Configure colors, module and eye styles, gradients, encoding and logos in [Options and styles](options.md).
- Build Wi-Fi, email, SMS, phone, geo and Bitcoin payloads in [Payloads](payloads.md).
- Copy tested examples from the [Cookbook](cookbook.md).
