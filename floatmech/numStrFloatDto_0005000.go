package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFloatUtil050 provides internal normalization utilities for
// the integer digit string elements of NumStrFloatDto objects.
type numStrFloatUtil050 struct{}

// normalizeIntDigitStr normalizes a raw integer digit string by
// stripping leading zeros, recording the sign characters and
// producing a validated *NumStrIntDto object.
//
// # Input Parameters
//
// rawIntDigitStr string
// The raw integer digit character sequence to normalize.
//
// # Return Parameters
//
// *NumStrIntDto
// Returns a validated NumStrIntDto object on success.  On error,
// returns an empty, invalid NumStrIntDto object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if 'rawIntDigitStr' is empty, or if
// post-parse validation of the normalized object fails.
func (nsfU50 *numStrFloatUtil050) normalizeIntDigitStr(rawIntDigitStr string) (normalizedIntDigitDto *NumStrIntDto, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0005000.go",
		"numStrFloatUtil050",
		"normalizeIntDigitStr()")

	if nsfU50 == nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatUtil050", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	rawIntRunes := []rune(rawIntDigitStr)

	if len(rawIntRunes) == 0 {
		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"rawIntDigitStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'rawIntDigitStr' is an empty string")
	}

	normalizedIntDigitDto = new(NumStrIntDto).NewNumStrIntDto()

	numOfNonZeroIntDigitsFound := 0

	for _, char := range rawIntRunes {

		if char >= '1' && char <= '9' {

			normalizedIntDigitDto.intDigitsAbsValueRunes =
				append(normalizedIntDigitDto.intDigitsAbsValueRunes, char)

			numOfNonZeroIntDigitsFound++

			continue
		}

		// Do Not Allow Leading Zeros
		if char == '0' && numOfNonZeroIntDigitsFound > 0 {

			normalizedIntDigitDto.intDigitsAbsValueRunes =
				append(normalizedIntDigitDto.intDigitsAbsValueRunes, char)

			continue
		}

		if char == '-' &&
			numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingMinusSign = true

			continue
		}

		if char == '+' &&
			numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingPlusSign = true
			continue
		}

		if char == '(' && numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingParenSign = true

			continue
		}

		if char == ')' && numOfNonZeroIntDigitsFound > 0 &&
			!normalizedIntDigitDto.hasTrailingParenSign {

			normalizedIntDigitDto.hasTrailingParenSign = true
		}

	}

	lenNormalizedIntRunes := len(normalizedIntDigitDto.intDigitsAbsValueRunes)

	if lenNormalizedIntRunes == 0 {
		normalizedIntDigitDto.intDigitsAbsValueRunes =
			append(normalizedIntDigitDto.intDigitsAbsValueRunes, '0')
	}

	_, err = normalizedIntDigitDto.IsValidOnError()

	if err != nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"", "",
			err)
	}

	return normalizedIntDigitDto, nil
}
