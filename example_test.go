package qrcode_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/bowerbird-si/laravel-go-qrcode"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	g, err := qrcode.New(qrcode.Size(200), qrcode.Margin(4))
	if err != nil {
		log.Fatal(err)
	}

	svg, err := g.SVG("https://example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(string(svg), `<svg xmlns="http://www.w3.org/2000/svg" width="200"`))

	src, err := g.DataURI("https://example.com", qrcode.PNGFormat)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(src, "data:image/png;base64,"))
	// Output:
	// true
	// true
}

func Example_payload() {
	password := "guest-code"
	text, err := qrcode.WiFi{SSID: "Guest", Auth: qrcode.WiFiWPA, Password: &password}.Payload()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
	// Output: WIFI:T:WPA;S:Guest;P:guest-code;
}
