package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type numStrFracDtoUtil070 struct{}

func (nsfUtil70 *numStrFracDtoUtil070) setPureFracDigits(nsFracDto *NumStrFracDto, pureFracDigitsStr string, decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0007000.go",
		"NumStrFracDto",
		"setPureFracDigits()")

	if nsfUtil70 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsFracDto == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto == nil", "", "", "",
			"Invalid method input parameter 'nsFracDto'",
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

	tempNSFracDto := new(NumStrFracDto)

	// Set all internal data elements to 'valid' and 'zero'
	err := new(numStrFracDtoUtil050).setValidZeroNumStrFracDto(tempNSFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil050",
			"setValidZeroNumStrFracDto(nsFracDto)",
			"",
			"",
			err)
	}

	numFracDigitsFound := 0
	tempNSFracDto.valueIsZero = false
	tempNSFracDto.fracDigitsAbsValueRunes = make([]rune, 0)

	for _, char := range inputRunes {

		if char >= '0' && char <= '9' {

			tempNSFracDto.fracDigitsAbsValueRunes =
				append(tempNSFracDto.fracDigitsAbsValueRunes, char)

			numFracDigitsFound++

			tempNSFracDto.hasTrailingParenSign = false

			continue
		}

		if char == '+' {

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

			if numFracDigitsFound > 0 &&
				!tempNSFracDto.hasTrailingParenSign {

				tempNSFracDto.hasTrailingParenSign = true

			}
		}

	} // End of 'for' loop

	lenFracDigitsAbsValueRunes := len(tempNSFracDto.fracDigitsAbsValueRunes)

	if lenFracDigitsAbsValueRunes == 0 {
		tempNSFracDto.fracDigitsAbsValueRunes = append(tempNSFracDto.fracDigitsAbsValueRunes, '0')
		lenFracDigitsAbsValueRunes = len(tempNSFracDto.fracDigitsAbsValueRunes)
	}

	tempNSFracDto.numType = new(NumericValueType)
	tempNSFracDto.numType.SetFractionPart()
	tempNSFracDto.numFractionalDigits = uint(lenFracDigitsAbsValueRunes)

	if len(decimalSeparatorStr) == 0 {
		decimalSeparatorStr = "."
	}

	tempNSFracDto.decimalSeparatorRunes = []rune(decimalSeparatorStr)

	if len(tempNSFracDto.decimalSeparatorRunes) > maxDecimalSeparatorRunes {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			fmt.Sprintf("Error: Input parameter 'decimalSeparatorStr' exceeds maximum rune length of %d",
				maxDecimalSeparatorRunes))
	}

	if len(tempNSFracDto.decimalSeparatorRunes) == 0 {
		tempNSFracDto.decimalSeparatorRunes = make([]rune, 1)
		tempNSFracDto.decimalSeparatorRunes[0] = '.'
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

		tempNSFracDto.numericSign.SetNegative()

	} else {
		tempNSFracDto.numericSign.SetPositive()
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

	_, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(tempNSFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	tempNSFracDto.isValid = true
	tempNSFracDto.isPopulated = true

	err = new(numStrFracDtoUtil060).cloneInto(tempNSFracDto, nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil060",
			"cloneInto()",
			"cloneInto(nsFracDto, newNumStrFracDto)",
			"",
			err)
	}

	return nil
}
