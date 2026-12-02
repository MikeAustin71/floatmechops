package floatmech

import "errors"

type intStrElementFloatUtil020 struct{}

func (iseU20 *intStrElementFloatUtil020) isValidIntStrElement(iseFloat *IntStrElementFloatDto) (bool, error) {

	if iseU20 == nil {

		err := errors.New("intStrElementFloatUtil020.isValidIntStrElement: nil intStrElementFloatUtil020")

		return false, err
	}

	if iseFloat == nil {
		return false, errors.New("intStrElementFloatDto: nil input parameter 'iseFloat'")
	}

	var err error

	lenIntDigits := len(iseFloat.intDigitsAbsValue)

	// We should have at least one digit, even if
	// that digit is a zero.
	if lenIntDigits == 0 {

		iseFloat.isValid = false

		err = errors.New("error: 'pureIntDigits' is empty. IntStrElementFloatDto object is invalid")

		goto errExit
	}

	iseFloat.isValid = true
	iseFloat.numIntegerDigits = uint(lenIntDigits)

	if iseFloat.numIntegerDigits == 1 && iseFloat.intDigitsAbsValue[0] == '1' {
		iseFloat.valueIsOne = true
		iseFloat.valueIsZero = false
	}

	if iseFloat.numIntegerDigits == 1 && iseFloat.intDigitsAbsValue[0] == '0' {
		iseFloat.valueIsOne = false
		iseFloat.valueIsZero = true
	}

	return true, nil

errExit:

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsOne = false
	iseFloat.valueIsZero = true

	return false, err
}
