package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil020 provides internal normalization utilities for
// raw floating point number strings.
type numStrFloatUtil020 struct{}

// normalizeRawNumStrWithReqFracDigits normalizes a raw floating
// point number string, ensuring the fractional component contains
// at least the required number of fractional digits.
//
// # Input Parameters
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// # Return Parameters
//
// normalizedNumStr string
// The normalized, absolute-value number string.
//
// numSign *NumericSignType
// The numeric sign of the normalized value.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if any input parameter is invalid,
// or if a subordinate operation fails.
func (nsfU20 *numStrFloatUtil020) normalizeRawNumStrWithReqFracDigits(
	rawNumStr string,
	decimalSeparatorStr string,
	thousandsSeparatorStr string,
	requiredFracDigits uint) (normalizedNumStr string, numSign *NumericSignType, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0002000.go",
		"numStrFloatUtil020",
		"normalizeRawNumStrWithReqFracDigits()")

	if nsfU20 == nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterNilPointer(
				"numStrFloatUtil020", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	if len(rawNumStr) == 0 {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterOutOfRange(
				"rawNumStr", "", "", "",
				"Invalid method input parameter",
				"Error: Input parameter 'rawNumStr' is an empty string")
	}

	if len(decimalSeparatorStr) == 0 {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorInputParameterOutOfRange(
				"decimalSeparatorStr", "", "", "",
				"Invalid method input parameter",
				"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	numStrFloat := new(NumStrFloatDto).NewNumStrFloatDto()

	err = new(numStrFloatUtil030).setNumStrFloat(numStrFloat, rawNumStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil030",
				"setNumStrFloat()",
				"",
				"",
				err)
	}

	numFracDigits, err := numStrFloat.GetNumFractionalDigits()

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFloatDto",
				"GetNumFractionalDigits()",
				"",
				"",
				err)
	}

	if requiredFracDigits > numFracDigits {

		deltaFracDigits := requiredFracDigits - numFracDigits

		err = numStrFloat.ExtendFracDigitsWithZero(deltaFracDigits)

		if err != nil {
			return "",
				new(NumericSignType),
				errGenericCfg.GetErrorFromFunctionCall(
					"NumStrFloatDto",
					"ExtendFracDigitsWithZero()",
					"",
					"",
					err)
		}
	}

	normalizedNumStr, err = numStrFloat.GetAbsValFloatNumStr()

	if err != nil {
		return "",
			new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFloatDto",
				"GetAbsValFloatNumStr()",
				"",
				"",
				err)
	}

	numSign = numStrFloat.numericSign.CloneNoError()

	return normalizedNumStr, numSign, nil
}
