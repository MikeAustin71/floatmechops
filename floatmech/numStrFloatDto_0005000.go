package floatmech

import (
	"fmt"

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
// thousandsSeparator string
// A string containing one or more characters defining the thousands
// separator. The thousands separator will be stored for later use in
// displaying this integer value in a number string. If this string
// is empty an error will be returned. Likewise, if the string
// consists of more than five characters, an error will be returned.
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
func (nsfU50 *numStrFloatUtil050) normalizeIntDigitStr(rawIntDigitStr string, thousandsSeparator string) (normalizedIntDigitDto *NumStrIntDto, err error) {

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

	if len(rawIntDigitStr) == 0 {
		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterOutOfRange(
			"rawIntDigitStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'rawIntDigitStr' is an empty string")
	}

	normalizedIntDigitDto = new(NumStrIntDto).NewNumStrIntDto()

	err = normalizedIntDigitDto.SetPureIntDigits(rawIntDigitStr, "", thousandsSeparator)

	if err != nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits()",
			fmt.Sprintf("rawIntDigitStr = %s", rawIntDigitStr),
			"",
			err)
	}

	return normalizedIntDigitDto, nil
}
