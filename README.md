# laravel-go-qrcode

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-qrcode/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-qrcode/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2044%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Generate styled QR codes in SVG, PNG and EPS for Go and Laravel for Go.

A port of [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode) to Laravel for Go. It aims to produce the same
output as the PHP package, and is tested against fixtures that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-qrcode
```

```go
package qrcode_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-qrcode"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(qrcode.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode) 4.2.0 (commit `916db7948ca6`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 50 | 25 | 25 | 0 | 44 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Automatic encoding can choose a different mask or a smaller QR version. The suite compares controlled matrices and checks automatic payloads independently.
- Shift-JIS accepts its common aliases and preserves Kanji or emits ECI for byte segments. Unknown encodings produce an option error, and ISO-8859-12 has no byte encoder. PHP's Shift-JIS defects are tracked in [Bacon #170](https://github.com/Bacon/BaconQrCode/pull/170) and [Bacon #172](https://github.com/Bacon/BaconQrCode/issues/172).
- Rendering takes native Go options and exposes the symbol matrix and writer output for custom consumers. Colors use Go's 0–255 opacity scale. Finder colors follow outer ring, then inner center. EPS requires opaque colors.
- PNG logos come from data or image values supplied by the application. The generator snapshots the logo and fits its exact aspect ratio inside the symbol. Logo requests for SVG and EPS return errors. `Size` is bounded and PNG requires at least one pixel per module.
- Typed payload builders validate phone numbers, coordinates and URI fields. Email uses percent escaping and CRLF body line endings, SMS uses an escaped body query, WiFi escapes delimiters and spells out boolean values, and Bitcoin uses exact decimal amounts and omits empty queries.

- Laravel for Go apps install the adapter explicitly and resolve the generator from the application context. Only the inline SVG helper returns trusted template markup. The PNG helper supplies an image data URI, and HTTP image responses carry bytes and the appropriate media type.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-qrcode` | `go.laravel.com` v0.2.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
18 tests · 44 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [simplesoftwareio/simple-qrcode](https://github.com/SimpleSoftwareIO/simple-qrcode). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
