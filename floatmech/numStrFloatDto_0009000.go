package floatmech

type numStrFloatUtil090 struct{}

// setInvalidNumStrFloatDto receives a pointer to an instance of
// NumStrFloatDto and reconfigures that object as an invalid instance
// of NumStrFloatDto.
//
// # Invalid State - Definition
//
// BE ADVISED, creating an instance of NumStrFloatDto in an invalid
// state means that:
// - NumStrFloatDto.isValid = false
// - NumStrFloatDto.numType (NumericValueType) = Invalid
// - NumStrFloatDto.numericSign (NumericSignType) = Invalid
// - NumStrFloatDto.intElement = Invalid
// - NumStrFloatDto.fracElement = Invalid
// - NumStrFloatDto.valueIsZero = false
// - NumStrFloatDto.valueIsPlusOne = false
// - NumStrFloatDto.valueIsMinusOne = false
// - NumStrFloatDto.hasLeadingMinusSign = false
// - NumStrFloatDto.hasLeadingAndTrailingParenSigns = false
//
// # Input Parameters
//
// numStrFloatDto *NumStrFloatDto
// Pointer to an instance of NumStrFloatDto. This NumStrFloatDto
// object will we be reconfigured as an invalid instance of
// NumStrFloatDto.
//
// # Return Parameters
//
// None.
func (nsfDtoU90 *numStrFloatUtil090) setInvalidNumStrFloatDto(numStrFloatDto *NumStrFloatDto) {

	// nil pointer receiver guard not needed

	if numStrFloatDto == nil {
		// Nothing to do.
		return
	}

	numStrFloatDto.intElement = new(NumStrIntDto)

	new(numStrIntDtoUtil080).setInvalidNumStrIntDto(numStrFloatDto.intElement)

	numStrFloatDto.fracElement = new(NumStrFracDto)

	new(numStrFracDtoUtil090).setInvalidNumStrFracDto(numStrFloatDto.fracElement)

	numStrFloatDto.isValid = false

	numStrFloatDto.numType = new(NumericValueType).NewNumericValueType()
	numStrFloatDto.numType.SetInvalidNumericValueType()

	numStrFloatDto.numericSign = new(NumericSignType).NewNumericSignType()
	numStrFloatDto.numericSign.SetInvalidNumericSign()

	numStrFloatDto.valueIsZero = false
	numStrFloatDto.valueIsPlusOne = false
	numStrFloatDto.valueIsMinusOne = false
	numStrFloatDto.hasLeadingMinusSign = false
	numStrFloatDto.hasLeadingAndTrailingParenSigns = false

	return
}
