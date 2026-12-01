package floatmech

import "errors"

type numStrIntDtoUtil020 struct{}

func (nsiUtil20 *numStrIntDtoUtil020) isValidNumStrIntDto(nsidto *NumStrIntDto) (bool, error) {

	if nsiUtil20 == nil {
		return false, errors.New("numStrIntDtoUtil020: nil *numStrIntDtoUtil020")
	}

	if nsidto == nil {
		return false, errors.New("numStrIntDto: nil *numStrIntDtoUtil020")
	}

	nsidto.isValid = false
	nsidto.valueIsZero = false
	nsidto.valueIsPlusOne = false
	nsidto.valueIsMinusOne = false
	nsidto.numType.SetInteger()
	nsidto.numericSign.SetInvalid()

	var err error

	lenIntDigits := len(nsidto.intDigitsAbsValue)

	if lenIntDigits == 0 {
		err = errors.New("isValidNumStrIntDto: numStrIntDto has empty numeric digits array")
		goto errExit
	}

	if lenIntDigits == 1 && nsidto.intDigitsAbsValue[0] == '0' {
		nsidto.valueIsZero = true
	}

	if nsidto.hasLeadingMinusSign || (nsidto.hasLeadingParenSign && nsidto.hasTrailingParenSign) {

		if nsidto.valueIsZero {
			nsidto.numericSign.SetPositive()
		} else {
			nsidto.numericSign.SetNegative()
		}

	}

	if lenIntDigits == 1 && nsidto.intDigitsAbsValue[0] == '1' {

		if nsidto.numericSign.IsNegative() {
			nsidto.valueIsMinusOne = true
		} else {
			nsidto.valueIsPlusOne = true
		}
	}

	if !nsidto.numericSign.IsNegative() {
		nsidto.numericSign.SetPositive()
	}

	nsidto.isValid = true

	nsidto.numType.SetInteger()

	return true, nil

errExit:
	nsidto.isValid = false
	nsidto.valueIsZero = false
	nsidto.valueIsPlusOne = false
	nsidto.valueIsMinusOne = false
	nsidto.numType.SetInteger()
	nsidto.numericSign.SetInvalid()
	nsidto.hasLeadingMinusSign = false
	nsidto.hasLeadingParenSign = false
	nsidto.hasTrailingParenSign = false

	return false, err
}
