// Package decimal parses and displays fixed-point values.
package decimal

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// USDCScale is the base-10 exponent used to store USDC amounts.
// Multiply an amount in USDC by 10^USDCScale to express it in integer subunits.
const USDCScale = 6
const defaultFractionDigits = 2

// Parse converts a decimal with an optional leading sign to a scaled integer.
// It rejects excess fractional digits and values that exceed the int64 range.
func Parse(input string, scale int) (int64, error) {

	whole, fraction, hasFraction := strings.Cut(input, ".")
	if whole == "" || whole == "+" || whole == "-" ||
		(hasFraction && (len(fraction) == 0 || len(fraction) > scale)) {

		return 0, fmt.Errorf("expected a decimal with up to %d fractional digits", scale)
	}

	// Scale the digits before parsing so the range check covers the entire value.
	digits := whole + fraction + strings.Repeat("0", scale-len(fraction))
	value, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {

		return 0, errors.New("invalid decimal or value outside the supported range")
	}

	return value, nil
}

// Format renders a scaled integer with two fractional digits.
// Scale is the number of decimal places encoded in value.
func Format(value int64, scale int) string {

	return FormatWithPrecision(value, scale, defaultFractionDigits)
}

// FormatWithPrecision converts a scaled integer to float64 for rounded display
// with fractionDigits decimal places.
func FormatWithPrecision(value int64, scale, fractionDigits int) string {

	return fmt.Sprintf("%.*f", fractionDigits, float64(value)/math.Pow10(scale))
}
