package floatmech

import "errors"

type numStrIntDtoUtil030 struct{}

func (nsiUtil30 *numStrIntDtoUtil030) setInvalid(nsIntDto *NumStrIntDto) error {

	if nsiUtil30 == nil {
		return errors.New("nsiUtil is nil")
	}

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType.SetInvalid()
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numIntegerDigits = 0

	return nil
}
