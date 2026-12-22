package floatmech

import (
	"fmt"
	"strconv"
	"strings"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil040 struct {
}

// validateFloatNumStr validates the structural format of a decimal
// number string and classifies it as either a FloatingPointValueState
// or a ScientificNotationValueState. It rejects empty strings, leading
// or trailing whitespace, misplaced minus signs, and scientific notation
// exponents outside the range [-maxSciExp, maxSciExp].
//
// Input Parameters
// ----------------
//
// floatNumStr string
// The numeric string to validate. Must be a non-empty decimal number
// without surrounding whitespace. A minus sign, if present, may only
// appear at the first position of the mantissa.
//
// Return Parameters
// -----------------
//
// NumericValueTypeState
// Returns FloatingPointValueState or ScientificNotationValueState
// indicating the classified numeric type of the validated string.
//
// error
// Returns an error if the string fails any validation check; otherwise
// returns nil.
func (df4 *decimalFloatUtil040) validateFloatNumStr(
	floatNumStr string) (NumericValueTypeState, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0004000.go",
		"decimalFloatUtil040",
		"validateFloatNumStr()")

	numValueType := InvalidNumericValueTypeState

	if len(floatNumStr) == 0 {

		return numValueType, errGenericCfg.GetErrorNativeToFunction(
			"Input parameter 'floatNumStr' is an empty string",
			"",
			"",
			"",
			fmt.Sprintf("s = '%s'", floatNumStr),
			"Input Parameter 'floatNumStr' number string cannot be empty")
	}

	if strings.TrimSpace(floatNumStr) != floatNumStr {

		return numValueType, errGenericCfg.GetErrorNativeToFunction(
			"'floatNumStr' has leading or trailing whitespace",
			"",
			"",
			"",
			fmt.Sprintf(" floatNumStr = '%q'", floatNumStr),
			"Input Parameter 'floatNumStr' number string cannot have leading or trailing whitespace.")
	}

	// Start checking for scientific notation
	// Split at 'e' or 'E' if scientific notation is present
	mantissa := floatNumStr

	// Test for scientific notation.
	// If scientific notation discovered, apply additional
	// validation tests. Otherwise, skip scientific notation
	// test and proceed to check for minus sign.
	if idx := strings.IndexAny(floatNumStr, "eE"); idx != -1 {
		mantissa = floatNumStr[:idx]
		exponent := floatNumStr[idx+1:]

		if len(mantissa) == 0 || len(exponent) == 0 {

			return numValueType, errGenericCfg.GetErrorNativeToFunction(
				"if len(mantissa) == 0 OR len(exponent) == 0",
				"",
				"",
				"",
				fmt.Sprintf("Input Parameter floatNumStr = '%q'", mantissa),
				"Input Parameter 'floatNumStr' is a malformed scientific notation.")
		}

		// In the exponent, '-' is only allowed at index 0 of the exponent part
		if expMinus := strings.LastIndexByte(exponent, '-'); expMinus > 0 {

			return numValueType, errGenericCfg.GetErrorNativeToFunction(
				"expMinus := strings.LastIndexByte(exponent, '-'); expMinus > 0",
				"",
				"",
				"",
				fmt.Sprintf("Input Parameter floatNumStr = '%q' is malformed scientific notation", floatNumStr),
				"Scientific notation exponent minus sign must immediately follow 'e'/'E'.")
		}

		// Parse the exponent as an int64 to catch both malformed digits and huge magnitudes
		sciExp, err := strconv.ParseInt(exponent, 10, 64)

		if err != nil {

			return numValueType, errGenericCfg.GetErrorFromFunctionCall(
				"",
				"strconv.ParseInt(exponent, 10, 64)",
				fmt.Sprintf("Input Parameter floatNumStr = '%q'", floatNumStr),
				fmt.Sprintf("invalid or out-of-range scientific notation exponent in %q", floatNumStr),
				err)
		}

		if sciExp > maxSciExp || sciExp < -maxSciExp {

			return numValueType, errGenericCfg.GetErrorNativeToFunction(
				"if sciExp > maxSciExp || sciExp < -maxSciExp",
				"",
				"",
				"",
				"",
				fmt.Sprintf("scientific notation exponent %d exceeds allowed range [-%d, %d]", sciExp, maxSciExp, maxSciExp))
		}

		numValueType = ScientificNotationValueState
	}

	// For scientific notation, the mantissa (base), '-' is only
	// allowed at index 0.
	//
	// Likewise for integer of floating point number strings, '-' is
	// only allowed at index 0.
	if idx := strings.LastIndexByte(mantissa, '-'); idx > 0 {

		return numValueType, errGenericCfg.GetErrorNativeToFunction(
			"if idx := strings.LastIndexByte(floatNumStr, '-'); idx > 0",
			"",
			"",
			"",
			"",
			fmt.Sprintf("minus sign must be in the first string position: %q", floatNumStr))
	}

	if numValueType != ScientificNotationValueState {
		numValueType = FloatingPointValueState
	}

	return numValueType, nil
}
