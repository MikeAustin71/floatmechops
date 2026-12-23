package floatmech

type numStrFracDtoUtil100 struct{}

func (nsfUtil100 *numStrFracDtoUtil100) getValidAndZeroNumStrFracDto() *NumStrFracDto {

	newValidZeroNumStrFracDto := &NumStrFracDto{}

	newValidZeroNumStrFracDto.isValid = true
	newValidZeroNumStrFracDto.isPopulated = true
	newValidZeroNumStrFracDto.valueIsZero = true
	newValidZeroNumStrFracDto.valueIsPlusOne = false
	newValidZeroNumStrFracDto.valueIsMinusOne = false
	newValidZeroNumStrFracDto.numType = new(NumericValueType)
	newValidZeroNumStrFracDto.numType.SetFractionPart()
	newValidZeroNumStrFracDto.numericSign = new(NumericSignType)
	newValidZeroNumStrFracDto.numericSign.SetPositiveSign()
	newValidZeroNumStrFracDto.hasLeadingMinusSign = false
	newValidZeroNumStrFracDto.hasLeadingParenSign = false
	newValidZeroNumStrFracDto.hasTrailingParenSign = false
	newValidZeroNumStrFracDto.hasLeadingPlusSign = false
	newValidZeroNumStrFracDto.fracDigitsAbsValueRunes = make([]rune, 1)
	newValidZeroNumStrFracDto.fracDigitsAbsValueRunes[0] = '0'
	newValidZeroNumStrFracDto.numFractionalDigits = 0
	newValidZeroNumStrFracDto.decimalSeparatorRunes = make([]rune, 1)
	newValidZeroNumStrFracDto.decimalSeparatorRunes[0] = '.'

	return newValidZeroNumStrFracDto
}
