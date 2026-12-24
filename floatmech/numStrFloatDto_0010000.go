package floatmech

type numStrFloatUtil100 struct{}

// setValidAndZeroNumStrFloatDto receives a pointer to a
// numStrFloatDto instance and reconfigures that instance as a valid
// numStrFloatDto object with a numeric floating point value of zero
// (0.0).
//
// A nil pointer receiver guard is not present and not required by
// this method.
//
// # Input Parameters
//
// numStrFloatDto *NumStrFloatDto
// Pointer to an instance of NumStrFloatDto. This instance will be
// reconfigured as a valid
// numStrFloatDto object with a numeric floating point value of zero
// (0.0).
//
// # Return Parameters
//
// None.
func (nsFloatDtoU100 *numStrFloatUtil100) setValidAndZeroNumStrFloatDto(numStrFloatDto *NumStrFloatDto) {

	// nil pointer receiver guard NOT needed.

	if numStrFloatDto == nil {
		// Nothing to do
		return
	}

	numStrFloatDto.isValid = true
	numStrFloatDto.numType = new(NumericValueType)
	numStrFloatDto.numType.SetFloatingPoint()
	numStrFloatDto.numericSign = new(NumericSignType)
	numStrFloatDto.numericSign.SetPositiveSign()
	numStrFloatDto.intElement = new(NumStrIntDto)
	new(numStrIntDtoUtil090).setValidAndZeroNumStrIntDto(numStrFloatDto.intElement)

	numStrFloatDto.fracElement = new(NumStrFracDto)
	new(numStrFracDtoUtil100).setValidAndZeroNumStrFracDto(numStrFloatDto.fracElement)

	numStrFloatDto.valueIsZero = true
	numStrFloatDto.valueIsPlusOne = false
	numStrFloatDto.valueIsMinusOne = false
	numStrFloatDto.hasLeadingMinusSign = false
	numStrFloatDto.hasLeadingAndTrailingParenSigns = false

	return
}
