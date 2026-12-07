# Troubleshooting

Look up every sentinel error in `laravel-go-qrcode` and `laravelqr`, check PNG sizing math and resolve common styling, encoding and Laravel view issues.

Match errors with `errors.Is`, as functions wrap sentinels with additional context.

## Sentinel error reference

| Sentinel | When it is returned | Fix |
| --- | --- | --- |
| `qrcode.ErrInvalidOption` | Nil option; `Size` outside `1–4096`; `Margin` outside `0–4096`; invalid correction level, charset, style amount, eye or gradient; invalid logo fraction/dimensions/format/size (`>16 MiB` or `>4096px`); invalid format; logo used with SVG/EPS; non-opaque EPS color; PNG canvas smaller than `matrix.Size() + 2*margin`; `DataURI` called with `EPSFormat` | Check option bounds and format compatibility below |
| `qrcode.ErrInvalidPayload` | Empty text or invalid structured payload (`Email`, `Geo`, `PhoneNumber`, `SMS`, `WiFi`, `Bitcoin`, `SEPATransfer`) | Validate non-empty input and structured field rules in [Payloads](payloads.md) |
| `qrcode.ErrUnencodable` | Invalid UTF-8 or text containing characters outside the chosen `Encoding` (including `ISO-8859-12` in byte mode) | Set `qrcode.Encoding("UTF-8")` |
| `qrcode.ErrDataTooLong` | Text exceeds QR capacity at the chosen error-correction level or exceeds `7089 * 4` bytes | Shorten the payload or lower `ErrorCorrection` |
| `io.ErrShortWrite` / writer error | `WriteTo` target returns a write error or short write | Inspect the underlying `io.Writer` |

## Common symptoms and fixes

### `{{ qrcode .URL }}` fails in Laravel views after adding a logo to `laravelqr.New(...)`

- **Cause:** `qrcode` renders inline SVG and inherits every option configured on `laravelqr.New(...)`. Logos (`Logo`, `LogoBytes`) are PNG-only, so a shared logo default makes every SVG render fail with `ErrInvalidOption`.
- **Fix:** Leave logo options off `laravelqr.New(...)` and pass `qrcode.LogoBytes(...)` only to `{{ qrcodeSrc .URL .Logo }}`, `laravelqr.Response(ctx, text, qrcode.PNGFormat, logoOpt)`, or `laravelqr.From(ctx).With(logoOpt)`.

### `laravelqr.From(ctx)` panics

- **Cause:** `laravelqr.From(ctx)` looks up the installed `laravelqr` generator from Laravel's application context and panics if `ctx` has no active application scope or `laravelqr.Package` was not registered in `laravel.Options.Packages`.
- **Fix:** Include `qr` in `laravel.Options{Packages: []laravel.Package{qr}}` and pass a request/application context (`r.Context()`). Outside Laravel, create a `qrcode.Generator` directly with `qrcode.New(...)`.

### PNG rendering returns `ErrInvalidOption` for longer text or larger margins

- **Cause:** PNG requires at least one pixel per module including both sides of the quiet zone: `size >= matrix.Size() + 2*margin` (equivalently `17 + 4*version + 2*margin`). With the default `Size(100)`, long payloads or large margins quickly exceed 100 modules.
- **Fix:** Increase `qrcode.Size(...)` (for example `qrcode.Size(300)` with `qrcode.Margin(4)`), up to `qrcode.MaxSize` (`4096`).

### EPS rendering returns `ErrInvalidOption` with custom colors

- **Cause:** EPS does not support transparency; any foreground, background, gradient or eye color actually used in EPS output must have `A == 255`.
- **Fix:** Set `A: 255` on every `color.NRGBA` passed to an EPS generator. A zero-value `A` field defaults to `0` (fully transparent).

### Non-ASCII text (such as `€`, accented characters or Japanese) returns `ErrUnencodable`

- **Cause:** The default character encoding is `ISO-8859-1` to match PHP Simple QrCode.
- **Fix:** Pass `qrcode.Encoding("UTF-8")` (or `qrcode.Encoding("SHIFT_JIS")` / `"SJIS"` for Shift-JIS Kanji).

### Eye colors look swapped or `EyeCircle` still has a square outer ring

- **Cause:** `EyeColor(eye, outer, inner)` takes the **outer ring** color first and the **inner center** color second. `EyeCircle` draws a square outer ring with a round center (matching Simple QrCode).
- **Fix:** Swap the two color arguments if the ring and center are reversed, and check [Options and styles](options.md#eyes) for eye shapes.

### SEPA payment QR fails with `ErrInvalidPayload`

- **Cause:** `SEPATransfer.Payload()` and `GenerateSEPA` enforce EPC069-12 version `002` constraints: valid IBAN and optional BIC format, beneficiary length (up to 70 Unicode code points), plain EUR decimal amount between `0.01` and `999999999.99` without the `EUR` prefix, mutually exclusive `StructuredReference` and `RemittanceText`, no control characters, and a maximum total length of 331 UTF-8 bytes including line feeds.
- **Fix:** Inspect the wrapped error text alongside `errors.Is(err, qrcode.ErrInvalidPayload)`, keep only one of `StructuredReference` or `RemittanceText`, shorten multi-byte UTF-8 notes if the byte total exceeds 331, and see [SEPA credit transfers](payloads.md#sepa-credit-transfers).

### `ModuleStyle(qrcode.Dot, 0)` or `ModuleStyle(qrcode.Round, 1)` fails

- **Cause:** `Square` accepts amounts in `[0, 1)` (ignoring the value), whereas `Dot` and `Round` require strictly `(0, 1)` (greater than `0` and strictly less than `1`).
- **Fix:** Pass an amount such as `0.5` for `Dot` or `Round`.

### Payload helper (`Email`, `Geo`, `Bitcoin`, `SMS`) fails with `ErrInvalidPayload`

- **Cause:** Each structured payload validates its own fields before returning text: `Email` rejects malformed mailboxes or control characters, `Geo` rejects `NaN`/infinity or coordinates outside `[-90, 90]` / `[-180, 180]`, `Bitcoin` rejects negative amounts or more than eight fractional digits, and `SMS` requires a non-empty recipient.
- **Fix:** Validate user input before constructing the payload struct and check the wrapped error message alongside `errors.Is(err, qrcode.ErrInvalidPayload)`.

### Text exceeds QR capacity (`ErrDataTooLong`)

- **Cause:** The encoded text exceeds the symbol capacity at the selected `ErrorCorrection` level (especially at `High` / `H`, which reserves ~30% of codewords for recovery) or exceeds the `7089 * 4` byte preflight cap.
- **Fix:** Shorten the payload (for example by linking to a short URL instead of embedding raw data) or lower error correction from `High` to `Medium` (`M`) or `Low` (`L`).

## Next steps

- Review all styling options and ranges in [Options and styles](options.md).
- Check Laravel setup and email attachments in [Laravel for Go](laravel.md).
- Compare PHP Simple QrCode differences in [Migrating from PHP](migrating-from-php.md).
