package floatmech

// numStrFracDtoUtil100 provides internal valid zero-state
// initialization utilities for NumStrFracDto objects.
type numStrFracDtoUtil100 struct{}

// setValidAndZeroNumStrFracDto receives a pointer to an instance of
// NumStrFracDto and proceeds to reconfigure that instance as a
// NumStrFracDto instance in a valid state with a numeric value of
// zero.
//
// A nil pointer receiver guard is not present and not required by
// this method.
//
// # Input Parameters
//
// numStrFracDto *NumStrFracDto
// Pointer to an instance of NumStrFracDto which will be
// reconfigured as a valid instance with a zero numeric value.
// The 'decimalSeparatorRunes' slice is reset to a single '.'
// character.  A nil pointer is silently ignored.
//
// # Return Parameters
//
// None.
func (nsFracDtoUtil100 *numStrFracDtoUtil100) setValidAndZeroNumStrFracDto(numStrFracDto *NumStrFracDto) {

	// nil pointer receiver guard NOT needed.

	if numStrFracDto == nil {
		// Nothing to do
		return
	}

	numStrFracDto.isValid = true
	numStrFracDto.isPopulated = true
	numStrFracDto.valueIsZero = true
	numStrFracDto.valueIsPlusOne = false

	numStrFracDto.actualNumStrSymbols = new(NumStrNumSymbolDto)

	numStrFracDto.effectiveNumStrSymbols = new(NumStrNumSymbolDto)

	numStrFracDto.valueIsMinusOne = false
	numStrFracDto.numType = new(NumericValueType)
	numStrFracDto.numType.SetFractionPart()
	numStrFracDto.numericSign = new(NumericSignType)
	numStrFracDto.numericSign.SetPositiveSign()
	numStrFracDto.hasLeadingMinusSign = false
	numStrFracDto.hasLeadingParenSign = false
	numStrFracDto.hasTrailingParenSign = false
	numStrFracDto.hasLeadingPlusSign = false
	numStrFracDto.fracDigitsAbsValueRunes = make([]rune, 1)
	numStrFracDto.fracDigitsAbsValueRunes[0] = '0'
	numStrFracDto.numFractionalDigits = 1
	numStrFracDto.decimalSeparatorRunes = make([]rune, 1)
	numStrFracDto.decimalSeparatorRunes[0] = '.'

	return
}
