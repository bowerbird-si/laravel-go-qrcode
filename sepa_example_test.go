package qrcode_test

import (
	"fmt"

	qrcode "github.com/bowerbird-si/laravel-go-qrcode"
)

func ExampleSEPATransfer_Payload() {
	transfer := qrcode.SEPATransfer{
		Beneficiary:         "Example Shop",
		IBAN:                "BE59000000012326",
		Amount:              new("12.34"),
		StructuredReference: "+++000/0000/12326+++",
	}
	payload, err := transfer.Payload()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", payload)
	// Output:
	// "BCD\n002\n1\nSCT\n\nExample Shop\nBE59000000012326\nEUR12.34\n\n+++000/0000/12326+++"
}

func ExampleGenerator_GenerateSEPA() {
	g, err := qrcode.New(qrcode.Size(385), qrcode.Margin(4))
	if err != nil {
		panic(err)
	}
	// GenerateSEPA selects level M and raw UTF-8 for the payment symbol.
	png, err := g.GenerateSEPA(qrcode.SEPATransfer{
		Beneficiary:    "Café Test",
		IBAN:           "BE59000000012326",
		Amount:         new("12.34"),
		RemittanceText: "Invoice 123",
	}, qrcode.PNGFormat)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(png[1:4]))
	// Output: PNG
}
