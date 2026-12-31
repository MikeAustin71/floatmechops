package floatmech

import (
	"fmt"
	"strings"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// numStrFracDtoUtil080 provides internal parsing utilities for
// NumStrFracDto objects.
type numStrFracDtoUtil080 struct{}

// setPureFracDigits parses an incoming number string, 'numStrFloat',
// containing fractional numeric digit characters. These fractional
// numeric digit characters are extracted and stored in the internal
// member variable 'fracDigitsAbsValueRunes' rune array of the
// NumStrFracDto object passed as input parameter, 'nsFracDto'.
//
// Number symbols found in 'numStrFloat' including '+', '-' and '()'
// are recorded in the number symbols member variables.
//
// The decimal separator character(s) is stored in the 'nsFracDto'
// object for use in number string parsing and later inspection.
//
// This method does not use a mutex protection for the parsing
// operation. It is assumed that necessary mutex locks were applied
// by the calling method. If the parsing operation fails the former
// values of the 'nsFracDto' instance are preserved and unaltered.
//
// This method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// nsFracDto *NumStrFracDto
// Pointer to the host NumStrFracDto object receiving the parsed
// fractional digits.  This parameter must be a non-nil pointer.
//
// numStrFloat string
// The number string from which fractional numerical digit characters
// will be parsed, extracted and stored in the host NumStrFracDto
// instance. The presence of a 'decimalSeparatorStr' in 'numStrFloat'
// is optional. If the 'decimalSeparatorStr' does not exist in
// 'numStrFloat', all numeric digit characters in the string will be
// classified as fractional numeric digit characters. If
// 'numStrFloat' does contain the 'decimalSeparatorStr' character(s),
// those integer digits to the left of the 'decimalSeparatorStr'
// character(s) will be discarded, and only the numerical digits to
// the right of the 'decimalSeparatorStr' character(s) will be
// processed as fractional numerical digit characters.
//
// IMPORTANT: Unlike [NumStrIntDto], the NumStrFracDto type preserves
// leading zeros in the fractional part, as they are significant
// for fractional precision. For example, "0005" remains "0005".
//
// Examples Of 'numStrFloat' Fractional Digit Parsing:
// Assume 'decimalSeparatorStr' = "."
//   - numStrFloat = 123.456  Yields Fraction: 456
//   - numStrFloat = 123456   Yields Fraction: 123456
//   - numStrFloat = 0005     Yields Fraction: 0005
//
// An error will be returned under the following conditions:
//   - If 'numStrFloat' is an empty string.
//   - If no valid fractional numeric digits are contained in
//     'numStrFloat'.
//
// decimalSeparatorStr string
// The decimal separator character or characters used to separate
// integer digits from fractional digits in a floating point number
// string. The USA decimal separator is the period or decimal point
// ('.'). In addition to its use in parsing parameter 'numStrFloat',
// the 'decimalSeparatorStr' will be stored internally for later use
// and inspection. An error will be returned under the following
// conditions:
//   - If 'decimalSeparatorStr' is an empty string.
//   - If 'decimalSeparatorStr' contains more than 5-characters.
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
	numStrFloat string,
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

	if len(numStrFloat) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStrFloat' is an empty string")
	}

	lenDecSepString := len(decimalSeparatorStr)

	if lenDecSepString == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	if lenDecSepString > maxDecimalSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			fmt.Sprintf("Error: Input parameter 'decimalSeparatorStr' contains %d characters\n"+
				"The maximum allowed allowed characters is %d", lenDecSepString, maxDecimalSeparatorRunes))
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

	var foundNonZeroDigit = false

	if strings.Contains(numStrFloat, decimalSeparatorStr) {

		numStrElements := strings.Split(numStrFloat, decimalSeparatorStr)

		lenNumStrElements := len(numStrElements)

		if lenNumStrElements == 1 {

			if len(numStrElements[0]) == 0 {

				return errGenericCfg.GetErrorInputParameterOutOfRange(
					"numStrFloat",
					"",
					"",
					"",
					fmt.Sprintf("numStrFloat = %s  decimal separator = '%s' ", numStrFloat, decimalSeparatorStr),
					"After a split of 'numStrFloat' on decimal separator'\n"+
						"'numStrFloat' has a length of zero fractional digit characters.\n"+
						"'numStrFloat' is invalid")
			}

			numStrFloat = numStrElements[0]

		} else if lenNumStrElements == 2 {

			if len(numStrElements[1]) == 0 {

				return errGenericCfg.GetErrorInputParameterOutOfRange(
					"numStrFloat",
					"",
					"",
					"",
					fmt.Sprintf("numStrFloat = %s  decimal separator = '%s' ", numStrFloat, decimalSeparatorStr),
					"After a split of 'numStrFloat' on decimal separator'\n"+
						"'numStrFloat' has a length of zero fractional digit characters.\n"+
						"'numStrFloat' is invalid")

			}

			zeroElementRunes := []rune(numStrElements[0])

			for _, char := range zeroElementRunes {

				if char >= '0' && char <= '9' {

					foundNonZeroDigit = true

					err = tempNSFracDto.validNumStrSymbols.SetOverrideTrailingParenSign(false)

					if err != nil {
						return errGenericCfg.GetErrorFromFunctionCall(
							"NumStrSymbolDto",
							"SetOverrideTrailingParenSign(false)",
							"tempNSFracDto.effectiveNumStrSymbols",
							"Error while processing numStrElements[0] (integer part)",
							err)
					}

					continue
				}

				if char == '+' {

					err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingPlusSign(foundNonZeroDigit)

					if err != nil {
						return errGenericCfg.GetErrorFromFunctionCall(
							"NumStrSymbolDto",
							"SetConditionalLeadingPlusSign(foundValidFracDigits)",
							"tempNSFracDto.effectiveNumStrSymbols",
							"Error while processing numStrElements[0] (integer part)",
							err)
					}

				}

				if char == '-' {

					err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingMinusSign(foundNonZeroDigit)

					if err != nil {
						return errGenericCfg.GetErrorFromFunctionCall(
							"NumStrSymbolDto",
							"SetConditionalLeadingMinusSign(foundValidFracDigits)",
							"tempNSFracDto.effectiveNumStrSymbols",
							"Error while processing numStrElements[0] (integer digits)",
							err)
					}

					continue
				}

				if char == '(' {

					err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingParenSign(foundNonZeroDigit)

					if err != nil {
						return errGenericCfg.GetErrorFromFunctionCall(
							"NumStrSymbolDto",
							"SetConditionalLeadingParenSign(foundValidFracDigits)",
							"tempNSFracDto.effectiveNumStrSymbols",
							"Error while processing numStrElements[0] (integer digits)",
							err)
					}

					continue
				}

				if char == ')' {

					err = tempNSFracDto.validNumStrSymbols.SetConditionalTrailingParenSign(foundNonZeroDigit)

					if err != nil {
						return errGenericCfg.GetErrorFromFunctionCall(
							"NumStrSymbolDto",
							"SetConditionalLeadingParenSign(foundValidFracDigits)",
							"tempNSFracDto.effectiveNumStrSymbols",
							"Error while processing numStrElements[0] (integer digits)",
							err)
					}
				}

			} // End of numStrElements[0] runes loop

			numStrFloat = numStrElements[1]

		} else {

			return errGenericCfg.GetErrorInputParameterOutOfRange(
				"numStrFloat",
				"",
				"",
				"",
				fmt.Sprintf("numStrFloat = %s", numStrFloat),
				fmt.Sprintf("After a split of 'numStrFloat' on decimal separator '%s'\n"+
					"The number of split elements is %d\n"+
					"Input parameter 'numStrFloat' is invalid", decimalSeparatorStr, lenNumStrElements))
		}
	}

	inputRunes := []rune(numStrFloat)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStrFloat' is an empty string")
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

	foundNonZeroDigit = false
	numFracDigitsFound := 0
	foundValidFracDigits := false
	tempNSFracDto.valueIsZero = false
	tempNSFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
	idxFirstNumericDigit := -1

	for idx, char := range inputRunes {

		if char >= '0' && char <= '9' {

			tempNSFracDto.fracDigitsAbsValueRunes =
				append(tempNSFracDto.fracDigitsAbsValueRunes, char)

			numFracDigitsFound++

			foundValidFracDigits = true

			if idxFirstNumericDigit == -1 {
				idxFirstNumericDigit = idx
			}

			if char > '0' {

				foundNonZeroDigit = true
			}

			err = tempNSFracDto.validNumStrSymbols.SetOverrideTrailingParenSign(false)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetOverrideTrailingParenSign(false)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"Error while processing Fractional Digits",
					err)
			}

			continue
		}

		if char == '+' {

			err = tempNSFracDto.rawNumStrSymbols.SetConditionalLeadingPlusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingPlusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingPlusSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			continue
		}

		if char == '-' {

			err = tempNSFracDto.rawNumStrSymbols.SetConditionalLeadingMinusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingMinusSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingMinusSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			continue
		}

		if char == '(' {

			err = tempNSFracDto.rawNumStrSymbols.SetConditionalLeadingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingParenSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.validNumStrSymbols.SetConditionalLeadingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalLeadingParenSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

			continue
		}

		if char == ')' {

			err = tempNSFracDto.rawNumStrSymbols.SetConditionalTrailingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalTrailingParenSign(foundValidFracDigits)",
					"tempNSFracDto.actualNumStrSymbols",
					"",
					err)
			}

			err = tempNSFracDto.validNumStrSymbols.SetConditionalTrailingParenSign(foundValidFracDigits)

			if err != nil {
				return errGenericCfg.GetErrorFromFunctionCall(
					"NumStrSymbolDto",
					"SetConditionalTrailingParenSign(foundValidFracDigits)",
					"tempNSFracDto.effectiveNumStrSymbols",
					"",
					err)
			}

		}

	} // End of 'for' loop

	lenFracDigitsAbsValueRunes := len(tempNSFracDto.fracDigitsAbsValueRunes)

	if lenFracDigitsAbsValueRunes == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStrFloat",
			"",
			"",
			"",
			fmt.Sprintf("numStrFloat = %s ", numStrFloat),
			"Input parameter 'numStrFloat' contains no valid\n"+
				"numerical fractional digit characters. 'numStrFloat' is invalid")
	}

	err = tempNSFracDto.validNumStrSymbols.ReconcileLeadingTrailingParentheses()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrSymbolDto",
			"ReconcileLeadingTrailingParentheses(foundValidFracDigits)",
			"Post-Processing\n"+
				"tempNSFracDto.effectiveNumStrSymbols",
			"",
			err)
	}

	tempNSFracDto.numType = new(NumericValueType)

	tempNSFracDto.numType.SetFractionPart()

	tempNSFracDto.numFractionalDigits = uint(lenFracDigitsAbsValueRunes)

	tempNSFracDto.decimalSeparatorRunes = make([]rune, lenDecSepDigitsRunes)

	for i := range lenDecSepDigitsRunes {
		tempNSFracDto.decimalSeparatorRunes[i] = decSepDigitsRunes[i]
	}

	tempNSFracDto.numericSign = new(NumericSignType)

	if tempNSFracDto.validNumStrSymbols.hasLeadingMinusSign ||
		(tempNSFracDto.validNumStrSymbols.hasLeadingParenSign &&
			tempNSFracDto.validNumStrSymbols.hasTrailingParenSign) {

		tempNSFracDto.numericSign.SetNegativeSign()

	} else {

		tempNSFracDto.numericSign.SetPositiveSign()
	}

	if !foundNonZeroDigit {

		tempNSFracDto.valueIsZero = true

		tempNSFracDto.valueIsPlusOne = false
		tempNSFracDto.valueIsMinusOne = false

		// Set all valid Number Symbol Flags to 'false'
		err := nsFracDto.validNumStrSymbols.ClearReset()

		if err != nil {

			return errGenericCfg.GetErrorFromFunctionCall(
				"NumStrNumSymbolDto",
				"ClearReset()",
				"nsFracDto.validNumStrSymbols.ClearReset()",
				"",
				err)

		}

	} else if tempNSFracDto.numFractionalDigits == 1 &&
		tempNSFracDto.fracDigitsAbsValueRunes[0] == '1' {

		if tempNSFracDto.numericSign.IsPositive() {

			tempNSFracDto.valueIsPlusOne = true

			tempNSFracDto.valueIsMinusOne = false
			tempNSFracDto.valueIsZero = false

		} else {

			// Must be -1

			tempNSFracDto.valueIsMinusOne = true

			tempNSFracDto.valueIsPlusOne = false
			tempNSFracDto.valueIsZero = false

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
