package floatmech

import (
	"fmt"
	"strings"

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
// # Note
//
// By convention, '-0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, '+0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, a '0' value will set number sign to 'positive'.
//
// By convention, leading zeros will be automatically deleted from an
// integer number string. Integer numeric values never begin with
// zero unless they have a zero value. If the integer numeric value
// is in fact zero, one zero will be preserved as the first an only
// digit in the integer value zero.
//   - Example 1: 00003 yields 3
//   - Example 2: 00000 yields 0
//   - Example 3: -01000 yields -1000
//
// By convention, when multiple leading plus signs and/or leading
// minus signs appear in a number string before the first non-zero
// digit, the last leading sign will be accepted and previous leading
// signs will be ignored.
//   - Example 1: -+345 yields a value of +345
//   - Example 2: +-+-345 yields a value of -345
//   - Example 3: (+345) yields a value of +345
//
// By convention, Leading and Trailing parenthesis will only be
// recorded if both are present. There must be a Leading parenthesis
// at the beginning of the integer number and a Trailing parenthesis
// at the end of the integer number. Otherwise, both Leading and
// Trailing parenthesis will be ignored and internal Leading and
// Trailing parenthesis flags will be set to false.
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
	nsIntDto *NumStrIntDto, pureIntDigitsStr string, decimalSeparatorStr string, thousandsSeparatorStr string) error {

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

	lenDecSepStr := len(decimalSeparatorStr)

	var idxTrailParen int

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

	foundValidDigits := false

	var elementLen int

	var lenFloatStrElements int

	var floatStrElements []string

	if lenDecSepStr > 0 {

		if lenDecSepStr > maxDecimalSeparatorRunes {
			return errGenericCfg.GetErrorInputParameterOutOfRange(
				"decimalSeparatorStr",
				"",
				"",
				"",
				fmt.Sprintf("'decimalSeparatorStr' = '%s'\n", decimalSeparatorStr),
				fmt.Sprintf("Error: Input parameter 'decimalSeparatorStr' has %d characters.\n"+
					"The maximum allowable length is %d\n"+
					"'decimalSeparatorStr' is invalid", lenDecSepStr, maxDecimalSeparatorRunes))
		}

		floatStrElements = strings.Split(pureIntDigitsStr, decimalSeparatorStr)

		lenFloatStrElements = len(floatStrElements)

		if lenFloatStrElements == 1 {

			elementLen = len(floatStrElements[0])

			if elementLen == 0 {
				return errGenericCfg.GetErrorInputParameterOutOfRange(
					"pureIntDigitsStr & decimalSeparatorStr",
					"",
					"",
					"",
					fmt.Sprintf("pureIntDigitsStr= \"%s\"\n"+
						"decimalSeparatorStr = \"%s\"", pureIntDigitsStr, decimalSeparatorStr),
					"A split of 'pureIntDigitsStr' on 'decimalSeparatorStr' produced\n"+
						"a single element of zero string length. 'pureIntDigitsStr' is invalid")
			}

			pureIntDigitsStr = floatStrElements[0]

		} else if lenFloatStrElements == 2 {

			elementLen = len(floatStrElements[0])

			if elementLen == 0 {
				return errGenericCfg.GetErrorInputParameterOutOfRange(
					"pureIntDigitsStr & decimalSeparatorStr",
					"",
					"",
					"",
					fmt.Sprintf("pureIntDigitsStr= \"%s\"\n"+
						"decimalSeparatorStr = \"%s\"", pureIntDigitsStr, decimalSeparatorStr),
					"A split of 'pureIntDigitsStr' on 'decimalSeparatorStr' produced\n"+
						"a two elements. The integer element[0] has a zero string length.\n"+
						"'pureIntDigitsStr' is invalid")

			}

			pureIntDigitsStr = floatStrElements[0]

		} else {

			return errGenericCfg.GetErrorInputParameterOutOfRange(
				"pureIntDigitsStr & decimalSeparatorStr",
				"",
				"",
				"",
				fmt.Sprintf("pureIntDigitsStr= \"%s\"\n"+
					"decimalSeparatorStr = \"%s\"", pureIntDigitsStr, decimalSeparatorStr),
				"A split of 'pureIntDigitsStr' on 'decimalSeparatorStr' showed\n"+
					"that 'pureIntDigitsStr' has multiple decimal separators.\n"+
					"This means 'pureIntDigitsStr' is invalid")

		}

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

	numOfNonZeroDigits := 0

	foundValidDigits = false

	inputRunes := []rune(pureIntDigitsStr)

	foundZeroDigit := false

	tempNumStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)

	for _, char := range inputRunes {

		if char == '0' {

			foundZeroDigit = true

			foundValidDigits = true

			if numOfNonZeroDigits > 0 {

				tempNumStrIntDto.intDigitsAbsValueRunes = append(tempNumStrIntDto.intDigitsAbsValueRunes, char)

				tempNumStrIntDto.isPopulated = true

			}

			err1 = tempNumStrIntDto.rawNumStrSymbols.SetOverrideTrailingParenSign(false)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetOverrideTrailingParenSign(false)",
					"tempNumStrIntDto.rawNumStrSymbols.SetOverrideTrailingParenSign()",
					"Error while screening integer digit number symbols for integer parsing",
					err1)
			}

			err1 = tempNumStrIntDto.validNumStrSymbols.SetOverrideTrailingParenSign(false)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetOverrideTrailingParenSign(false)",
					"tempNumStrIntDto.validNumStrSymbols.SetOverrideTrailingParenSign()",
					"Error while screening integer digit number symbols for integer parsing",
					err1)
			}

			continue
		}

		if char >= '1' && char <= '9' {

			tempNumStrIntDto.intDigitsAbsValueRunes =
				append(tempNumStrIntDto.intDigitsAbsValueRunes, char)

			numOfNonZeroDigits++

			foundValidDigits = true

			tempNumStrIntDto.isPopulated = true

			continue

		}

		if char == '+' {

			err1 = tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingPlusSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidDigits)",
					"tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingPlusSign()",
					"",
					err1)

			}

			err1 = tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingPlusSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidDigits)",
					"tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingPlusSign()",
					"",
					err1)

			}

			continue
		}

		if char == '-' {

			err1 = tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingMinusSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidDigits)",
					"tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingMinusSign()",
					"",
					err1)

			}

			err1 = tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingMinusSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidDigits)",
					"tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingMinusSign()",
					"",
					err1)

			}

			continue
		}

		if char == '(' {

			err1 = tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingParenSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingParenSign(foundValidDigits)",
					"tempNumStrIntDto.rawNumStrSymbols.SetConditionalLeadingParenSign()",
					"",
					err1)

			}

			err1 = tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingParenSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalLeadingParenSign(foundValidDigits)",
					"tempNumStrIntDto.validNumStrSymbols.SetConditionalLeadingParenSign()",
					"",
					err1)

			}

			continue
		}

		if char == ')' {

			err1 = tempNumStrIntDto.rawNumStrSymbols.SetConditionalTrailingParenSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalTrailingParenSign(foundValidDigits)",
					"tempNumStrIntDto.rawNumStrSymbols.SetConditionalTrailingParenSign()",
					"",
					err1)

			}

			err1 = tempNumStrIntDto.validNumStrSymbols.SetConditionalTrailingParenSign(
				foundValidDigits)

			if err1 != nil {

				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrNumSymbolDto",
					"SetConditionalTrailingParenSign(foundValidDigits)",
					"tempNumStrIntDto.validNumStrSymbols.SetConditionalTrailingParenSign()",
					"",
					err1)

			} // End of err1 test
		} // End of 'char' test
	} // End of 'for' loop

	// Screen Frac Runes for Number Symbols

	if lenFloatStrElements == 2 {

		fracRunes := []rune(floatStrElements[1])

		foundValidDigits = false

		for _, char := range fracRunes {

			if char >= '0' && char <= '9' {

				foundValidDigits = true

				err1 = tempNumStrIntDto.validNumStrSymbols.SetOverrideTrailingParenSign(
					false)

				if err1 != nil {

					return errGenericCfg.GetErrorFromFunctionCall(
						"NumStrNumSymbolDto",
						"SetOverrideTrailingParenSign(false)",
						"tempNumStrIntDto.validNumStrSymbols.SetOverrideTrailingParenSign()",
						"Error while screening fractional digit number symbols for integer parsing",
						err1)

				}

				continue
			}

			if char == ')' {

				err1 = tempNumStrIntDto.validNumStrSymbols.SetConditionalTrailingParenSign(
					foundValidDigits)

				if err1 != nil {

					return errGenericCfg.GetErrorFromFunctionCall(
						"NumStrNumSymbolDto",
						"SetConditionalTrailingParenSign(foundValidDigits)",
						"tempNumStrIntDto.validNumStrSymbols.SetConditionalTrailingParenSign()",
						"Error while screening fractional digit number symbols for integer parsing",
						err1)

				}
			}
		} // End of fracRunes := []rune(floatStrElements[1]) loop
	} // End of if lenFloatStrElements == 2

	tempNumStrIntDto.numIntegerDigits = uint(len(tempNumStrIntDto.intDigitsAbsValueRunes))

	if (idxTrailParen + 1) > int(tempNumStrIntDto.numIntegerDigits) {
		tempNumStrIntDto.validNumStrSymbols.hasTrailingParenSign = true
		tempNumStrIntDto.rawNumStrSymbols.hasTrailingParenSign = true
	}

	err1 = tempNumStrIntDto.validNumStrSymbols.ReconcileLeadingTrailingParentheses()

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"ReconcileLeadingTrailingParentheses()",
			"tempNumStrIntDto.validNumStrSymbols.ReconcileLeadingTrailingParentheses()",
			"",
			err1)

	}

	if tempNumStrIntDto.numIntegerDigits == 0 && foundZeroDigit {

		tempNumStrIntDto.intDigitsAbsValueRunes =
			append(tempNumStrIntDto.intDigitsAbsValueRunes, '0')

		tempNumStrIntDto.numIntegerDigits = uint(len(tempNumStrIntDto.intDigitsAbsValueRunes))

		tempNumStrIntDto.valueIsZero = true

		// Reset all internal flags to 'false'
		err1 = tempNumStrIntDto.validNumStrSymbols.ClearReset()

		if err1 != nil {

			return errGenericCfg.GetErrorFromFunctionCall(
				"NumStrNumSymbolDto",
				"ClearReset()",
				"tempNumStrIntDto.validNumStrSymbols.ClearReset()",
				"",
				err1)

		}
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

	if tempNumStrIntDto.validNumStrSymbols.hasLeadingPlusSign {

		tempNumStrIntDto.numericSign.SetPositiveSign()

	} else if tempNumStrIntDto.validNumStrSymbols.hasLeadingTrailingParenSigns {

		tempNumStrIntDto.numericSign.SetNegativeSign()

	} else if tempNumStrIntDto.validNumStrSymbols.hasLeadingMinusSign {

		tempNumStrIntDto.numericSign.SetNegativeSign()

	} else {

		tempNumStrIntDto.numericSign.SetPositiveSign()
	}

	if tempNumStrIntDto.numIntegerDigits == 1 {

		if tempNumStrIntDto.intDigitsAbsValueRunes[0] == '1' {

			if tempNumStrIntDto.numericSign.IsPositive() {

				tempNumStrIntDto.valueIsPlusOne = true
				tempNumStrIntDto.valueIsMinusOne = false

			} else if tempNumStrIntDto.numericSign.IsNegative() {

				tempNumStrIntDto.valueIsMinusOne = true
				tempNumStrIntDto.valueIsPlusOne = false
			}

		}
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

	// Validates destination nsIntDto
	err1 = new(numStrIntDtoUtil030).cloneInto(tempNumStrIntDto, nsIntDto)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto(tempNumStrIntDto, nsIntDto)",
			"",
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
