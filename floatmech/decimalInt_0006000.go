package floatmech

import (
	"errors"
	"math/big"
)

type decimalIntUtil060 struct{}

func (decIntU60 *decimalIntUtil060) setDecIntEmpty(decInt *DecimalInt) error {

	if decIntU60 == nil {
		return errors.New("decimalIntUtil060.setDecIntEmpty()\n" +
			"Error: pointer receiver is nil")
	}

	if decInt == nil {
		return errors.New("decimalIntUtil060.setDecIntEmpty()\n" +
			"Error: Input parameter 'decimalInt' is nil")
	}

	decInt.isValid = true
	decInt.isPopulated = false
	decInt.absValIntegerElement = big.NewInt(0)
	decInt.intElementIsPopulated = false
	decInt.absValFractionElement = big.NewInt(0)
	decInt.fracElementIsPopulated = false
	decInt.decimalSeparator = make([]rune, 1)
	decInt.decimalSeparator[0] = '.'
	decInt.thousandsSeparator = make([]rune, 1)
	decInt.thousandsSeparator[0] = ','
	decInt.valueIsZero = true
	decInt.valueIsFloat = false // Value has fractional digits
	decInt.valueIsPlusOne = false
	decInt.valueIsMinusOne = false
	decInt.hasLeadingMinusSign = false
	decInt.hasLeadingPlusSign = false
	decInt.hasLeadingParenSign = false
	decInt.hasTrailingParenSign = false
	decInt.hasLeadingTrailingParenSign = false
	decInt.numSignType = new(NumericSignType)
	decInt.numSignType.SetInvalidNumericSign()

	return nil
}
