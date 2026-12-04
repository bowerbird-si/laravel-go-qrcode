package qrcode

import (
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Email builds a mailto payload, equivalent to PHP email. Nil fields are omitted.
type Email struct {
	// To is an optional single mailbox address.
	To string
	// Subject is the optional subject line.
	Subject *string
	// Body is the optional message body.
	Body *string
}

// Payload returns the escaped mailto URI.
func (e Email) Payload() (string, error) {
	out := "mailto:"
	if e.To != "" {
		address, err := mail.ParseAddress(e.To)
		local, domain, ok := strings.Cut(e.To, "@")
		if err != nil || address.Address != e.To || !ok || domain == "" || strings.ContainsRune(domain, '@') ||
			!safeText(e.To) {
			return "", fmt.Errorf("%w: invalid email address", ErrInvalidPayload)
		}
		out += uriComponent(local) + "@" + uriComponent(domain)
	}
	if e.Subject != nil && !safeText(*e.Subject) {
		return "", fmt.Errorf("%w: invalid email subject", ErrInvalidPayload)
	}
	body := e.Body
	if body != nil {
		if !utf8.ValidString(*body) || strings.ContainsFunc(*body, func(r rune) bool {
			return unicode.IsControl(r) && r != '\r' && r != '\n' && r != '\t'
		}) {
			return "", fmt.Errorf("%w: invalid email body", ErrInvalidPayload)
		}
		unified := strings.ReplaceAll(strings.ReplaceAll(*body, "\r\n", "\n"), "\r", "\n")
		normalized := strings.ReplaceAll(unified, "\n", "\r\n")
		body = &normalized
	}
	return out + query(field{"subject", e.Subject}, field{"body", body}), nil
}

// Geo builds a geographic location payload, equivalent to PHP geo.
type Geo struct {
	// Latitude is in decimal degrees from -90 to 90.
	Latitude float64
	// Longitude is in decimal degrees from -180 to 180.
	Longitude float64
}

// Payload returns a geo URI with decimal coordinates.
func (g Geo) Payload() (string, error) {
	if math.IsNaN(g.Latitude) || math.IsNaN(g.Longitude) || math.Abs(g.Latitude) > 90 || math.Abs(g.Longitude) > 180 {
		return "", fmt.Errorf("%w: coordinates out of range", ErrInvalidPayload)
	}
	return "geo:" + number(g.Latitude) + "," + number(g.Longitude), nil
}

// PhoneNumber builds a telephone payload, equivalent to PHP phoneNumber.
type PhoneNumber struct {
	// Number is the telephone number, which may contain vanity letters.
	Number string
}

// Payload returns a tel URI.
func (p PhoneNumber) Payload() (string, error) {
	number, err := phone(p.Number)
	if err != nil {
		return "", err
	}
	return "tel:" + number, nil
}

// SMS builds a text message payload, equivalent to PHP SMS.
type SMS struct {
	// Number is the message recipient.
	Number string
	// Body is the optional message to prefill.
	Body *string
}

// Payload returns an RFC 5724 sms URI.
func (s SMS) Payload() (string, error) {
	number, err := phone(s.Number)
	if err != nil {
		return "", err
	}
	if s.Body != nil && !utf8.ValidString(*s.Body) {
		return "", fmt.Errorf("%w: invalid SMS body", ErrInvalidPayload)
	}
	return "sms:" + number + query(field{"body", s.Body}), nil
}

func phone(number string) (string, error) {
	body := strings.TrimPrefix(number, "+")
	if !strings.ContainsAny(body, "0123456789") ||
		!validAlphabet(body, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-.() ") {
		return "", fmt.Errorf("%w: invalid telephone number", ErrInvalidPayload)
	}
	return strings.ReplaceAll(number, " ", "-"), nil
}

// WiFiAuth names a network's authentication scheme.
type WiFiAuth string

const (
	// WiFiOpen omits the authentication field.
	WiFiOpen WiFiAuth = ""
	// WiFiNoPassword explicitly declares an open network.
	WiFiNoPassword WiFiAuth = "nopass"
	// WiFiWEP is WEP authentication.
	WiFiWEP WiFiAuth = "WEP"
	// WiFiWPA is WPA or WPA2 authentication.
	WiFiWPA WiFiAuth = "WPA"
	// WiFiSAE is WPA3-Personal authentication.
	WiFiSAE WiFiAuth = "SAE"
)

// WiFi builds a scanner configuration payload, equivalent to PHP WiFi.
type WiFi struct {
	// SSID is the network name.
	SSID string
	// Auth is the authentication scheme.
	Auth WiFiAuth
	// Password is optional. Nil omits the field.
	Password *string
	// Hidden states whether to connect to a hidden network. Nil omits the field.
	Hidden *bool
}

var wifiEscaper = strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", ":", "\\:", "\"", "\\\"")

// Payload returns an escaped WIFI scanner payload.
func (w WiFi) Payload() (string, error) {
	if w.SSID == "" || !safeText(w.SSID) || w.Password != nil && !safeText(*w.Password) {
		return "", fmt.Errorf("%w: invalid WiFi network name or password", ErrInvalidPayload)
	}
	switch w.Auth {
	case WiFiOpen, WiFiNoPassword, WiFiWEP, WiFiWPA, WiFiSAE:
	default:
		return "", fmt.Errorf("%w: unknown WiFi authentication", ErrInvalidPayload)
	}
	var out strings.Builder
	out.WriteString("WIFI:")
	if w.Auth != "" {
		out.WriteString("T:" + string(w.Auth) + ";")
	}
	out.WriteString("S:" + wifiEscaper.Replace(w.SSID) + ";")
	if w.Password != nil {
		out.WriteString("P:" + wifiEscaper.Replace(*w.Password) + ";")
	}
	if w.Hidden != nil {
		out.WriteString("H:" + strconv.FormatBool(*w.Hidden) + ";")
	}
	return out.String(), nil
}

// Bitcoin builds a payment request payload, equivalent to PHP BTC.
type Bitcoin struct {
	// Address is a caller-provided Bitcoin address.
	Address string
	// Amount is an optional decimal string denominated in BTC.
	Amount *string
	// Label is the optional recipient label.
	Label *string
	// Message is the optional payment message.
	Message *string
	// ReturnURL fills the legacy r query parameter if provided.
	ReturnURL *string
}

// Payload returns a bitcoin URI with escaped query parameters.
func (b Bitcoin) Payload() (string, error) {
	if b.Address == "" || !validAlphabet(b.Address, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") {
		return "", fmt.Errorf("%w: invalid Bitcoin address characters", ErrInvalidPayload)
	}
	if b.Amount != nil && !validAmount(*b.Amount) {
		return "", fmt.Errorf("%w: Bitcoin amount needs a nonnegative decimal with at most eight fractional digits", ErrInvalidPayload)
	}
	for _, value := range []*string{b.Label, b.Message, b.ReturnURL} {
		if value != nil && !safeText(*value) {
			return "", fmt.Errorf("%w: invalid Bitcoin query parameter", ErrInvalidPayload)
		}
	}
	return "bitcoin:" + b.Address + query(field{"amount", b.Amount}, field{"label", b.Label},
		field{"message", b.Message}, field{"r", b.ReturnURL}), nil
}

func validAmount(amount string) bool {
	whole, fraction, hasPoint := strings.Cut(amount, ".")
	return whole != "" && validAlphabet(whole, "0123456789") &&
		(!hasPoint || (len(fraction) > 0 && len(fraction) <= 8 && validAlphabet(fraction, "0123456789")))
}

func safeText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsFunc(value, unicode.IsControl)
}

type field struct {
	name  string
	value *string
}

func query(fields ...field) string {
	var parts []string
	for _, field := range fields {
		if field.value != nil {
			parts = append(parts, field.name+"="+uriComponent(*field.value))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "?" + strings.Join(parts, "&")
}

func uriComponent(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
