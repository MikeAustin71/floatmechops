package floatmech

type numStrIntDtoUtil080 struct{}

// setInvalidNumStrIntDto receives a pointer to an instance of
// NumStrIntDto and proceeds to reconfigure that instance as an
// invalid of NumStrIntDto in an invalid state.
//
// # Invalid State - Definition
// BE ADVISED, Creating an instance of NumStrIntDto (nsFracDto) in
// an invalid state means that:
// - numStrIntDto.isValid = false
// - numStrIntDto.isPopulated = false
// - numStrIntDto.numType (NumericValueType) = Invalid
// - numStrIntDto.numericSign (NumericSignType) = Invalid
// - numStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)
// - numStrIntDto.thousandsSeparatorRunes = make([]rune, 0)
// - numStrIntDto.valueIsZero = false
//
// Protection against a nil pointer receiver is not present and not
// required by this method.
//
// # Input Parameters
//
// numStrIntDto *NumStrFracDto
// Pointer to the NumStrFracDto object to be placed into an
// invalid state.  This parameter must be a non-nil pointer.
func (nsiDU080 *numStrIntDtoUtil080) setInvalidNumStrIntDto(numStrIntDto *NumStrIntDto) {

	// nil pointer receiver guard not needed

	// Input parameter numStrIntDto pointer is nil.
	// Nothing to do.
	if numStrIntDto == nil {

		return
	}

	new(numStrIntDtoUtil090).setValidAndZeroNumStrIntDto(numStrIntDto)

	numStrIntDto.isValid = false
	numStrIntDto.isPopulated = false

	numStrIntDto.numType.SetInvalidNumericValueType()

	numStrIntDto.numericSign.SetInvalidNumericSign()

	numStrIntDto.numIntegerDigits = 0
	numStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	numStrIntDto.valueIsZero = false

	numStrIntDto.thousandsSeparatorRunes = make([]rune, 0)

	return
}
