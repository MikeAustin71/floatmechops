package floatmech

// numStrIntDtoUtil080 provides internal invalidation
// utilities for NumStrIntDto objects.
type numStrIntDtoUtil080 struct{}

// setInvalidNumStrIntDto receives a pointer to an instance of
// NumStrIntDto and proceeds to reconfigure that instance as an
// invalid instance of NumStrIntDto.
//
// # Invalid State - Definition
//
// BE ADVISED, configuring an instance of NumStrIntDto in
// an invalid state means that:
// - NumStrIntDto.isValid = false
// - NumStrIntDto.isPopulated = false
// - NumStrIntDto.numType (NumericValueType) = Invalid
// - NumStrIntDto.numericSign (NumericSignType) = Invalid
// - NumStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)
// - NumStrIntDto.thousandsSeparatorRunes = make([]rune, 0)
// - NumStrIntDto.valueIsZero = false
//
// Protection against a nil pointer receiver is not present and not
// required by this method.
//
// # Input Parameters
//
// numStrIntDto *NumStrIntDto
// Pointer to the NumStrIntDto object to be placed into an
// invalid state.  This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// None.
func (nsiDtoUtil080 *numStrIntDtoUtil080) setInvalidNumStrIntDto(numStrIntDto *NumStrIntDto) {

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
