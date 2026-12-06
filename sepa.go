package qrcode

import (
	"fmt"
	"strings"
	"unicode/utf8"

	qr "github.com/krobertson/go-qr"
)

// SEPATransfer builds a UTF-8 EPC069-12 version 002 payment payload.
// Simple QrCode has no equivalent. For example, set Beneficiary and IBAN to
// prefill the payee and leave Amount nil to let the payer enter the amount.
type SEPATransfer struct {
	// BIC is an optional 8- or 11-character ASCII alphanumeric bank identifier.
	BIC string
	// Beneficiary is the payee's name, from 1 to 70 characters.
	Beneficiary string
	// IBAN is the payee's uppercase electronic IBAN, without spaces.
	// Payload checks its general structure and checksum, not its country-specific BBAN format.
	IBAN string
	// Amount is a decimal string in EUR, without the currency prefix.
	// Nil omits it. If set, it must be from 0.01 to 999999999.99 with at most two fractional digits.
	Amount *string
	// Purpose is an optional payment purpose code of up to four ASCII alphanumeric characters.
	Purpose string
	// StructuredReference is an optional formatted creditor reference of up to 35 characters.
	// Supply a reference already validated for its scheme, such as ISO 11649 RF or Belgian OGM/VCS.
	// Leave RemittanceText empty when setting a structured reference.
	StructuredReference string
	// RemittanceText is an optional payment message of up to 140 characters.
	// Leave StructuredReference empty when setting an unstructured message.
	RemittanceText string
	// Information is optional beneficiary-to-originator information of up to 70 characters.
	Information string
}

const (
	maxSEPAPayload   = 331
	maxSEPAQRVersion = 13
	asciiDigits      = "0123456789"
	asciiUpper       = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	asciiAlnum       = asciiDigits + asciiUpper + "abcdefghijklmnopqrstuvwxyz"
)

// Payload returns the LF-delimited EPC069-12 data, with no trailing separator.
// Invalid fields and payloads over 331 bytes return an error wrapping ErrInvalidPayload.
// Use Generator.GenerateSEPA to encode and render the data at Medium correction.
func (s SEPATransfer) Payload() (string, error) {
	if s.BIC != "" && ((len(s.BIC) != 8 && len(s.BIC) != 11) || !validAlphabet(s.BIC, asciiAlnum)) {
		return "", fmt.Errorf("%w: SEPA BIC must contain 8 or 11 ASCII letters or digits", ErrInvalidPayload)
	}
	if !validSEPAText(s.Beneficiary, 70) || strings.TrimSpace(s.Beneficiary) == "" {
		return "", fmt.Errorf("%w: SEPA beneficiary must be a nonblank name of up to 70 characters", ErrInvalidPayload)
	}
	if !validSEPAIBAN(s.IBAN) {
		return "", fmt.Errorf("%w: SEPA requires an electronic IBAN with a valid checksum", ErrInvalidPayload)
	}

	var amount string
	if s.Amount != nil {
		if !validSEPAAmount(*s.Amount) {
			return "", fmt.Errorf("%w: SEPA amount must be a decimal from 0.01 to 999999999.99 with at most two fractional digits", ErrInvalidPayload)
		}
		amount = "EUR" + *s.Amount
	}
	if len(s.Purpose) > 4 || !validAlphabet(s.Purpose, asciiAlnum) {
		return "", fmt.Errorf("%w: SEPA purpose must contain at most four ASCII letters or digits", ErrInvalidPayload)
	}
	if s.StructuredReference != "" && s.RemittanceText != "" {
		return "", fmt.Errorf("%w: SEPA structured reference and remittance text are mutually exclusive", ErrInvalidPayload)
	}
	for _, f := range []struct {
		name  string
		value string
		limit int
	}{
		{"structured reference", s.StructuredReference, 35},
		{"remittance text", s.RemittanceText, 140},
		{"beneficiary-to-originator information", s.Information, 70},
	} {
		if !validSEPAText(f.value, f.limit) {
			return "", fmt.Errorf("%w: SEPA %s must be single-line UTF-8 text of up to %d characters", ErrInvalidPayload, f.name, f.limit)
		}
	}

	lines := []string{"BCD", "002", "1", "SCT", s.BIC, s.Beneficiary, s.IBAN,
		amount, s.Purpose, s.StructuredReference, s.RemittanceText, s.Information}
	// The IBAN is required, so at least that field remains after trimming.
	for lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	payload := strings.Join(lines, "\n")
	if len(payload) > maxSEPAPayload {
		return "", fmt.Errorf("%w: SEPA payload exceeds %d UTF-8 bytes", ErrInvalidPayload, maxSEPAPayload)
	}
	return payload, nil
}

func validSEPAText(text string, limit int) bool {
	return len(text) <= limit*utf8.UTFMax && safeText(text) &&
		!strings.ContainsAny(text, "\u2028\u2029") && utf8.RuneCountInString(text) <= limit
}

func validSEPAAmount(amount string) bool {
	if len(amount) > 12 {
		return false
	}
	whole, fraction, hasPoint := strings.Cut(amount, ".")
	return len(whole) >= 1 && len(whole) <= 9 && validAlphabet(whole, asciiDigits) &&
		(!hasPoint || (len(fraction) >= 1 && len(fraction) <= 2 && validAlphabet(fraction, asciiDigits))) &&
		strings.Trim(amount, "0.") != ""
}

func validSEPAIBAN(iban string) bool {
	if len(iban) < 15 || len(iban) > 34 ||
		!validAlphabet(iban[:2], asciiUpper) || !validAlphabet(iban[2:4], asciiDigits) ||
		iban[2:4] < "02" || iban[2:4] > "98" || !validAlphabet(iban[4:], asciiDigits+asciiUpper) {
		return false
	}

	// ISO 13616: move the first four characters to the end and expand A..Z to 10..35.
	// Reduce at each step instead of constructing a large decimal integer.
	remainder := 0
	for i := range len(iban) {
		b := iban[(i+4)%len(iban)]
		if b >= 'A' {
			remainder = (remainder*100 + int(b-'A') + 10) % 97
		} else {
			remainder = (remainder*10 + int(b-'0')) % 97
		}
	}
	return remainder == 1
}

// GenerateSEPA validates a transfer and renders its payment QR code in the chosen format.
// It uses Medium correction and raw UTF-8 bytes regardless of the generator's error
// correction and encoding options. Other rendering options are unchanged.
// For example, New(Size(385), Margin(4)) reserves a quiet zone for a PNG invoice image.
// Simple QrCode has no dedicated SEPA renderer.
func (g Generator) GenerateSEPA(transfer SEPATransfer, format Format) ([]byte, error) {
	g = g.defaults()
	if err := g.validateFormat(format); err != nil {
		return nil, err
	}
	payload, err := transfer.Payload()
	if err != nil {
		return nil, err
	}
	// The payload declares UTF-8 on its third line. An extra ECI mode indicator
	// would push a 331-byte payload beyond the EPC version-13 limit.
	segment, err := qr.MakeBytes([]byte(payload))
	if err != nil {
		return nil, err
	}
	symbol, err := qr.EncodeSegments([]*qr.QrSegment{segment}, qr.Ecc(Medium), 1, maxSEPAQRVersion, -1, false)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataTooLong, err)
	}
	return g.renderMatrix(Matrix{symbol: symbol, level: Medium}, format)
}
