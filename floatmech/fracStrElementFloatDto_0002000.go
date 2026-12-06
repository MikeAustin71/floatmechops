package floatmech

import "errors"

type fracStrEleFloatUtil020 struct{}

func (fseFloatU20 *fracStrEleFloatUtil020) isValidFracStrElementFloatDto(fseFloat *FracStrElementFloatDto) (bool, error) {

	if fseFloatU20 == nil {
		return false, errors.New("isValidFracStrElementFloatDto() nil fracStrEleFloatUtil020")
	}

	lenPureFracDigits := uint(len(fseFloat.fracDigitsAbsValue))

	if lenPureFracDigits == 0 {
		fseFloat.numFractionalDigits = 0
		fseFloat.isValid = false
		fseFloat.valueIsZero = false
		fseFloat.hasTrailingRightParenSign = false

		return false, errors.New("'pureFracDigits' is empty. FracStrElementFloatDto is invalid")
	}

	fseFloat.numFractionalDigits = lenPureFracDigits
	fseFloat.isValid = true
	fseFloat.valueIsZero = true

	for _, char := range fseFloat.fracDigitsAbsValue {

		if char >= '1' && char <= '9' {
			fseFloat.valueIsZero = false
			break
		}
	}

	return true, nil
}
