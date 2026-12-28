package floatmech

// numStrFracDtoUtil090 provides internal invalid-state reset
// utilities for NumStrFracDto objects.
type numStrFracDtoUtil090 struct{}

// setInvalidNumStrFracDto receives a pointer to an instance of
// NumStrFracDto and transforms that instance to an invalid state.
//
// # Invalid State - Definition
// BE ADVISED, creating an instance of NumStrFracDto in an
// invalid state means that:
// - NumStrFracDto.isValid = false
// - NumStrFracDto.isPopulated = false
// - NumStrFracDto.numType (NumericValueType) = Invalid
// - NumStrFracDto.numericSign (NumericSignType) = Invalid
// - NumStrFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
// - NumStrFracDto.decimalSeparatorRunes = make([]rune, 0)
//
// Also, note that a nil pointer receiver guard is not present and
// not required for this method.
//
// # Input Parameters
//
// numStrFracDto *NumStrFracDto
// A pointer to an instance of NumStrFracDto. This instance will
// be reconfigured into an invalid state.  A nil pointer is
// silently ignored.
//
// # Return Parameters
//
// None.
func (nsFracUtil90 *numStrFracDtoUtil090) setInvalidNumStrFracDto(numStrFracDto *NumStrFracDto) {

	// nil pointer receiver guard NOT needed.

	if numStrFracDto == nil {
		// Nothing to do.
		return
	}

	new(numStrFracDtoUtil100).setValidAndZeroNumStrFracDto(numStrFracDto)

	numStrFracDto.isValid = false
	numStrFracDto.isPopulated = false
	numStrFracDto.valueIsZero = false
	numStrFracDto.valueIsPlusOne = false

	numStrFracDto.actualNumStrSymbols = new(NumStrNumSymbolDto)

	numStrFracDto.effectiveNumStrSymbols = new(NumStrNumSymbolDto)

	numStrFracDto.valueIsMinusOne = false
	numStrFracDto.numType = new(NumericValueType)
	numStrFracDto.numType.SetInvalidNumericValueType()
	numStrFracDto.numericSign = new(NumericSignType)
	numStrFracDto.numericSign.SetInvalidNumericSign()

	numStrFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
	numStrFracDto.numFractionalDigits = 0
	numStrFracDto.decimalSeparatorRunes = make([]rune, 0)

	return
}
