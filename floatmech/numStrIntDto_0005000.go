package floatmech

import (
	"errors"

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

	err := new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	if err != nil {
		errSetInvalid := errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"setInvalid()",
			"", "",
			err)

		return errSetInvalid
	}

	numOfNonZeroDigits := 0

	inputRunes := []rune(pureIntDigitsStr)

	for _, char := range inputRunes {

		if char == '0' {

			if numOfNonZeroDigits > 0 {

				nsIntDto.intDigitsAbsValueRunes = append(nsIntDto.intDigitsAbsValueRunes, char)

			}

			continue
		}

		if char >= '1' && char <= '9' {

			nsIntDto.intDigitsAbsValueRunes =
				append(nsIntDto.intDigitsAbsValueRunes, char)

			numOfNonZeroDigits++

			nsIntDto.hasTrailingParenSign = false

			continue

		}

		if char == '+' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingPlusSign = true
			}

			continue
		}

		if char == '-' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingMinusSign = true
			}

			continue
		}

		if char == '(' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingParenSign = true
			}

			continue
		}

		if char == ')' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasTrailingParenSign {

				nsIntDto.hasTrailingParenSign = true
			}
		}
	} // End of 'for' loop

	if len(nsIntDto.intDigitsAbsValueRunes) == 0 {

		nsIntDto.numericSign.SetPositive()

		nsIntDto.intDigitsAbsValueRunes = append(nsIntDto.intDigitsAbsValueRunes, '0')
	}

	nsIntDto.numIntegerDigits = uint(len(nsIntDto.intDigitsAbsValueRunes))

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		errExit := errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)

		errSetInvalid := new(numStrIntDtoUtil030).setInvalid(nsIntDto)

		if errSetInvalid != nil {
			return errors.Join(errExit, errGenericCfg.GetErrorFromFunctionCall(
				"numStrIntDtoUtil030",
				"setInvalid()",
				"", "",
				errSetInvalid))
		}

		return errExit
	}

	return nil
}
