# Payloads

Build validated QR payloads for email, phone, SMS, geo, Wi-Fi, Bitcoin, and EPC069-12 SEPA credit transfers.

A QR code holds text that phones act on—opening an email draft, dialing a number, joining Wi-Fi, or prefilling a payment. Each payload type builds that text for any render method.

```go
text, err := qrcode.PhoneNumber{Number: "+32 9 123 45 67"}.Payload()
if err != nil {
	return err
}
png, err := g.PNG(text)
```

Leave optional strings empty and optional pointers `nil` to omit them.

| Type | Fields | Example output |
| --- | --- | --- |
| `qrcode.Email` | `To`, `Subject *string`, `Body *string` | A draft with a prefilled subject |
| `qrcode.PhoneNumber` | `Number` | `tel:+32-9-123-45-67` |
| `qrcode.SMS` | `Number`, `Body *string` | `sms:+3291234567?body=See%20you%20at%208` |
| `qrcode.Geo` | `Latitude`, `Longitude` | `geo:51.05,3.72` |
| `qrcode.WiFi` | `SSID`, `Auth`, `Password *string`, `Hidden *bool` | `WIFI:T:WPA;S:Guest;P:guest-code;` |
| [`qrcode.SEPATransfer`](#sepa-credit-transfers) | `Beneficiary`, `IBAN`, optional payment fields | An EPC payment QR payload |
| `qrcode.Bitcoin` | `Address`, `Amount *string`, `Label *string`, `Message *string`, `ReturnURL *string` | `bitcoin:bc1qexample?amount=0.001` |

Invalid fields return `qrcode.ErrInvalidPayload`: a phone number with characters that don't belong in
one, coordinates outside ±90 and ±180, or a Bitcoin amount that isn't a non-negative plain decimal with at most eight fractional digits.

## Wi-Fi

```go
password := "guest-code"
hidden := true
text, err := qrcode.WiFi{
	SSID:     "Guest",
	Auth:     qrcode.WiFiWPA,
	Password: &password,
	Hidden:   &hidden,
}.Payload()
```

`Auth` is `qrcode.WiFiWPA` (WPA and WPA2), `qrcode.WiFiSAE` (WPA3), `qrcode.WiFiWEP`,
`qrcode.WiFiNoPassword` (an open network, stated) or `qrcode.WiFiOpen` (the field left out). The
package escapes `;`, `,`, `:`, `\` and `"` in the SSID and password.

## Email, geo, phone and SMS

Build contact and location payloads with `Email`, `Geo`, `PhoneNumber` and `SMS`. Leave `Email.To` empty when you only want to prefill a subject and body, or supply a validated address from your application:

```go
draft, err := qrcode.Email{
	Subject: new("Ticket 42"),
	Body:    new("Hello from Go"),
}.Payload()

location, err := qrcode.Geo{Latitude: 51.0543, Longitude: 3.7174}.Payload()
call, err := qrcode.PhoneNumber{Number: "+32 9 123 45 67"}.Payload()
sms, err := qrcode.SMS{Number: "+3291234567", Body: new("See you at 8")}.Payload()
```

- `Email.Payload()` checks that any non-empty `To` is a single mailbox address without display names or line breaks, percent-encodes spaces as `%20` and normalizes line breaks to CRLF.
- `Geo.Payload()` formats plain decimal degrees and rejects `NaN`, infinities or out-of-range coordinates (`±90` / `±180`) with `qrcode.ErrInvalidPayload`.
- `PhoneNumber.Payload()` and `SMS.Payload()` check allowed characters but do not verify carrier numbering plans—validate untrusted phone numbers first with [laravel-go-phone](https://oss.bowerbird.si/go-phone/).

## Bitcoin payment URIs

Pass `Amount` as a plain non-negative decimal string with up to eight fractional digits to avoid floating-point rounding:

```go
uri, err := qrcode.Bitcoin{
	Address:   "bc1qexampleaddress",
	Amount:    new("0.0025"),
	Label:     new("Coffee"),
	Message:   new("Invoice 1042"),
	ReturnURL: new("https://example.test/paid"),
}.Payload()
```

When all optional pointer fields are `nil`, `Bitcoin.Payload()` omits the `?` query separator. `Address` is validated for safe characters without checking on-chain checksums, so validate untrusted addresses in application code before rendering payment QR codes.

## SEPA credit transfers

Use `SEPATransfer` to prefill a euro transfer from an invoice. `Payload()` writes the
[EPC069-12](https://www.europeanpaymentscouncil.eu/document-library/guidance-documents/quick-response-code-guidelines-enable-data-capture-initiation)
version `002` text. Use `GenerateSEPA` to render it at error correction level M, equivalent to
selecting `qrcode.ErrorCorrection(qrcode.Medium)`. The renderer writes raw UTF-8, as declared
in the payload, so even a full 331-byte payload fits within the EPC limit of QR version 13.
It overrides the generator's encoding and error correction only.

For a Belgian invoice, use [laravel-go-iban](https://oss.bowerbird.si/go-iban/) to validate and
normalize an account number and [laravel-go-ogm](https://oss.bowerbird.si/go-ogm/) to build the
structured reference. Install those modules in your application only if you use them. They are
not dependencies of `qrcode`.

```go
import (
	"github.com/bowerbird-si/laravel-go-iban"
	"github.com/bowerbird-si/laravel-go-ogm"
	qrcode "github.com/bowerbird-si/laravel-go-qrcode"
)

func invoiceQR() ([]byte, error) {
	account, err := iban.Parse("BE59 0000 0001 2326")
	if err != nil {
		return nil, err
	}
	reference, err := ogm.FromBase("0000000123")
	if err != nil {
		return nil, err
	}
	g, err := qrcode.New(qrcode.Size(385), qrcode.Margin(4))
	if err != nil {
		return nil, err
	}
	return g.GenerateSEPA(qrcode.SEPATransfer{
		Beneficiary:         "Example Shop",
		IBAN:                account.Machine(),
		Amount:              new("12.34"),
		StructuredReference: reference.String(),
	}, qrcode.PNGFormat)
}
```

This renders a PNG with a four-module quiet zone. Set `RemittanceText` instead of
`StructuredReference` to send a plain invoice note, or use a validated ISO 11649 RF reference
in `StructuredReference`. The two fields cannot be combined. Leave `Amount` nil to omit it.
If you set it, use a plain decimal without `EUR`, with up to two fractional digits, from
`0.01` to `999999999.99`. The BIC may be omitted when the payment does not require one.

Use `errors.Is(err, qrcode.ErrInvalidPayload)` to catch invalid fields, control characters, or
payloads above 331 bytes. Field limits count Unicode code points, but the total limit counts
UTF-8 bytes, including line feeds. For what payment validation does and does not cover, see
[Payment data](security.md#payment-data).

## Differences from PHP

- SEPA credit transfer payloads have no Simple QrCode equivalent.
- Email uses `%20` for spaces and CRLF in the message body.
- Phone numbers use hyphens as visual separators where the input contains spaces.
- SMS requires a recipient and percent-escapes the `?body=` query. [RFC 5724](https://www.rfc-editor.org/rfc/rfc5724)
- Geo formats coordinates as decimal degrees, including very small values.
- Wi-Fi escapes delimiters and writes an explicit boolean as `true` or `false`. [Simple QrCode #333](https://github.com/SimpleSoftwareIO/simple-qrcode/issues/333)
- Bitcoin takes a non-negative exact decimal string with at most eight fractional places. It percent-escapes query values and omits the question mark when all parameters are unset.

## Next steps

- Style the rendered QR code in [Options and styles](options.md).
- Copy tested Wi-Fi and payment recipes from the [Cookbook](cookbook.md).
