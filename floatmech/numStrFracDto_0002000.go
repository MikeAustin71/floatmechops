package floatmech

import "errors"

type numStrFracDtoUtil020 struct{}

func (nsiUtil20 *numStrFracDtoUtil020) isValidNumStrFracDto(nsFracDto *NumStrFracDto) (bool, error) {

	if nsiUtil20 == nil {
		return false, errors.New("isValidNumStrFracDto: nil *numStrFracDtoUtil020")
	}

	if nsFracDto == nil {
		return false, errors.New("isValidNumStrFracDto: Input parameter nsFracDto is nil")
	}

	nsFracDto.isValid = false
	nsFracDto.valueIsZero = false
	nsFracDto.valueIsPlusOne = false
	nsFracDto.valueIsMinusOne = false

	if nsFracDto.numType == nil {
		nsFracDto.numType = new(NumericValueType).NewNumericValueType()
	}

	if nsFracDto.decimalSeparatorRunes == nil ||
		len(nsFracDto.decimalSeparatorRunes) == 0 {

		nsFracDto.decimalSeparatorRunes = make([]rune, 1)

		nsFracDto.decimalSeparatorRunes[0] = '.'
	}

	nsFracDto.numType.SetFractionPart()

	if nsFracDto.numericSign == nil {

		nsFracDto.numericSign = new(NumericSignType).NewNumericSignType()
	}

	nsFracDto.numericSign.SetInvalid()

	var err error

	nsFracDto.numFractionalDigits = uint(len(nsFracDto.fracDigitsAbsValueRunes))

	if nsFracDto.numFractionalDigits == 0 {
		err = errors.New("isValidNumStrIntDto: Input parameter nsFracDto has empty numeric digits array")
		goto errExit
	}

	if nsFracDto.numFractionalDigits == 1 && nsFracDto.fracDigitsAbsValueRunes[0] == '0' {
		nsFracDto.valueIsZero = true
	}

	if nsFracDto.hasLeadingMinusSign || (nsFracDto.hasLeadingParenSign && nsFracDto.hasTrailingParenSign) {

		if nsFracDto.valueIsZero {
			nsFracDto.numericSign.SetPositive()
		} else {
			nsFracDto.numericSign.SetNegative()
		}

	}

	if nsFracDto.numFractionalDigits == 1 && nsFracDto.fracDigitsAbsValueRunes[0] == '1' {

		if nsFracDto.numericSign.IsNegative() {
			nsFracDto.valueIsMinusOne = true
		} else {
			nsFracDto.valueIsPlusOne = true
		}
	}

	if !nsFracDto.numericSign.IsNegative() {
		nsFracDto.numericSign.SetPositive()
	}

	nsFracDto.isValid = true

	nsFracDto.numType.SetFractionPart()

	return true, nil

errExit:

	_ = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	return false, err
}
