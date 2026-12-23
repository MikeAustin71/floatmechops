package floatmech

type numStrIntDtoUtil080 struct{}

func (nsiDU080 *numStrIntDtoUtil080) getInvalidNumStrIntDto() *NumStrIntDto {

	if nsiDU080 == nil {
		return new(NumStrIntDto)
	}

	newInvalidNumStrIntDto := new(numStrIntDtoUtil090).getValidAndZeroNumStrIntDto()

	newInvalidNumStrIntDto.isValid = false
	newInvalidNumStrIntDto.isPopulated = false

	newInvalidNumStrIntDto.numType.SetInvalidNumericValueType()

	newInvalidNumStrIntDto.numericSign.SetInvalidNumericSign()

	newInvalidNumStrIntDto.valueIsZero = false

	return newInvalidNumStrIntDto
}
