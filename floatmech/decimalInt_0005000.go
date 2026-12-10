package floatmech

import (
	"errors"
	"math/big"
)

type decimalIntUtil050 struct{}

func (decIntUtil50 *decimalIntUtil050) setDecIntInvalid(decInt *DecimalInt) error {

	if decIntUtil50 == nil {
		return errors.New("decimalIntUtil050.setDecIntInvalid()\n" +
			"Error: pointer receiver is nil")
	}

	if decInt == nil {
		return errors.New("decimalIntUtil050.setDecIntInvalid()\n" +
			"Error: Input parameter 'decimalInt' is nil")
	}

	decInt.isValid = false
	decInt.absValIntegerElement = big.NewInt(0)
	decInt.absValFractionElement = big.NewInt(0)
	decInt.decimalSeparator = make([]rune, 0)
	decInt.valueIsZero = true
	decInt.valueIsFloat = false // Value has fractional digits
	decInt.valueIsPlusOne = false
	decInt.valueIsMinusOne = false
	decInt.hasLeadingMinusSign = false
	decInt.hasLeadingPlusSign = false
	decInt.hasLeadingParenSign = false
	decInt.hasTrailingParenSign = false
	decInt.hasLeadingTrailingParenSign = false
	decInt.signValue = 0 // -1, 0, or 1

	return nil
}
