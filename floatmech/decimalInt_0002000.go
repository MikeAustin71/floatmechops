package floatmech

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

type decimalIntUtil020 struct{}

func (decIntUtil020 *decimalIntUtil020) setDecIntFromNumStr(
	destDecInt *DecimalInt, numStr string, decimalSeparatorStr string) error {

	if decIntUtil020 == nil {
		return errors.New("numStrIntDtoUitl020.setDecIntFromNumStr()\n" +
			"pointer receiver is nil\n")
	}

	if destDecInt == nil {
		return errors.New("numStrIntDtoUitl020.setDecIntFromNumStr()\n" +
			"Error: Input parameter destDecInt is a nil pointer")
	}

	tempDestDecInt := new(DecimalInt).NewDecimalInt()

	err := new(decimalIntUtil050).setDecIntInvalid(tempDestDecInt)

	if err != nil {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error returned by new(decimalIntUtil050).setDecIntInvalid(tempDestDecInt)\n"+
			"Error: %v", err.Error())
	}

	if len(numStr) == 0 {
		return errors.New("numStrIntDtoUitl020.setDecIntFromNumStr()\n" +
			"Error: Input parameter numStr is empty string")
	}

	if len(decimalSeparatorStr) == 0 {
		return errors.New("numStrIntDtoUitl020.setDecIntFromNumStr()\n" +
			"Error: Input parameter decimalSeparator is empty string")
	}

	strElements := strings.Split(numStr, decimalSeparatorStr)

	if len(strElements) > 2 {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error: Input parameter 'numStr' separated on decimalSeparator into\n"+
			"more that two components.\n"+
			"numStr = %s\n"+
			"decimalSeparator= %s\n", numStr, decimalSeparatorStr)
	}

	if len(strElements) < 1 {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error: Input parameter numStr did not separate into integer and\n"+
			"decimal components. numStr = %s\n", numStr)
	}

	if len(strElements) == 1 {

		numStrIntDto, err := new(decimalIntUtil030).setDecIntElementIntFromIntNumStr(strElements[0])

		if err != nil {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
				"Error returned from decimalIntUtil030.setDecIntElementIntFromIntNumStr(strElements[0])\n"+
				"Error: %v", err.Error())
		}

		absValNumStr, err := numStrIntDto.GetIntNumStrAbsValueStr()

		if err != nil {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
				"Error returned from NumStrIntDto.GetIntNumStrAbsValueStr()\n"+
				"Error: %v", err.Error())
		}

		tempDestDecInt = new(DecimalInt).NewDecimalInt()
		var ok bool

		tempDestDecInt.absValIntegerElement, ok = big.NewInt(0).SetString(absValNumStr, 10)

		if !ok {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
				"Error returned from big.NewInt(0).SetString(absValNumStr, 10)\n"+
				"absValNumStr = %s\n"+
				"Original 'numStr' = %s", absValNumStr, strElements[0])
		}

		tempDestDecInt.isValid = true
		tempDestDecInt.isPopulated = true
		tempDestDecInt.intElementIsPopulated = true
		tempDestDecInt.absValFractionElement = big.NewInt(0)
		tempDestDecInt.fracElementIsPopulated = false
		tempDestDecInt.valueIsFloat = false
		tempDestDecInt.decimalSeparator = make([]rune, 1)
		tempDestDecInt.decimalSeparator[0] = '.'
		tempDestDecInt.thousandsSeparator = make([]rune, 1)
		tempDestDecInt.thousandsSeparator[0] = ','
		tempDestDecInt.fracElementIsPopulated = false
		tempDestDecInt.valueIsZero, _ = numStrIntDto.GetValueIsZero()
		tempDestDecInt.valueIsPlusOne, _ = numStrIntDto.GetValueIsPlusOne()
		tempDestDecInt.valueIsMinusOne, _ = numStrIntDto.GetValueIsMinusOne()
		tempDestDecInt.hasLeadingMinusSign, _ = numStrIntDto.GetHasLeadingMinusSign()
		tempDestDecInt.hasLeadingPlusSign, _ = numStrIntDto.GetHasLeadingPlusSign()
		tempDestDecInt.hasLeadingParenSign, _ = numStrIntDto.GetHasLeadingParenSign()
		tempDestDecInt.hasTrailingParenSign, _ = numStrIntDto.GetHasTrailingParenSign()
		tempDestDecInt.hasLeadingTrailingParenSign, _ = numStrIntDto.GetHasLeadingTrailingParenSigns()
		numSignType, _ := numStrIntDto.GetNumericSignType()

		if !numSignType.IsValid() {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n" +
				"Error: The Numeric Sign Type returned from NumStrIntDto.GetNumericSignType()\n" +
				"is invalid.\nSetting 'decInt' to invalid and empty.")
		}

		if tempDestDecInt.valueIsZero {

			tempDestDecInt.signValue = 0

		} else if numSignType.IsNegative() {

			tempDestDecInt.signValue = -1

		} else {

			tempDestDecInt.signValue = 1

		}

		err = new(decimalIntUtil040).cloneInto(tempDestDecInt, destDecInt)

		if err != nil {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
				"Error returned from decimalIntUtil040.cloneInto(tempDestDecInt, destDecInt)\n"+
				"Error: %v", err)
		}

	}

	// MUST BE len(strElements) == 2

	// TODO - finish floating point

	return nil
}
