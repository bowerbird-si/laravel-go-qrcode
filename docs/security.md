# Security

Understand QR payload validation, resource limits, logo decoding bounds, template trust boundaries, and SEPA payment data rules.

QR codes encode readable data without encryption or authentication. Validate untrusted inputs in your application before rendering them into scannable codes—especially URLs, payment destinations, and invoice references.

## Payment data

`SEPATransfer` checks the IBAN's electronic format and international checksum. It does not check
national account-number rules, look up the account holder or verify that the account accepts
transfers. Validate the account and any bank identifier in your application. Supply a BIC when the
payment requires one, for example when it involves a SEPA participant outside the EEA.

The payload builder enforces the structured reference's length and rejects control characters.
Validate its scheme-specific structure and checksum before building the payload. Payment details
are not encrypted or authenticated. Print the payee, account, and any amount or reference next
to the code so the payer can compare them with the values shown in their banking app.

## Resource limits and logo decoding

To bound CPU and memory work on untrusted inputs before allocating pixel buffers:

- **Input length:** Payloads exceeding `7089 * 4` bytes fail with `qrcode.ErrDataTooLong` before encoding.
- **Canvas bounds:** `Size` is capped at `1–4096` pixels (`qrcode.MaxSize`) and `Margin` at `0–4096`; out-of-range values return `qrcode.ErrInvalidOption`.
- **Logo bounds:** `LogoBytes` rejects inputs larger than `16 MiB` or decoded dimensions above `4096 × 4096` pixels, and rejects non-PNG/unsupported formats or logos passed to SVG/EPS renders.

## Template trust boundaries and other payloads

- In `laravelqr`, the `qrcode` template function returns `template.HTML` (safe generated `<svg>` markup) and `qrcodeSrc` returns `template.URL` (a `data:image/png;base64,...` URI). Keep untrusted strings as QR payload data rather than interpolating raw markup around them.
- Payload helpers such as `Bitcoin` and `Email` check syntax (for example decimal amounts and mailbox format) but cannot verify wallet ownership or external URL destinations. Always verify untrusted addresses and links in application code before generating codes for users to scan.

## Reporting vulnerabilities

See the [security policy](../SECURITY.md) for reporting instructions.
