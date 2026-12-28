package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil080 provides internal parsing utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil080 struct{}

// setPureFracDigits parses the incoming pure fractional digit
// string and populates the host NumStrFracDto object's
// 'fracDigitsAbsValueRunes' slice with the decimal digit characters
// found while recording leading and trailing sign characters in the
// corresponding sign flag member variables.
//
// Leading '+', '-' and '(' sign characters are recorded only when
// they precede any non-zero digit.  A trailing ')' character is
// recorded once at least one digit has been seen.  If no digit
// characters are found, a single '0' digit is stored so the host
// always holds at least one fractional digit.
//
// The decimal separator character sequence is taken from the
// 'decimalSeparatorStr' parameter.  An empty decimal separator
// string will trigger an error.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// Pointer to the host NumStrFracDto object receiving the parsed
// fractional digits.  This parameter must be a non-nil pointer.
//
// pureFracDigitsStr string
// The fractional digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// decimalSeparatorStr string
// The decimal separator character sequence to store on the host
// object.  An empty string will trigger an error. The decimal
// separator must contain no more than five characters, inclusive.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input object is a nil
// pointer, if the input digit string is empty, if the decimal
// separator exceeds the maximum rune length, or if post-parse
// validation of the host fails.
func (nsFracDtoUtil80 *numStrFracDtoUtil080) setPureFracDigits(
	nsFracDto *NumStrFracDto,
	pureFracDigitsStr string,
	decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0008000.go",
		"numStrFracDtoUtil080",
		"setPureFracDigits()")

	if nsFracDtoUtil80 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil80", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFracDtoUtil80' is 'nil'")
	}

	if nsFracDto == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsFracDto' is a nil pointer")

	}

	inputRunes := []rune(pureFracDigitsStr)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"pureFracDigitsStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'pureFracDigitsStr' is an empty string")
	}

	if len(decimalSeparatorStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	decSepDigitsRunes := []rune(decimalSeparatorStr)

	lenDecSepDigitsRunes := len(decSepDigitsRunes)

	if lenDecSepDigitsRunes == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"decimalSeparatorStr produced a zero length rune array",
			"Error: Input parameter 'decimalSeparatorStr' is empty and invalid")
	}

	if lenDecSepDigitsRunes > maxDecimalSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			fmt.Sprintf("decimalSeparatorStr rune array length = %d", lenDecSepDigitsRunes),
			fmt.Sprintf("Error: Input parameter 'decimalSeparatorStr' exceeded maximum rune array length of %d", maxDecimalSeparatorRunes))
	}

	tempNSFracDto := new(NumStrFracDto).NewNumStrFracDto()

	// Set all internal data elements to 'valid' and 'zero'
	err := new(numStrFracDtoUtil050).setValidZeroNumStrFracDto(tempNSFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil050",
			"setValidZeroNumStrFracDto(tempNSFracDto)",
			"",
			"",
			err)
	}

	numFracDigitsFound := 0
	foundValidFracDigits := false
	tempNSFracDto.valueIsZero = false
	tempNSFracDto.fracDigitsAbsValueRunes = make([]rune, 0)

	for _, char := range inputRunes {

		if char >= '0' && char <= '9' {

			tempNSFracDto.fracDigitsAbsValueRunes =
				append(tempNSFracDto.fracDigitsAbsValueRunes, char)

			numFracDigitsFound++

			foundValidFracDigits = true

			tempNSFracDto.hasTrailingParenSign = false

			continue
		}

		if char == '+' {

			err = tempNSFracDto.actualNumStrSymbols.SetConditionalLeadingPlusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.effectiveNumStrSymbols.SetConditionalLeadingPlusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			if numFracDigitsFound == 0 &&
				!tempNSFracDto.hasLeadingPlusSign &&
				!tempNSFracDto.hasLeadingMinusSign &&
				!tempNSFracDto.hasLeadingParenSign &&
				!tempNSFracDto.hasTrailingParenSign {

				tempNSFracDto.hasLeadingPlusSign = true
			}

			continue
		}

		if char == '-' {

			err = tempNSFracDto.actualNumStrSymbols.SetConditionalLeadingMinusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.effectiveNumStrSymbols.SetConditionalLeadingMinusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			if numFracDigitsFound == 0 &&
				!tempNSFracDto.hasLeadingPlusSign &&
				!tempNSFracDto.hasLeadingMinusSign &&
				!tempNSFracDto.hasLeadingParenSign &&
				!tempNSFracDto.hasTrailingParenSign {

				tempNSFracDto.hasLeadingMinusSign = true
			}

			continue
		}

		if char == '(' {

			err = tempNSFracDto.actualNumStrSymbols.SetConditionalLeadingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingParenSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.effectiveNumStrSymbols.SetConditionalLeadingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingParenSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			if numFracDigitsFound == 0 &&
				!tempNSFracDto.hasLeadingPlusSign &&
				!tempNSFracDto.hasLeadingMinusSign &&
				!tempNSFracDto.hasLeadingParenSign &&
				!tempNSFracDto.hasTrailingParenSign {

				tempNSFracDto.hasLeadingParenSign = true

			}

			continue
		}

		if char == ')' {

			err = tempNSFracDto.actualNumStrSymbols.SetConditionalTrailingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalTrailingParenSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.effectiveNumStrSymbols.SetConditionalTrailingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalTrailingParenSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			if numFracDigitsFound > 0 &&
				!tempNSFracDto.hasTrailingParenSign {

				tempNSFracDto.hasTrailingParenSign = true

			}
		}

	} // End of 'for' loop

	err = tempNSFracDto.effectiveNumStrSymbols.ReconcileLeadingTrailingParentheses()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrSymbolDto",
			"ReconcileLeadingTrailingParentheses(foundValidFracDigits)",
			"Post-Processing\n"+
				"tempNSFracDto.effectiveNumStrSymbols",
			"",
			err)
	}

	lenFracDigitsAbsValueRunes := len(tempNSFracDto.fracDigitsAbsValueRunes)

	if lenFracDigitsAbsValueRunes == 0 {
		tempNSFracDto.fracDigitsAbsValueRunes = append(tempNSFracDto.fracDigitsAbsValueRunes, '0')
		lenFracDigitsAbsValueRunes = len(tempNSFracDto.fracDigitsAbsValueRunes)
	}

	tempNSFracDto.numType = new(NumericValueType)

	tempNSFracDto.numType.SetFractionPart()

	tempNSFracDto.numFractionalDigits = uint(lenFracDigitsAbsValueRunes)

	tempNSFracDto.decimalSeparatorRunes = make([]rune, lenDecSepDigitsRunes)

	for i := range lenDecSepDigitsRunes {
		tempNSFracDto.decimalSeparatorRunes[i] = decSepDigitsRunes[i]
	}

	foundNoZeroDigit := false

	for i := range tempNSFracDto.numFractionalDigits {
		if tempNSFracDto.fracDigitsAbsValueRunes[i] > '0' &&
			tempNSFracDto.fracDigitsAbsValueRunes[i] <= '9' {
			foundNoZeroDigit = true
		}
	}

	tempNSFracDto.numericSign = new(NumericSignType)

	if tempNSFracDto.hasLeadingMinusSign ||
		(tempNSFracDto.hasLeadingParenSign &&
			tempNSFracDto.hasTrailingParenSign) {

		tempNSFracDto.numericSign.SetNegativeSign()

	} else {
		tempNSFracDto.numericSign.SetPositiveSign()
	}

	if !foundNoZeroDigit {

		tempNSFracDto.valueIsZero = true

		tempNSFracDto.valueIsPlusOne = false
		tempNSFracDto.valueIsMinusOne = false
		tempNSFracDto.hasLeadingMinusSign = false
		tempNSFracDto.hasLeadingParenSign = false
		tempNSFracDto.hasTrailingParenSign = false
		tempNSFracDto.hasLeadingPlusSign = false

	} else if tempNSFracDto.numFractionalDigits == 1 &&
		tempNSFracDto.fracDigitsAbsValueRunes[0] == '1' {

		if tempNSFracDto.numericSign.IsPositive() {

			tempNSFracDto.valueIsPlusOne = true

			tempNSFracDto.valueIsMinusOne = false
			tempNSFracDto.valueIsZero = false
			tempNSFracDto.hasLeadingMinusSign = false
			tempNSFracDto.hasLeadingParenSign = false
			tempNSFracDto.hasTrailingParenSign = false
			tempNSFracDto.hasLeadingPlusSign = false

		} else {

			// Must be -1

			tempNSFracDto.valueIsMinusOne = true

			tempNSFracDto.valueIsPlusOne = false
			tempNSFracDto.valueIsZero = false
			tempNSFracDto.hasLeadingPlusSign = false

		}
	} // End of is '1' test

	nStrFracDtoUtil020 := new(numStrFracDtoUtil020)

	_, err = nStrFracDtoUtil020.isValidOnErrorNumStrFracDto(tempNSFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto(tempNSFracDto)",
			"", "",
			err)
	}

	tempNSFracDto.isValid = true
	tempNSFracDto.isPopulated = true

	// cloneInto validates both incoming 'tempNSFracDto' and
	// outgoing 'nsFracDto'
	err = new(numStrFracDtoUtil060).cloneInto(tempNSFracDto, nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil060",
			"cloneInto()",
			"cloneInto(tempNSFracDto, nsFracDto)",
			"",
			err)
	}

	return nil
}
