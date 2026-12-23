package floatmech

type numStrIntDtoUtil090 struct{}

func (nsiDU090 *numStrIntDtoUtil090) getValidAndZeroNumStrIntDto() *NumStrIntDto {

	newValidZeroNumStrIntDto := &NumStrIntDto{}

	newValidZeroNumStrIntDto.isValid = true
	newValidZeroNumStrIntDto.isPopulated = true

	newValidZeroNumStrIntDto.numType = new(NumericValueType)
	newValidZeroNumStrIntDto.numType.SetInteger()

	newValidZeroNumStrIntDto.numericSign = new(NumericSignType)
	newValidZeroNumStrIntDto.numericSign.SetPositiveSign()

	newValidZeroNumStrIntDto.intDigitsAbsValueRunes = make([]rune, 1)

	newValidZeroNumStrIntDto.numIntegerDigits = 1
	newValidZeroNumStrIntDto.intDigitsAbsValueRunes[0] = '0'

	newValidZeroNumStrIntDto.thousandsSeparatorRunes = make([]rune, 1)
	newValidZeroNumStrIntDto.thousandsSeparatorRunes[0] = ','

	newValidZeroNumStrIntDto.valueIsZero = true
	newValidZeroNumStrIntDto.valueIsPlusOne = false
	newValidZeroNumStrIntDto.valueIsMinusOne = false
	newValidZeroNumStrIntDto.hasLeadingMinusSign = false
	newValidZeroNumStrIntDto.hasLeadingParenSign = false
	newValidZeroNumStrIntDto.hasTrailingParenSign = false
	newValidZeroNumStrIntDto.hasLeadingTrailingParenSigns = false
	newValidZeroNumStrIntDto.hasLeadingPlusSign = false

	return newValidZeroNumStrIntDto
}
