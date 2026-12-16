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
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to the host NumStrIntDto object receiving the parsed
// integer digits.  This parameter must be a non-nil pointer.
//
// pureIntDigitsStr string
// The integer digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, if the input string is empty, or if post-parse
// validation of the host fails.
func (nsiUtil50 *numStrIntDtoUtil050) setPureIntDigits(
	nsIntDto *NumStrIntDto, pureIntDigitsStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0005000.go",
		"numStrIntDtoUtil050",
		"setPureIntDigits()")

	if nsiUtil50 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil50", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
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

	var err1, err2 error

	tempNumStrIntDto := new(NumStrIntDto)

	err1 = new(numStrIntDtoUtil060).setEmptyAndInvalid(tempNumStrIntDto)

	if err1 != nil {
		err2 = errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndInvalid()",
			"", "",
			err1)

		return err2
	}

	numOfNonZeroDigits := 0

	inputRunes := []rune(pureIntDigitsStr)

	foundZeroDigit := false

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

		err1 = errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("pureIntDigitsStr = %s", pureIntDigitsStr),
			"", "", "",
			"No integer digits parsed in 'pureIntDigitsStr'",
			"Error: Input parameter 'pureIntDigitsStr' contained no valid integer digits.")

		return err1
	}

	tempNumStrIntDto.isPopulated = true

	tempNumStrIntDto.numType.SetInteger()

	if tempNumStrIntDto.hasLeadingParenSign && tempNumStrIntDto.hasTrailingParenSign {
		tempNumStrIntDto.hasLeadingTrailingParenSigns = true
	}

	if tempNumStrIntDto.hasLeadingPlusSign {

		tempNumStrIntDto.numericSign.SetPositive()

	} else if tempNumStrIntDto.hasLeadingTrailingParenSigns {

		tempNumStrIntDto.numericSign.SetNegative()

	} else if tempNumStrIntDto.hasLeadingMinusSign {

		tempNumStrIntDto.numericSign.SetNegative()

	} else {

		tempNumStrIntDto.numericSign.SetPositive()
	}

	tempNumStrIntDto.isValid = true

	tempNumStrIntDto.isValid, err1 = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(tempNumStrIntDto)

	if err1 != nil {

		err2 = errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(tempNumStrIntDto)",
			"The parsed number string was judged invalid",
			"",
			err1)

		return err2
	}

	err1 = new(numStrIntDtoUtil030).cloneInto(tempNumStrIntDto, nsIntDto)

	if err1 != nil {

		err2 = errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto(tempNumStrIntDto, nsIntDto)",
			"",
			"",
			err1)

		return err2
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
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to the host NumStrIntDto object being reset to the
// zero and valid state.  This parameter must be a non-nil
// pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, or if the underlying empty and invalid reset
// fails.
func (nsiUtil50 *numStrIntDtoUtil050) setNumStrIntDtoZeroAndValid(
	nsIntDto *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0005000.go",
		"numStrIntDtoUtil050",
		"setNumStrIntDtoZeroAndValid()")

	if nsiUtil50 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiUtil50", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsIntDto == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' (*NumStrIntDto) is a nil pointer")

	}

	err := new(numStrIntDtoUtil060).setEmptyAndInvalid(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndValid",
			"",
			"",
			err)
	}

	nsIntDto.isValid = true
	nsIntDto.intDigitsAbsValueRunes = make([]rune, 1)
	nsIntDto.intDigitsAbsValueRunes[0] = '0'
	nsIntDto.isPopulated = true
	nsIntDto.numType.SetInteger()
	nsIntDto.numericSign.SetPositive()
	nsIntDto.valueIsZero = true

	return nil
}
