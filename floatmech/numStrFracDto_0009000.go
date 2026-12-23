package floatmech

type numStrFracDtoUtil090 struct{}

func (nsfUtil50 *numStrFracDtoUtil090) getInvalidNumStrFracDto() *NumStrFracDto {

	newInvalidNumStrFracDto := new(numStrFracDtoUtil100).getValidAndZeroNumStrFracDto()

	newInvalidNumStrFracDto.isValid = false
	newInvalidNumStrFracDto.isPopulated = false
	newInvalidNumStrFracDto.valueIsZero = false
	newInvalidNumStrFracDto.valueIsPlusOne = false
	newInvalidNumStrFracDto.valueIsMinusOne = false
	newInvalidNumStrFracDto.numType = new(NumericValueType)
	newInvalidNumStrFracDto.numType.SetInvalidNumericValueType()
	newInvalidNumStrFracDto.numericSign = new(NumericSignType)
	newInvalidNumStrFracDto.numericSign.SetInvalidNumericSign()

	return newInvalidNumStrFracDto
}
