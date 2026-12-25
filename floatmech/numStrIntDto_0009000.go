package floatmech

// numStrIntDtoUtil090 provides internal zero-state
// initialization utilities for NumStrIntDto objects.
type numStrIntDtoUtil090 struct{}

// setValidAndZeroNumStrIntDto receives a pointer to an instance of
// NumStrIntDto and proceeds to reconfigure that instance as a
// NumStrIntDto instance in a valid state with a numeric value of
// zero.
//
// A nil pointer receiver guard is not present and not required by
// this method.
//
// # Input Parameters
//
// numStrIntDto *NumStrIntDto
// Pointer to an instance of NumStrIntDto which will be reconfigured
// as a valid NumStrIntDto instance with a numeric value of zero. The
// 'thousandsSeparatorRunes' slice will be reset to a single comma
// (',') character.
//
// # Return Parameters
//
// None.
func (nsiDtoUtil090 *numStrIntDtoUtil090) setValidAndZeroNumStrIntDto(numStrIntDto *NumStrIntDto) {

	if numStrIntDto == nil {
		// Nothing to do.
		return
	}

	numStrIntDto.isValid = true
	numStrIntDto.isPopulated = true

	numStrIntDto.numType = new(NumericValueType)
	numStrIntDto.numType.SetInteger()

	numStrIntDto.numericSign = new(NumericSignType)
	numStrIntDto.numericSign.SetPositiveSign()

	numStrIntDto.intDigitsAbsValueRunes = make([]rune, 1)

	numStrIntDto.numIntegerDigits = 1
	numStrIntDto.intDigitsAbsValueRunes[0] = '0'

	numStrIntDto.thousandsSeparatorRunes = make([]rune, 1)
	numStrIntDto.thousandsSeparatorRunes[0] = ','

	numStrIntDto.valueIsZero = true
	numStrIntDto.valueIsPlusOne = false
	numStrIntDto.valueIsMinusOne = false
	numStrIntDto.hasLeadingMinusSign = false
	numStrIntDto.hasLeadingParenSign = false
	numStrIntDto.hasTrailingParenSign = false
	numStrIntDto.hasLeadingTrailingParenSigns = false
	numStrIntDto.hasLeadingPlusSign = false

	return
}
