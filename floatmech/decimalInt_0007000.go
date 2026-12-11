package floatmech

import (
	"errors"
)

type decimalIntUtil070 struct{}

func (decIntU70 *decimalIntUtil070) isValid(decInt *DecimalInt) (bool, error) {

	if decIntU70 == nil {
		return false, errors.New("decimalIntUtil070.isValid()\n" +
			"isValid() Pointer Receiver is 'nil'")
	}

	if decInt == nil {
		return false, errors.New("decimalIntUtil070.isValid()\n" +
			"Input parameter 'decInt' is a nil pointer")
	}

	var err, err2 error

	if decInt.absValIntegerElement == nil ||
		decInt.absValFractionElement == nil {

		err2 = new(decimalIntUtil050).setDecIntInvalid(decInt)

		err = errors.Join(err2, errors.New("decimalIntUtil070.isValid()\n"+
			"'decInt' is uninitialized. 'decInt' set to invalid and empty"))

		return false, err
	}

	if decInt.decimalSeparator == nil || len(decInt.decimalSeparator) == 0 {

		decInt.decimalSeparator = make([]rune, 1)
		decInt.decimalSeparator[0] = '.'

	}

	if decInt.thousandsSeparator == nil || len(decInt.thousandsSeparator) == 0 {
		decInt.thousandsSeparator = []rune{','}
	}

	if decInt.intElementIsPopulated || decInt.fracElementIsPopulated {
		decInt.isValid = true
		decInt.isPopulated = true
	} else {
		decInt.isValid = false
		err2 = new(decimalIntUtil050).setDecIntInvalid(decInt)
		return false, errors.Join(err2, errors.New("decimalIntUtil070.isValid()\n"+
			"decInt' not populated.\n'decInt' set to invalid and empty"))
	}

	return true, nil
}
