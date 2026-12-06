package qrcode

import (
	"bytes"
	"errors"
	"image/png"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"
)

const testSEPAIBAN = "BE59000000012326"

func TestSEPATransferPayload(t *testing.T) {
	const prefix = "BCD\n002\n1\nSCT"
	for _, tt := range []struct {
		name string
		s    SEPATransfer
		want string // fields after the fixed header
	}{
		{"minimal", SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN},
			"\n\nExample Shop\n" + testSEPAIBAN},
		{"alphanumeric IBAN", SEPATransfer{Beneficiary: "Example Shop", IBAN: "GB69TEST0000000123"},
			"\n\nExample Shop\nGB69TEST0000000123"},
		{"Belgian OGM", SEPATransfer{BIC: "TESTBEBB", Beneficiary: "Example Shop", IBAN: testSEPAIBAN,
			Amount: new("12.34"), Purpose: "GDDS", StructuredReference: "+++000/0000/12326+++"},
			"\nTESTBEBB\nExample Shop\n" + testSEPAIBAN + "\nEUR12.34\nGDDS\n+++000/0000/12326+++"},
		{"ISO 11649 RF with information", SEPATransfer{BIC: "TESTBEBBXXX", Beneficiary: "Café Test", IBAN: testSEPAIBAN,
			StructuredReference: "RF780000000123", Information: "Invoice enclosed"},
			"\nTESTBEBBXXX\nCafé Test\n" + testSEPAIBAN + "\n\n\nRF780000000123\n\nInvoice enclosed"},
		{"unstructured", SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN, RemittanceText: "Invoice 123"},
			"\n\nExample Shop\n" + testSEPAIBAN + "\n\n\n\nInvoice 123"},
		{"information only", SEPATransfer{Beneficiary: "A", IBAN: testSEPAIBAN, Information: "Note"},
			"\n\nA\n" + testSEPAIBAN + "\n\n\n\n\nNote"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.Payload()
			if err != nil || got != prefix+tt.want {
				t.Fatalf("Payload() = %q, %v, want %q", got, err, prefix+tt.want)
			}
		})
	}
}

func TestSEPATransferAmounts(t *testing.T) {
	for _, amount := range []string{"0.01", "0.10", "1", "12.3", "12.34", "999999999.99"} {
		t.Run(amount, func(t *testing.T) {
			s := SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN, Amount: &amount}
			got, err := s.Payload()
			if err != nil || !strings.HasSuffix(got, "\nEUR"+amount) {
				t.Fatalf("Payload() = %q, %v, want final line EUR%s", got, err, amount)
			}
		})
	}
	for _, amount := range []string{
		"", "0", "0.0", "0.00", "000", "-1", "+1", "NaN", "Inf", "-Inf", "1e2",
		".01", "1.", "1,23", "EUR12.34", " 12", "1.230", "0.001", "1000000000", "999999999.999", "１２",
	} {
		t.Run(amount, func(t *testing.T) {
			assertInvalidSEPA(t, SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN, Amount: &amount})
		})
	}
}

func TestSEPATransferFieldLimits(t *testing.T) {
	for _, tt := range []struct {
		name string
		max  int
		rune string
		set  func(*SEPATransfer, string)
	}{
		{"beneficiary", 70, "é", func(s *SEPATransfer, value string) { s.Beneficiary = value }},
		{"purpose", 4, "A", func(s *SEPATransfer, value string) { s.Purpose = value }},
		{"structured reference", 35, "A", func(s *SEPATransfer, value string) { s.StructuredReference = value }},
		{"unstructured text", 140, "é", func(s *SEPATransfer, value string) { s.RemittanceText = value }},
		{"information", 70, "é", func(s *SEPATransfer, value string) { s.Information = value }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := SEPATransfer{Beneficiary: "A", IBAN: testSEPAIBAN}
			tt.set(&s, strings.Repeat(tt.rune, tt.max))
			if _, err := s.Payload(); err != nil {
				t.Fatalf("exact field limit rejected: %v", err)
			}
			tt.set(&s, strings.Repeat(tt.rune, tt.max+1))
			assertInvalidSEPA(t, s)
		})
	}
}

func TestSEPATransferInvalidFields(t *testing.T) {
	for _, tt := range []struct {
		name   string
		update func(*SEPATransfer)
	}{
		{"missing beneficiary", func(s *SEPATransfer) { s.Beneficiary = "" }},
		{"blank beneficiary", func(s *SEPATransfer) { s.Beneficiary = "  " }},
		{"missing IBAN", func(s *SEPATransfer) { s.IBAN = "" }},
		{"short IBAN", func(s *SEPATransfer) { s.IBAN = "BE5900000001" }},
		{"long IBAN", func(s *SEPATransfer) { s.IBAN += strings.Repeat("0", 19) }},
		{"lowercase IBAN", func(s *SEPATransfer) { s.IBAN = strings.ToLower(s.IBAN) }},
		{"paper IBAN", func(s *SEPATransfer) { s.IBAN = "BE59 0000 0001 2326" }},
		{"IBAN checksum", func(s *SEPATransfer) { s.IBAN = "BE58000000012326" }},
		{"IBAN check digits", func(s *SEPATransfer) { s.IBAN = "BEXX000000012326" }},
		{"IBAN country prefix", func(s *SEPATransfer) { s.IBAN = "0059000000012326" }},
		// 02 is valid for this synthetic BBAN. 99 differs by 97 but is not a valid check digit pair.
		{"noncanonical IBAN check digits", func(s *SEPATransfer) { s.IBAN = "BE99000000000063" }},
		{"short BIC", func(s *SEPATransfer) { s.BIC = "TESTBEB" }},
		{"10-byte BIC", func(s *SEPATransfer) { s.BIC = "TESTBEBBXX" }},
		{"punctuated BIC", func(s *SEPATransfer) { s.BIC = "TEST-BEB" }},
		{"non-ASCII BIC", func(s *SEPATransfer) { s.BIC = "TESTBéB" }},
		{"non-ASCII purpose", func(s *SEPATransfer) { s.Purpose = "TéX" }},
		{"punctuated purpose", func(s *SEPATransfer) { s.Purpose = "A-A" }},
		{"both remittance fields", func(s *SEPATransfer) {
			s.StructuredReference = "RF780000000123"
			s.RemittanceText = "Invoice 123"
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN}
			tt.update(&s)
			assertInvalidSEPA(t, s)
		})
	}
}

func TestSEPATransferRejectsInvalidText(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  func(*SEPATransfer, string)
	}{
		{"beneficiary", func(s *SEPATransfer, tail string) { s.Beneficiary += tail }},
		{"BIC", func(s *SEPATransfer, tail string) { s.BIC = "TESTBEB" + tail }},
		{"IBAN", func(s *SEPATransfer, tail string) { s.IBAN += tail }},
		{"amount", func(s *SEPATransfer, tail string) { s.Amount = new("1" + tail) }},
		{"purpose", func(s *SEPATransfer, tail string) { s.Purpose = "ABC" + tail }},
		{"structured reference", func(s *SEPATransfer, tail string) { s.StructuredReference = "ABC" + tail }},
		{"unstructured text", func(s *SEPATransfer, tail string) { s.RemittanceText = "ABC" + tail }},
		{"information", func(s *SEPATransfer, tail string) { s.Information = "ABC" + tail }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, tail := range []string{"\r", "\n", "\r\nX", "\t", "\x00", "\x7f", "\u0085", "\u2028", "\u2029", "\xff"} {
				s := SEPATransfer{Beneficiary: "Example Shop", IBAN: testSEPAIBAN}
				tt.set(&s, tail)
				assertInvalidSEPA(t, s)
			}
		})
	}
}

func TestGenerateSEPAFullUTF8Capacity(t *testing.T) {
	s := SEPATransfer{
		Beneficiary:    strings.Repeat("é", 70),
		IBAN:           testSEPAIBAN,
		RemittanceText: strings.Repeat("é", 77) + "A",
	}
	payload, err := s.Payload()
	if err != nil || len(payload) != 331 {
		t.Fatalf("Payload() has %d bytes, err = %v, want 331 bytes", len(payload), err)
	}

	// Render version 13 (69 modules), with a four-module margin and five pixels per module.
	g, err := New(Size(385), Margin(4), ErrorCorrection(High), Encoding("ISO-8859-1"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := g.GenerateSEPA(s, PNGFormat)
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	modules := make([][]bool, 69)
	for y := range modules {
		modules[y] = make([]bool, 69)
		for x := range modules[y] {
			r, _, _, _ := im.At((x+4)*5+2, (y+4)*5+2).RGBA()
			modules[y][x] = r == 0
		}
	}
	decoded, err := decoder.NewDecoder().DecodeBoolMap(modules,
		map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_CHARACTER_SET: "UTF-8"})
	if err != nil {
		t.Fatalf("decode version 13 symbol: %v", err)
	}
	if decoded.GetECLevel() != "M" || decoded.GetText() != payload {
		t.Fatalf("decoded level = %q, text = %q, want M and %q", decoded.GetECLevel(), decoded.GetText(), payload)
	}
	if segments := decoded.GetByteSegments(); len(segments) != 1 || string(segments[0]) != payload {
		t.Fatal("expected one byte segment with the unmodified UTF-8 payload")
	}
	if g.level != High || g.encoding != "ISO-8859-1" {
		t.Fatal("GenerateSEPA changed the caller's options")
	}

	s.RemittanceText += "A" // 332 bytes, still within the field's character limit.
	assertInvalidSEPA(t, s)
	if data, err := g.GenerateSEPA(s, PNGFormat); data != nil || !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("GenerateSEPA() returned %d bytes, err = %v, want ErrInvalidPayload", len(data), err)
	}
}

func assertInvalidSEPA(t *testing.T, s SEPATransfer) {
	t.Helper()
	if got, err := s.Payload(); got != "" || !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("Payload() = %q, %v, want empty text and ErrInvalidPayload", got, err)
	}
}
