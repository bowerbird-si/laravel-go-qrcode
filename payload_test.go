package qrcode

import (
	"errors"
	"math"
	"testing"
)

func TestPayloadHelpers(t *testing.T) {
	tests := []struct {
		name    string
		payload interface{ Payload() (string, error) }
		want    string
	}{
		{"email", Email{To: "info@example.test", Subject: new("hello & bye"), Body: new("line 1\nline 2")}, "mailto:info@example.test?subject=hello%20%26%20bye&body=line%201%0D%0Aline%202"},
		{"email without address", Email{Subject: new("")}, "mailto:?subject="},
		{"geo", Geo{Latitude: 37.822214, Longitude: -122.481769}, "geo:37.822214,-122.481769"},
		{"phone", PhoneNumber{Number: "1-800-Laravel"}, "tel:1-800-Laravel"},
		{"phone with spaces", PhoneNumber{Number: "+32 9 123 45 67"}, "tel:+32-9-123-45-67"},
		{"SMS", SMS{Number: "+1-555-555-5555", Body: new("A&B")}, "sms:+1-555-555-5555?body=A%26B"},
		{"SMS without body", SMS{Number: "555-555-5555"}, "sms:555-555-5555"},
		{"WiFi open", WiFi{SSID: "Network"}, "WIFI:S:Network;"},
		{"WiFi escaped", WiFi{SSID: "Cafe;WiFi", Auth: WiFiWPA, Password: new("a\\b:c"), Hidden: new(false)}, `WIFI:T:WPA;S:Cafe\;WiFi;P:a\\b\:c;H:false;`},
		{"BTC decimal", Bitcoin{Address: "btcaddress", Amount: new("0.00000001"), Label: new("my label"), Message: new("thanks"), ReturnURL: new("https://example.test/")}, "bitcoin:btcaddress?amount=0.00000001&label=my%20label&message=thanks&r=https%3A%2F%2Fexample.test%2F"},
		{"BTC address only", Bitcoin{Address: "btcaddress"}, "bitcoin:btcaddress"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.payload.Payload()
			if err != nil || got != test.want {
				t.Fatalf("Payload = %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

func TestPayloadValidation(t *testing.T) {
	for _, payload := range []interface{ Payload() (string, error) }{
		Email{To: "bad address"}, Email{Subject: new("a\r\nb")},
		Geo{Latitude: 91}, Geo{Longitude: math.NaN()},
		PhoneNumber{Number: "555?query"}, SMS{Number: ""},
		WiFi{SSID: "Cafe", Auth: "bad auth"},
		Bitcoin{Address: "btcaddress", Amount: new("1e-8")},
	} {
		if _, err := payload.Payload(); !errors.Is(err, ErrInvalidPayload) {
			t.Errorf("%T: want invalid payload, got %v", payload, err)
		}
	}
}
