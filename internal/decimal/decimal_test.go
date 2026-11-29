package decimal

import (
	"math"
	"testing"
)

func TestParsesExactDecimals(t *testing.T) {

	for _, test := range []struct {
		input string
		scale int
		want  int64
	}{
		{"0", 2, 0},
		{"0.01", 2, 1},
		{"5.2", 2, 5_20},
		{"+5.2", 2, 5_20},
		{"-5.2", 2, -5_20},
		{"-0.01", 2, -1},
		{"50", 2, 50_00},
		{"99.99", 2, 99_99},
		{"0", USDCScale, 0},
		{"0.000001", USDCScale, 1},
		{"17.5", USDCScale, 17_500_000},
		{"198.495001", USDCScale, 198_495_001},
		{"9223372036854.775807", USDCScale, math.MaxInt64},
		{"-9223372036854.775808", USDCScale, math.MinInt64},
	} {
		value, err := Parse(test.input, test.scale)
		if err != nil || value != test.want {

			t.Fatalf("parsed %q as %d, %v, want %d", test.input, value, err, test.want)
		}
	}
}

func TestFormatsTwoFractionalDigitsByDefault(t *testing.T) {

	for _, test := range []struct {
		value int64
		scale int
		want  string
	}{
		{198_495_001, USDCScale, "198.50"},
		{-198_495_001, USDCScale, "-198.50"},
		{0, USDCScale, "0.00"},
		{70_59, 2, "70.59"},
		{12, 0, "12.00"},
	} {
		if got := Format(test.value, test.scale); got != test.want {

			t.Fatalf("formatted %d with %d stored fractional digits as %s, want %s",
				test.value, test.scale, got, test.want)
		}
	}
}

func TestFormatsDecimalsAtTheRequestedPrecision(t *testing.T) {

	for _, test := range []struct {
		value          int64
		scale          int
		fractionDigits int
		want           string
	}{
		{70_59, 2, 0, "71"},
		{5_20, 2, 3, "5.200"},
		{198_495_001, USDCScale, USDCScale, "198.495001"},
	} {
		if got := FormatWithPrecision(test.value, test.scale, test.fractionDigits); got != test.want {

			t.Fatalf("formatted %d with %d stored digits and %d displayed digits as %s, want %s",
				test.value, test.scale, test.fractionDigits, got, test.want)
		}
	}
}

func TestRejectsInvalidOrOutOfRangeDecimals(t *testing.T) {

	for _, test := range []struct {
		scale  int
		inputs []string
	}{
		{2, []string{"-", "+", "+-1", ".5", "-.5", "+.5", "2.", "2.003", "1e1", "5.0.1", "5.ab"}},
		{6, []string{"", ".50", "1.", "1.0000001", "1e2", "5.0.1", "9223372036854.775808", "-9223372036854.775809"}},
	} {
		for _, input := range test.inputs {
			if _, err := Parse(input, test.scale); err == nil {

				t.Fatalf("accepted invalid decimal %q at scale %d", input, test.scale)
			}
		}
	}
}
