package floatmech

import (
	"errors"
)

type numStrFracDtoUtil030 struct{}

func (nsiUtil30 *numStrFracDtoUtil030) setInvalid(nsIntDto *NumStrFracDto) error {

	if nsiUtil30 == nil {
		return errors.New("nsiUtil is nil")
	}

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
	nsIntDto.fracDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numFractionalDigits = 0
	nsIntDto.decimalSeparatorRunes = make([]rune, 1)
	nsIntDto.decimalSeparatorRunes[0] = '.'

	return nil
}
