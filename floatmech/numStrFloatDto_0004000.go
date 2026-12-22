package floatmech

import (
	"errors"
)

type numStrFloatUtil040 struct{}

func (nsfU40 *numStrFloatUtil040) isValidNumStrFloatDto(nsFloat *NumStrFloatDto) (bool, error) {

	if nsfU40 == nil {
		return false, errors.New("nil numStrFloatUtil020")
	}

	if nsFloat == nil {
		return false, errors.New("numStrFloatUtil040.isValidNumStrFloatDto()\n" +
			"Input parameter 'nsFloat' is a nil pointer")
	}

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	nsFloat.isValid = false

	nsFloat.numericSign.SetInvalidNumericSign()

	nsFloat.numType.SetInvalidNumericValueType()

	var isValidIntElement, isValidFracElement bool

	isValidIntElement, _ = nsFloat.intElement.IsValidOnError()

	isValidFracElement, _ = nsFloat.fracElement.IsValidOnError()

	if !isValidIntElement || !isValidFracElement {
		goto errExit
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.intElement.hasLeadingMinusSign || (nsFloat.intElement.hasLeadingParenSign &&
		nsFloat.fracElement.hasTrailingParenSign) {

		nsFloat.numericSign.SetNegativeSign()

	} else {

		nsFloat.numericSign.SetPositiveSign()
	}

	if nsFloat.intElement.valueIsZero && nsFloat.fracElement.valueIsZero {

		nsFloat.valueIsZero = true

	} else {

		nsFloat.valueIsZero = false

	}

	if nsFloat.intElement.valueIsPlusOne && nsFloat.fracElement.valueIsZero {

		if nsFloat.numericSign.IsNegative() {

			nsFloat.valueIsMinusOne = true

			nsFloat.valueIsPlusOne = false

		} else {

			nsFloat.valueIsMinusOne = false

			nsFloat.valueIsPlusOne = true
		}

	}

	if nsFloat.intElement.hasLeadingMinusSign {
		nsFloat.hasLeadingMinusSign = true
	} else {
		nsFloat.hasLeadingMinusSign = false
	}

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	} else {
		nsFloat.hasLeadingAndTrailingParenSigns = false
	}

	return nsFloat.isValid, nil

errExit:

	err1Str := ""

	err2Str := ""

	var err error

	err = nil

	if !isValidIntElement {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
		err1Str = "Invalid Integer Element\n"
	}

	if !isValidFracElement {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
		err2Str = "Invalid Fraction Element\n"
	}

	if err1Str != err2Str {
		err = errors.New("numStrFloatUtil040.isValidNumStrFloatDto()\n" + err1Str + err2Str)
	}

	nsFloat.isValid = false
	nsFloat.numType = new(NumericValueType).NewNumericValueType()
	nsFloat.numericSign = new(NumericSignType).NewNumericSignType()
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false

	return false, err
}
