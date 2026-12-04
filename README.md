# laravel-go-qrcode

<!-- kit:badges -->
[![CI](https://github.com/bowerbird-si/laravel-go-qrcode/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/bowerbird-si/laravel-go-qrcode/actions/workflows/ci.yml)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-blue)](#compatibility)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue)](LICENSE)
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
| partial | 50 | 0 | 0 | 50 | 44 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

None yet. Every deliberate difference is listed here, with its reason.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-qrcode` | none | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
2 tests · 44 PHP fixtures (counted by `kit readme`)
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
