package floatmech

import (
	"errors"
	"fmt"
	"strings"
)

type decimalIntUtil020 struct{}

func (decIntUtil020 *decimalIntUtil020) setDecIntFromNumStr(
	destDecInt *DecimalInt, numStr string, decimalSeparatorStr string, thousandsSeparator string) error {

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

		err = new(decimalIntUtil080).setDecIntElementAsInteger(destDecInt, strElements[0], decimalSeparatorStr, thousandsSeparator)

		if err != nil {
			return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
				"Error returned by new(decimalIntUtil080).setDecIntFromNumStr()\n"+
				"Error: %v", err.Error())
		}

	}

	// MUST BE len(strElements) == 2

	err = new(decimalIntUtil080).setDecIntFloatPointValue(destDecInt, strElements[0], strElements[1], decimalSeparatorStr, thousandsSeparator)

	if err != nil {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error returned by new(decimalIntUtil080).setDecIntFromNumStr()\n"+
			"Error: %v", err.Error())
	}

	return nil
}
