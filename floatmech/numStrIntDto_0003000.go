package floatmech

type numStrIntDtoUtil030 struct{}

func (nsiUtil30 *numStrIntDtoUtil030) setInvalid(nsIntDto *NumStrIntDto) error {

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType = new(NumericValueType)
	nsIntDto.numType.SetInvalid()
	nsIntDto.numericSign = new(NumericSignType)
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numIntegerDigits = 0
	nsIntDto.thousandsSeparatorRunes = make([]rune, 1)
	nsIntDto.thousandsSeparatorRunes[0] = ','

	return nil
}
