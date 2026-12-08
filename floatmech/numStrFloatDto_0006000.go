package floatmech

import "errors"

type numStrFloatUtil060 struct{}

func (nsfU60 *numStrFloatUtil060) setInvalid(nsFloat *NumStrFloatDto) error {

	if nsfU60 == nil {
		return errors.New("numStrFloatUtil060.setInvalid()\n" +
			"pointer receiver is nil\n")
	}

	nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

	nsFloat.isValid = false
	nsFloat.numType = new(NumericValueType).NewNumericValueType()
	nsFloat.numericSign = new(NumericSignType).NewNumericSignType()
	nsFloat.thousandsSeparatorRunes = make([]rune, 0)
	nsFloat.decimalSeparator = make([]rune, 0)
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false

	return nil
}
