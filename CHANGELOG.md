# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Added

- Build EPC069-12 SEPA credit transfer payloads with `SEPATransfer` and render payment QR codes at level M with `GenerateSEPA`.

## [0.1.0] - 2026-12-04

### Added

- Generate SVG, PNG and EPS QR codes with configurable encoding, error correction, styling and PNG logos.
- Encode email, phone, SMS, geographic coordinates, WiFi and Bitcoin payloads.
- Render Laravel for Go responses and template markup through the Laravel adapter.
- Verify parity against 74 shared PHP fixtures and document intentional differences.
