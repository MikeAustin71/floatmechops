package floatmech

import (
	"errors"
	"fmt"
)

type numStrFloatUtil020 struct{}

func (nsfU20 *numStrFloatUtil020) isValidNumStrFloatDto(nsFloat *NumStrFloatDto) (bool, error) {

	nsFloat.isValid = false

	if nsFloat.intElement == nil || nsFloat.fracElement == nil {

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

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	}

	if nsFloat.hasLeadingMinusSign || nsFloat.hasLeadingAndTrailingParenSigns {
		nsFloat.numericSign.IsNegative()
	} else {
		nsFloat.numericSign.IsPositive()
	}

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.fracElement.valueIsZero &&
		nsFloat.intElement.valueIsOne {

		if nsFloat.numericSign.IsPositive() {

			nsFloat.valueIsPlusOne = true
			nsFloat.valueIsZero = false
			nsFloat.valueIsMinusOne = false

		} else {
			// numericSign.IsNegative()

			nsFloat.valueIsPlusOne = false
			nsFloat.valueIsZero = false
			nsFloat.valueIsMinusOne = true

		} // End of if-else statement
	} // End of if statement

	if nsFloat.fracElement.valueIsZero &&
		nsFloat.intElement.valueIsZero {

		nsFloat.valueIsZero = true
		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsMinusOne = true

	}

	return nsFloat.isValid, nil

}
