package floatmech

import "errors"

type numStrIntDtoUtil020 struct{}

func (nsiUtil20 *numStrIntDtoUtil020) isValidNumStrIntDto(nsiDto *NumStrIntDto) (bool, error) {

	if nsiUtil20 == nil {
		return false, errors.New("numStrIntDtoUtil020: nil *numStrIntDtoUtil020")
	}

	if nsiDto == nil {
		return false, errors.New("numStrIntDto: nil *numStrIntDtoUtil020")
	}

	nsiDto.isValid = false
	nsiDto.valueIsZero = false
	nsiDto.valueIsPlusOne = false
	nsiDto.valueIsMinusOne = false

	if nsiDto.numType == nil {
		nsiDto.numType = new(NumericValueType)
	}

	nsiDto.numType.SetInteger()

	if nsiDto.numericSign == nil {
		nsiDto.numericSign = new(NumericSignType)
	}

	nsiDto.numericSign.SetInvalid()

	var err error

	if nsiDto.thousandsSeparatorRunes == nil {
		nsiDto.thousandsSeparatorRunes = make([]rune, 0)
	}

	if nsiDto.intDigitsAbsValueRunes == nil {
		nsiDto.intDigitsAbsValueRunes = make([]rune, 0)
	}

	lenIntDigits := len(nsiDto.intDigitsAbsValueRunes)

	if lenIntDigits == 0 {
		err = errors.New("isValidNumStrIntDto: numStrIntDto has empty numeric digits array")
		goto errExit
	}

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '0' {
		nsiDto.valueIsZero = true
		nsiDto.numericSign.SetPositive()
	}

	nsiDto.numIntegerDigits = uint(lenIntDigits)

	if nsiDto.hasLeadingMinusSign || (nsiDto.hasLeadingParenSign && nsiDto.hasTrailingParenSign) {

		if nsiDto.valueIsZero {
			nsiDto.numericSign.SetPositive()
		} else {
			nsiDto.numericSign.SetNegative()
		}

	}

	if lenIntDigits == 1 && nsiDto.intDigitsAbsValueRunes[0] == '1' {

		if nsiDto.numericSign.IsNegative() {
			nsiDto.valueIsMinusOne = true
		} else {
			nsiDto.valueIsPlusOne = true
		}
	}

	if !nsiDto.numericSign.IsNegative() {
		nsiDto.numericSign.SetPositive()
	}

	nsiDto.isValid = true

	nsiDto.numType.SetInteger()

	return true, nil

errExit:
	nsiDto.isValid = false
	nsiDto.valueIsZero = false
	nsiDto.valueIsPlusOne = false
	nsiDto.valueIsMinusOne = false

	if nsiDto.numType == nil {
		nsiDto.numType = new(NumericValueType)
	}

	nsiDto.numType.SetInvalid()

	if nsiDto.numericSign == nil {
		nsiDto.numericSign = new(NumericSignType)
	}

	nsiDto.numericSign.SetInvalid()
	nsiDto.hasLeadingMinusSign = false
	nsiDto.hasLeadingParenSign = false
	nsiDto.hasTrailingParenSign = false
	nsiDto.numIntegerDigits = 0
	nsiDto.intDigitsAbsValueRunes = make([]rune, 0)
	nsiDto.thousandsSeparatorRunes = make([]rune, 0)

	return false, err
}
