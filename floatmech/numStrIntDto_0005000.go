package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrIntDtoUtil050 provides internal parsing utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil050 struct{}

// setPureIntDigits parses the incoming pure integer digit string
// and populates the host NumStrIntDto object's
// 'intDigitsAbsValueRunes' slice with the decimal digit characters
// found while recording leading and trailing sign characters in the
// corresponding sign flag member variables.
//
// Leading '+', '-' and '(' sign characters are recorded only when
// they precede any non-zero digit.  A trailing ')' character is
// recorded once at least one digit has been seen.  If no digit
// characters are found, a single '0' digit is stored so the host
// always holds at least one integer digit.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsIntDto *NumStrIntDto
// Pointer to the host NumStrIntDto object receiving the parsed
// integer digits.  This parameter must be a non-nil pointer.
//
// pureIntDigitsStr string
// The integer digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, if the input string is empty, or if post-parse
// validation of the host fails.
func (nsiDtoUtil050 *numStrIntDtoUtil050) setPureIntDigits(
	nsIntDto *NumStrIntDto, pureIntDigitsStr string, thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0005000.go",
		"numStrIntDtoUtil050",
		"setPureIntDigits()")

	if nsiDtoUtil050 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil050", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil050' is a 'nil' pointer")
	}

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	if len(pureIntDigitsStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"pureIntDigitsStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'pureIntDigitsStr' is an empty string")
	}

	if len(thousandsSeparatorStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr",
			"",
			"",
			"",
			"thousandsSeparatorStr = \"\"",
			"Error: Input parameter 'thousandsSeparatorStr' is an empty string")
	}

	thousandsSeparatorRunes := []rune(thousandsSeparatorStr)

	lenThousandsSeparatorRunes := len(thousandsSeparatorRunes)

	if lenThousandsSeparatorRunes == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr",
			"",
			"",
			"",
			"thousandsSeparatorStr = 0 runes",
			"Error: Input parameter 'thousandsSeparatorStr' produced a zero rune array")
	}

	if lenThousandsSeparatorRunes > maxThousandsSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr",
			"",
			"",
			"",
			fmt.Sprintf("thousandsSeparatorStr rune length = %d runes\n"+
				"thousandsSeparatorStr = '%s'", lenThousandsSeparatorRunes, thousandsSeparatorStr),
			fmt.Sprintf("Error: Input parameter 'thousandsSeparatorStr' exceeded the maximum rune length of %d characters", maxThousandsSeparatorRunes))
	}

	var err1 error

	tempNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err1 = new(numStrIntDtoUtil060).setEmptyAndInvalid(tempNumStrIntDto)

	if err1 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndInvalid()",
			"", "",
			err1)
	}

	numOfNonZeroDigits := 0

	inputRunes := []rune(pureIntDigitsStr)

	foundZeroDigit := false

	tempNumStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)

	for _, char := range inputRunes {

		if char == '0' {

			foundZeroDigit = true

			if numOfNonZeroDigits > 0 {

				tempNumStrIntDto.intDigitsAbsValueRunes = append(tempNumStrIntDto.intDigitsAbsValueRunes, char)

				tempNumStrIntDto.isPopulated = true

			}

			continue
		}

		if char >= '1' && char <= '9' {

			tempNumStrIntDto.intDigitsAbsValueRunes =
				append(tempNumStrIntDto.intDigitsAbsValueRunes, char)

			numOfNonZeroDigits++

			tempNumStrIntDto.isPopulated = true

			tempNumStrIntDto.hasTrailingParenSign = false

			continue

		}

		if char == '+' {

			if numOfNonZeroDigits == 0 &&
				!tempNumStrIntDto.hasLeadingMinusSign &&
				!tempNumStrIntDto.hasLeadingParenSign &&
				!tempNumStrIntDto.hasTrailingParenSign &&
				!tempNumStrIntDto.hasLeadingPlusSign {

				tempNumStrIntDto.hasLeadingPlusSign = true
			}

			continue
		}

		if char == '-' {

			if numOfNonZeroDigits == 0 &&
				!tempNumStrIntDto.hasLeadingMinusSign &&
				!tempNumStrIntDto.hasLeadingParenSign &&
				!tempNumStrIntDto.hasTrailingParenSign &&
				!tempNumStrIntDto.hasLeadingPlusSign {

				tempNumStrIntDto.hasLeadingMinusSign = true
			}

			continue
		}

		if char == '(' {

			if numOfNonZeroDigits == 0 &&
				!tempNumStrIntDto.hasLeadingMinusSign &&
				!tempNumStrIntDto.hasLeadingParenSign &&
				!tempNumStrIntDto.hasTrailingParenSign &&
				!tempNumStrIntDto.hasLeadingPlusSign {

				tempNumStrIntDto.hasLeadingParenSign = true
			}

			continue
		}

		if char == ')' {

			if numOfNonZeroDigits == 0 &&
				!tempNumStrIntDto.hasTrailingParenSign {

				tempNumStrIntDto.hasTrailingParenSign = true
			}
		}
	} // End of 'for' loop

	tempNumStrIntDto.numIntegerDigits = uint(len(tempNumStrIntDto.intDigitsAbsValueRunes))

	if tempNumStrIntDto.numIntegerDigits == 0 && foundZeroDigit {

		tempNumStrIntDto.intDigitsAbsValueRunes =
			append(tempNumStrIntDto.intDigitsAbsValueRunes, '0')

		tempNumStrIntDto.numIntegerDigits = uint(len(tempNumStrIntDto.intDigitsAbsValueRunes))
	}

	if len(tempNumStrIntDto.intDigitsAbsValueRunes) == 0 {

		tempNumStrIntDto.numIntegerDigits = 0

		return errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("pureIntDigitsStr = %s", pureIntDigitsStr),
			"", "", "",
			"No integer digits parsed in 'pureIntDigitsStr'",
			"Error: Input parameter 'pureIntDigitsStr' contained no valid integer digits.")
	}

	tempNumStrIntDto.isPopulated = true

	tempNumStrIntDto.numType.SetInteger()

	if tempNumStrIntDto.hasLeadingParenSign && tempNumStrIntDto.hasTrailingParenSign {
		tempNumStrIntDto.hasLeadingTrailingParenSigns = true
	}

	if tempNumStrIntDto.hasLeadingPlusSign {

		tempNumStrIntDto.numericSign.SetPositiveSign()

	} else if tempNumStrIntDto.hasLeadingTrailingParenSigns {

		tempNumStrIntDto.numericSign.SetNegativeSign()

	} else if tempNumStrIntDto.hasLeadingMinusSign {

		tempNumStrIntDto.numericSign.SetNegativeSign()

	} else {

		tempNumStrIntDto.numericSign.SetPositiveSign()
	}

	tempNumStrIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSeparatorRunes)

	for i := range lenThousandsSeparatorRunes {

		tempNumStrIntDto.thousandsSeparatorRunes[i] = thousandsSeparatorRunes[i]

	}

	tempNumStrIntDto.isValid = true

	nStrIntDtoU020 := new(numStrIntDtoUtil020)

	tempNumStrIntDto.isValid, err1 = nStrIntDtoU020.isValidOnErrorNumStrIntDto(tempNumStrIntDto)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(tempNumStrIntDto)",
			"The parsed number string generated an invalid temp NumStrIntDto",
			"",
			err1)
	}

	err1 = new(numStrIntDtoUtil030).cloneInto(tempNumStrIntDto, nsIntDto)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto(tempNumStrIntDto, nsIntDto)",
			"",
			"",
			err1)
	}

	_, err1 = nStrIntDtoU020.isValidOnErrorNumStrIntDto(nsIntDto)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(nsIntDto)",
			"The temporary NumStrIntDto converted to an invalid final NumStrIntDto",
			"",
			err1)
	}

	return nil
}

// setNumStrIntDtoZeroAndValid resets the host NumStrIntDto object
// to a valid state with a numeric value of zero.
//
// The host object's 'intDigitsAbsValueRunes' slice is set to a
// single '0' digit, the numeric sign is set to positive, and the
// object's 'isValid', 'isPopulated' and 'valueIsZero' flags are
// set accordingly.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsIntDto *NumStrIntDto
// Pointer to the host NumStrIntDto object being reset to the
// zero and valid state.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, or if the underlying empty and invalid reset
// fails.
func (nsiDtoUtil050 *numStrIntDtoUtil050) setNumStrIntDtoZeroAndValid(
	nsIntDto *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0005000.go",
		"numStrIntDtoUtil050",
		"setNumStrIntDtoZeroAndValid()")

	if nsiDtoUtil050 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil050", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil050' is a 'nil' pointer")
	}

	if nsIntDto == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' (*NumStrIntDto) is a nil pointer")

	}

	new(numStrIntDtoUtil090).setValidAndZeroNumStrIntDto(nsIntDto)

	return nil
}
