package floatmech

import (
	"errors"
	"fmt"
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

	err := new(decimalIntUtil060).setDecIntEmpty(decInt)

	if err != nil {
		return fmt.Errorf("decimalIntUtil050.setDecIntEmpty()\n"+
			"Error returned by new(decimalIntUtil060).setDecIntEmpty(decInt)\n"+
			"Error: %v", err.Error())
	}

	decInt.isValid = false

	return nil
}
