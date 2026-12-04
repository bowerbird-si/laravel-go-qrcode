# laravel-go-qrcode

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-qrcode/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-qrcode/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2074%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Generate QR codes as SVG, PNG or EPS from Go, with module styles, eye shapes, colors, gradients and PNG
logos. A `laravelqr` subpackage adds a response helper and `qrcode` and `qrcodeSrc` view functions for
Laravel for Go.

A port of [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode) 4.2.0 to
Laravel for Go. Its tests compare the output with fixtures that the PHP package generates.

**Status:** pre-release. Install from the main branch.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-qrcode@main
```

```go
package qrcode_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-qrcode"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	g, err := qrcode.New(qrcode.Size(200), qrcode.Margin(4))
	if err != nil {
		log.Fatal(err)
	}

	svg, err := g.SVG("https://example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(string(svg), `<svg xmlns="http://www.w3.org/2000/svg" width="200"`))

	src, err := g.DataURI("https://example.com", qrcode.PNGFormat)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(src, "data:image/png;base64,"))
	// Output:
	// true
	// true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

In a Laravel for Go app, list the package and render a code in a view:

```go
qr, err := laravelqr.New(qrcode.Size(240))
if err != nil {
	log.Fatal(err)
}
laravel.Run(laravel.Options{
	Packages: []laravel.Package{qr},
	// Routes, Views, …
})
```

```html
{{ qrcode .TicketURL }}
<img src="{{ qrcodeSrc .TicketURL }}" alt="Ticket QR code">
```

See [Laravel for Go](docs/laravel.md) for responses and email.

## PHP parity

<!-- kit:parity -->
Follows [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode) 4.2.0 (commit `916db7948ca6`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 50 | 24 | 26 | 0 | 74 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- `New` and `With` validate typed options. Choose an output format at render time. Pass an open `io.Writer` to `WriteTo` to save a file.
- The automatic encoder may choose a different mask or smaller QR version. Tests check the payload and compare exact modules at controlled settings.
- Go checks encoding names during configuration and normalizes Shift-JIS aliases. Kanji works in Kanji mode, and mixed Shift-JIS uses ECI 20 in byte mode. ISO-8859-12 can only use numeric or alphanumeric modes, which skip byte transcoding. [Bacon #170](https://github.com/Bacon/BaconQrCode/pull/170) · [Bacon #172](https://github.com/Bacon/BaconQrCode/issues/172)
- Colors use Go's 0–255 opacity scale. Give the outer finder color first and the inner color second. EPS requires opaque colors.
- PNG logos come from file bytes or an image supplied by the app. A generator snapshots the logo and preserves its aspect ratio. A logo with an SVG or EPS request returns an option error.
- Render size is bounded to 4096 pixels per side. PNG requires at least one pixel per module.
- `Encode` exposes a read-only matrix for custom drawing. Format, style, eye and fill configuration use native Go options.
- Payload helpers return typed-validation errors and build text for any renderer. Email escapes spaces and normalizes line endings. Geo coordinates use plain decimals. SMS uses an escaped body query and requires a recipient. WiFi escapes field delimiters and spells out boolean values. Bitcoin accepts an exact decimal amount and omits the question mark for an empty query. [Simple QrCode #169](https://github.com/SimpleSoftwareIO/simple-qrcode/issues/169) · [Simple QrCode #333](https://github.com/SimpleSoftwareIO/simple-qrcode/issues/333)
- Laravel apps register the adapter explicitly and resolve the generator through the application context. Inline SVG is generated as trusted markup, while PNG and EPS responses carry bytes and the appropriate media type.

## Installation and configuration

See the [guide](docs/index.md): [options and styles](docs/options.md), [payloads](docs/payloads.md),
[Laravel for Go](docs/laravel.md) and [migrating from PHP](docs/migrating-from-php.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-qrcode` | `go.laravel.com` v0.2.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
21 tests · 74 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Bug reports, failing test cases, documentation fixes and features are welcome, including AI-assisted contributions. Run `scripts/kit ci` and describe what you checked in the pull request. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

Based on [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode) (MIT). QR
encoding uses [krobertson/go-qr](https://github.com/krobertson/go-qr), and the tests scan output with
[makiuchi-d/gozxing](https://github.com/makiuchi-d/gozxing). Licence notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status is active. The package is available from the main branch under the [MIT licence](LICENSE).

Community package, not affiliated with Laravel.
