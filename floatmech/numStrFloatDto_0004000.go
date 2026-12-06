package floatmech

import (
	"errors"
	"fmt"
)

type numStrFloatUtil040 struct{}

func (nsfU40 *numStrFloatUtil040) isValidNumStrFloatDto(nsFloat *NumStrFloatDto) (bool, error) {

	if nsfU40 == nil {
		return false, errors.New("nil numStrFloatUtil020")
	}

	nsFloat.isValid = false

	if nsFloat.intElement == nil || nsFloat.fracElement == nil {

		nsFloat.intElement = nil
		nsFloat.fracElement = nil

		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	isValid, err := nsFloat.intElement.IsValid()

	if err != nil {

		return isValid, fmt.Errorf("error: NumStrFloatDto object is invalid\n"+
			"Integer Element Error: %s", err)
	}

	isValid, err = nsFloat.fracElement.IsValid()

	if err != nil {
		return isValid, fmt.Errorf("error: NumStrFloatDto object is invalid\n"+
			"Fractional Element Error: %s", err)
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	nsFloat.hasLeadingMinusSign = nsFloat.intElement.hasLeadingMinusSign

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingRightParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	}

	if nsFloat.hasLeadingMinusSign || nsFloat.hasLeadingAndTrailingParenSigns {
		nsFloat.numericSign.SetNegative()
	} else {
		nsFloat.numericSign.SetPositive()
	}

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.fracElement.valueIsZero &&
		nsFloat.intElement.valueIsOne {

		if nsFloat.numericSign.IsPositive() {

			nsFloat.valueIsZero = false
			nsFloat.valueIsPlusOne = true
			nsFloat.valueIsMinusOne = false

		} else {
			// numericSign.IsNegative()

			nsFloat.valueIsZero = false
			nsFloat.valueIsPlusOne = false
			nsFloat.valueIsMinusOne = true

		} // End of if-else statement
	} // End of if statement

	if nsFloat.fracElement.valueIsZero &&
		nsFloat.intElement.valueIsZero {

		nsFloat.valueIsZero = true
		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsMinusOne = false

	}

	return nsFloat.isValid, nil
}
