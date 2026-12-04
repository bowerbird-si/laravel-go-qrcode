package qrcode

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/common"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"
)

type encodingFixture struct {
	ID  string
	Out struct {
		Source   []byte `json:"source_b64"`
		Segment  []byte `json:"segment_b64"`
		Encoding string
		ECC      string
		Mode     string
		ECI      *int
		Version  int
		Mask     int
		Modules  []string
		Error    *struct{ Message string }
	}
}

func TestOracleEncoding(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/encoding.json")
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct{ Cases []encodingFixture }
	if err := json.Unmarshal(data, &oracle); err != nil {
		t.Fatal(err)
	}
	if len(oracle.Cases) == 0 {
		t.Fatal("PHP encoding fixture contains no cases")
	}
	for _, fixture := range oracle.Cases {
		t.Run(fixture.ID, func(t *testing.T) {
			checkEncodingFixture(t, fixture)
		})
	}
}

func checkEncodingFixture(t *testing.T, f encodingFixture) {
	t.Helper()
	c := f.Out
	level, ok := map[string]Level{"L": Low, "M": Medium, "Q": Quartile, "H": High}[c.ECC]
	if !ok {
		t.Fatalf("unknown oracle correction level %q", c.ECC)
	}
	g, err := New(Encoding(c.Encoding), ErrorCorrection(level))
	if f.ID == "unknown-encoding-byte" {
		if !errors.Is(err, ErrInvalidOption) {
			t.Fatalf("New: %v, want invalid encoding option", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	text := string(c.Source)
	automatic, err := g.Encode(text)
	switch f.ID {
	case "empty", "unrepresentable", "invalid-source-ff", "iso8859-12-byte", "too-long":
		want := ErrUnencodable
		if f.ID == "empty" {
			want = ErrInvalidPayload
		}
		if f.ID == "too-long" {
			want = ErrDataTooLong
		}
		if c.Error == nil || !errors.Is(err, want) {
			t.Fatalf("Encode: %v, want %v (PHP: %+v)", err, want, c.Error)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if automatic.Level() != level || automatic.Version() < 1 || automatic.Version() > 40 {
		t.Fatalf("invalid automatic matrix metadata: v%d level %d", automatic.Version(), automatic.Level())
	}
	if f.ID == "exact-fit-m" && (c.Version != 2 || automatic.Version() != 1) {
		t.Fatalf("exact-fit behavior: PHP version %d, Go version %d", c.Version, automatic.Version())
	}
	if !strings.HasPrefix(f.ID, "shift-jis-") {
		if c.Error != nil {
			t.Fatalf("unhandled PHP error: %+v", c.Error)
		}
		controlled, err := g.encode(text, c.Version, c.Version, c.Mask)
		if err != nil {
			t.Fatal(err)
		}
		assertExactModules(t, controlled, c.Modules)
		different := automatic.Version() != c.Version || automaticMaskDiffers(t, automatic, c.Mask)
		if matchesModules(automatic, c.Modules) == different {
			t.Fatal("automatic matrix change does not agree with the reported version and mask")
		}
		assertSegment(t, automatic, c.Mode, c.ECI, c.Segment)
	} else {
		eci := 20
		switch f.ID {
		case "shift-jis-broken-kanji", "shift-jis-underscore-kanji":
			assertSegment(t, automatic, "kanji", nil, nil)
		case "shift-jis-broken-ascii-even":
			assertSegment(t, automatic, "byte", &eci, []byte("AB"))
		case "shift-jis-broken-mixed-even":
			assertSegment(t, automatic, "byte", &eci, []byte{0x41, 0x42, 0x93, 0xfa})
		case "shift-jis-mixed":
			assertSegment(t, automatic, "byte", &eci, c.Segment)
		default:
			t.Fatal("missing Shift-JIS regression expectation")
		}
	}

	// This decoder lacks five ISO-8859 ECI entries. The exact matrix above
	// checks every function and data module. assertSegment reads their byte segments directly.
	if c.ECI != nil {
		switch *c.ECI {
		case 8, 10, 12, 13, 16:
			return
		}
	}
	modules := make([][]bool, automatic.Size())
	for y := range modules {
		modules[y] = make([]bool, automatic.Size())
		for x := range modules[y] {
			modules[y][x] = automatic.At(x, y)
		}
	}
	hints := map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_CHARACTER_SET: "ISO-8859-1"}
	decoded, err := decoder.NewDecoder().DecodeBoolMap(modules, hints)
	if err != nil {
		t.Fatalf("decode automatic matrix: %v", err)
	}
	if got := decoded.GetText(); got != text {
		t.Fatalf("decoded text %q, want %q", got, text)
	}
	if c.Mode == "byte" && !strings.HasPrefix(f.ID, "shift-jis-") {
		if got := decoded.GetByteSegments(); len(got) != 1 || !bytes.Equal(got[0], c.Segment) {
			t.Fatalf("decoded segment bytes %x, PHP %x", got, c.Segment)
		}
	}
}

func assertExactModules(t *testing.T, matrix Matrix, rows []string) {
	t.Helper()
	if matrix.Size() != len(rows) {
		t.Fatalf("symbol width %d, PHP %d", matrix.Size(), len(rows))
	}
	for y, row := range rows {
		if len(row) != matrix.Size() {
			t.Fatalf("invalid PHP matrix width %d at row %d", len(row), y)
		}
		for x := range row {
			if matrix.At(x, y) != (row[x] == '1') {
				t.Fatalf("module at (%d,%d) differs from PHP", x, y)
			}
		}
	}
}

func matchesModules(matrix Matrix, rows []string) bool {
	if matrix.Size() != len(rows) {
		return false
	}
	for y, row := range rows {
		for x := range row {
			if matrix.At(x, y) != (row[x] == '1') {
				return false
			}
		}
	}
	return true
}

func qrParser(t *testing.T, matrix Matrix) *decoder.BitMatrixParser {
	t.Helper()
	raw, err := gozxing.NewBitMatrix(matrix.Size(), matrix.Size())
	if err != nil {
		t.Fatal(err)
	}
	for y := range matrix.Size() {
		for x := range matrix.Size() {
			if matrix.At(x, y) {
				raw.Set(x, y)
			}
		}
	}
	parser, err := decoder.NewBitMatrixParser(raw)
	if err != nil {
		t.Fatal(err)
	}
	return parser
}

func automaticMaskDiffers(t *testing.T, matrix Matrix, phpMask int) bool {
	t.Helper()
	format, err := qrParser(t, matrix).ReadFormatInformation()
	if err != nil {
		t.Fatal(err)
	}
	return int(format.GetDataMask()) != phpMask
}

func assertSegment(t *testing.T, matrix Matrix, wantMode string, wantECI *int, wantBytes []byte) {
	t.Helper()
	parser := qrParser(t, matrix)
	format, err := parser.ReadFormatInformation()
	if err != nil {
		t.Fatal(err)
	}
	wantLevel := [...]decoder.ErrorCorrectionLevel{
		decoder.ErrorCorrectionLevel_L, decoder.ErrorCorrectionLevel_M,
		decoder.ErrorCorrectionLevel_Q, decoder.ErrorCorrectionLevel_H,
	}[matrix.Level()]
	if format.GetErrorCorrectionLevel() != wantLevel {
		t.Fatalf("format ECC %v, want %v", format.GetErrorCorrectionLevel(), wantLevel)
	}
	version, err := parser.ReadVersion()
	if err != nil {
		t.Fatal(err)
	}
	codewords, err := parser.ReadCodewords()
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := decoder.DataBlock_GetDataBlocks(codewords, version, wantLevel)
	if err != nil {
		t.Fatal(err)
	}
	var data []byte
	for _, block := range blocks {
		data = append(data, block.GetCodewords()[:block.GetNumDataCodewords()]...)
	}
	bits := common.NewBitSource(data)
	read := func(width int) int {
		t.Helper()
		value, err := bits.ReadBits(width)
		if err != nil {
			t.Fatalf("read %d bits: %v", width, err)
		}
		return value
	}
	mode := read(4)
	if wantECI != nil {
		if mode != decoder.Mode_ECI.GetBits() {
			t.Fatalf("first mode %d, want ECI", mode)
		}
		if eci := read(8); eci != *wantECI {
			t.Fatalf("ECI %d, want %d", eci, *wantECI)
		}
		mode = read(4)
	}
	modes := map[string]*decoder.Mode{
		"numeric": decoder.Mode_NUMERIC, "alphanumeric": decoder.Mode_ALPHANUMERIC,
		"byte": decoder.Mode_BYTE, "kanji": decoder.Mode_KANJI,
	}
	if want, ok := modes[wantMode]; !ok || mode != want.GetBits() {
		t.Fatalf("mode %d, want %s", mode, wantMode)
	}
	if wantMode != "byte" {
		return
	}
	count := read(decoder.Mode_BYTE.GetCharacterCountBits(version))
	if count != len(wantBytes) {
		t.Fatalf("byte mode length %d, want %d", count, len(wantBytes))
	}
	got := make([]byte, count)
	for i := range got {
		got[i] = byte(read(8))
	}
	if !bytes.Equal(got, wantBytes) {
		t.Fatalf("segment bytes %x, want %x", got, wantBytes)
	}
}
