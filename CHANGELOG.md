# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-qrcode@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.2.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-qrcode@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.3.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Before, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.1.1
    go.laravel.com v0.2.0
)
```

Upgrade both modules together:

```sh
go get github.com/bowerbird-si/laravel-go-qrcode@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

After, in `go.mod`:

```text
require (
    github.com/bowerbird-si/laravel-go-qrcode v0.2.0
    go.laravel.com v0.3.0
)
```

No changes to calls to this package are needed.

## [0.1.1] - 2026-12-06

### Added

- Build EPC069-12 SEPA credit transfer payloads with `SEPATransfer` and render payment QR codes at error correction level M with `Generator.GenerateSEPA()`.

## [0.1.0] - 2026-12-04

### Added

- Generate SVG, PNG and EPS QR codes with configurable encoding, error correction, styling and PNG logos.
- Encode email, phone, SMS, geographic coordinates, WiFi and Bitcoin payloads.
- Render Laravel for Go responses and template markup through the Laravel adapter.
- Verify parity against 74 shared PHP fixtures and document intentional differences.

[Unreleased]: https://github.com/bowerbird-si/laravel-go-qrcode/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/bowerbird-si/laravel-go-qrcode/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/bowerbird-si/laravel-go-qrcode/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/bowerbird-si/laravel-go-qrcode/releases/tag/v0.1.0
