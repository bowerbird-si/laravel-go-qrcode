package qrcode

import (
	"fmt"
	"strings"
	"unicode/utf8"

	qr "github.com/krobertson/go-qr"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

// Level is the QR symbol's error correction level.
type Level uint8

const (
	// Low (L) is the default level and restores about 7% of codewords.
	Low Level = iota
	// Medium (M) restores about 15% of codewords.
	Medium
	// Quartile (Q) restores about 25% of codewords.
	Quartile
	// High (H) restores about 30% of codewords.
	High
)

// Matrix is an immutable QR symbol without a quiet zone. Coordinates are zero-based.
type Matrix struct {
	symbol *qr.QrCode
	level  Level
}

// Size returns the number of modules on one side of the symbol.
func (m Matrix) Size() int {
	if m.symbol == nil {
		return 0
	}
	return m.symbol.GetSize()
}

// Version returns the QR version, or zero for an empty Matrix.
func (m Matrix) Version() int {
	if m.symbol == nil {
		return 0
	}
	return (m.Size() - 17) / 4
}

// Level returns the symbol's error correction level.
func (m Matrix) Level() Level {
	return m.level
}

// At reports whether the module at column x, row y is dark. Outside the symbol it returns false.
func (m Matrix) At(x, y int) bool {
	return x >= 0 && y >= 0 && x < m.Size() && y < m.Size() && m.symbol.GetModule(x, y)
}

// Encode builds a matrix from UTF-8 input without rendering it.
func (g Generator) Encode(text string) (Matrix, error) {
	return g.encode(text, 1, 40, -1)
}

func (g Generator) encode(text string, minVersion, maxVersion, mask int) (Matrix, error) {
	if text == "" {
		return Matrix{}, fmt.Errorf("%w: text is empty", ErrInvalidPayload)
	}
	// A numeric version 40-L symbol stores at most 7,089 digits. Even if
	// the input used four UTF-8 bytes per encoded character, it could not
	// fit above this bound.
	if len(text) > 7089*utf8.UTFMax {
		return Matrix{}, ErrDataTooLong
	}
	if !utf8.ValidString(text) {
		return Matrix{}, fmt.Errorf("%w: input is not valid UTF-8", ErrUnencodable)
	}
	g = g.defaults()
	segments, err := segmentsFor(text, g.encoding)
	if err != nil {
		return Matrix{}, err
	}
	symbol, err := qr.EncodeSegments(segments, qr.Ecc(g.level), minVersion, maxVersion, mask, false)
	if err != nil {
		return Matrix{}, fmt.Errorf("%w: %v", ErrDataTooLong, err)
	}
	return Matrix{symbol: symbol, level: g.level}, nil
}

func segmentsFor(text, name string) ([]*qr.QrSegment, error) {
	if name == "SHIFT-JIS" {
		if kanji, err := qr.MakeKanji(text); err == nil {
			return []*qr.QrSegment{kanji}, nil
		}
	} else if validAlphabet(text, "0123456789") {
		segment, err := qr.MakeNumeric(text)
		return []*qr.QrSegment{segment}, err
	} else if validAlphabet(text, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:") {
		segment, err := qr.MakeAlphanumeric(text)
		return []*qr.QrSegment{segment}, err
	}

	charset := charsets[name]
	data, err := encodeBytes(text, name, charset.codec)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrUnencodable, name, err)
	}
	segment, err := qr.MakeBytes(data)
	if err != nil {
		return nil, err
	}
	if charset.eci == 0 {
		return []*qr.QrSegment{segment}, nil
	}
	eci, err := qr.MakeEci(charset.eci)
	if err != nil {
		return nil, err
	}
	return []*qr.QrSegment{eci, segment}, nil
}

func validAlphabet(text, alphabet string) bool {
	for _, c := range text {
		if !strings.ContainsRune(alphabet, c) {
			return false
		}
	}
	return true
}

type qrCharset struct {
	codec encoding.Encoding
	eci   int
}

var charsets = map[string]qrCharset{
	"ISO-8859-1":   {charmap.ISO8859_1, 0},
	"ISO-8859-2":   {charmap.ISO8859_2, 4},
	"ISO-8859-3":   {charmap.ISO8859_3, 5},
	"ISO-8859-4":   {charmap.ISO8859_4, 6},
	"ISO-8859-5":   {charmap.ISO8859_5, 7},
	"ISO-8859-6":   {charmap.ISO8859_6, 8},
	"ISO-8859-7":   {charmap.ISO8859_7, 9},
	"ISO-8859-8":   {charmap.ISO8859_8, 10},
	"ISO-8859-9":   {charmap.ISO8859_9, 11},
	"ISO-8859-10":  {charmap.ISO8859_10, 12},
	"ISO-8859-11":  {nil, 13},
	"ISO-8859-12":  {nil, 14},
	"ISO-8859-13":  {charmap.ISO8859_13, 15},
	"ISO-8859-14":  {charmap.ISO8859_14, 16},
	"ISO-8859-15":  {charmap.ISO8859_15, 17},
	"ISO-8859-16":  {charmap.ISO8859_16, 18},
	"SHIFT-JIS":    {japanese.ShiftJIS, 20},
	"WINDOWS-1250": {charmap.Windows1250, 21},
	"WINDOWS-1251": {charmap.Windows1251, 22},
	"WINDOWS-1252": {charmap.Windows1252, 23},
	"WINDOWS-1256": {charmap.Windows1256, 24},
	"UTF-16BE":     {unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM), 25},
	"UTF-8":        {unicode.UTF8, 26},
	"ASCII":        {nil, 27},
	"GBK":          {simplifiedchinese.GBK, 29},
	"EUC-KR":       {korean.EUCKR, 30},
}

func encodeBytes(text, name string, codec encoding.Encoding) ([]byte, error) {
	if codec != nil {
		return codec.NewEncoder().Bytes([]byte(text))
	}
	if name == "ISO-8859-12" {
		return nil, fmt.Errorf("character encoding is unavailable in byte mode")
	}
	data := make([]byte, 0, len(text))
	for _, c := range text {
		switch {
		case c <= 0x7f:
			data = append(data, byte(c))
		case name == "ISO-8859-11" && c <= 0xa0:
			data = append(data, byte(c))
		case name == "ISO-8859-11" && (c >= 0x0e01 && c <= 0x0e3a || c >= 0x0e3f && c <= 0x0e5b):
			data = append(data, byte(c-0x0e00+0xa0))
		default:
			return nil, fmt.Errorf("character %U is not representable", c)
		}
	}
	return data, nil
}
