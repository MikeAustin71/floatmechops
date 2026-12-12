package floatmech

import (
	"errors"
	"fmt"
	"math/big"
	"sync"
)

type DecimalInt struct {
	mu                          sync.Mutex
	isValid                     bool
	isPopulated                 bool
	absValIntegerElement        *big.Int
	intElementIsPopulated       bool
	absValFractionElement       *big.Int
	fracElementIsPopulated      bool
	decimalSeparator            []rune
	thousandsSeparator          []rune
	valueIsZero                 bool
	valueIsFloat                bool // Value has fractional digits
	valueIsPlusOne              bool
	valueIsMinusOne             bool
	hasLeadingMinusSign         bool
	hasLeadingPlusSign          bool
	hasLeadingParenSign         bool
	hasTrailingParenSign        bool
	hasLeadingTrailingParenSign bool
	numSignType                 NumericSignType // -1, 0, or 1

}

func (decInt *DecimalInt) CloneNoError() *DecimalInt {

	newDestDecInt := new(decimalIntUtil030).newEmptyDecimalInt()

	if decInt == nil {
		return newDestDecInt
	}

	_ = new(decimalIntUtil040).cloneInto(decInt, newDestDecInt)

	return newDestDecInt
}

func (decInt *DecimalInt) CloneOnError() (*DecimalInt, error) {

	newDestDecInt := new(decimalIntUtil030).newEmptyDecimalInt()

	if decInt == nil {
		return newDestDecInt, errors.New("DecimalInt.CloneOnError()\n" +
			"Error: pointer receiver is nil\n")
	}

	err := new(decimalIntUtil040).cloneInto(decInt, newDestDecInt)

	if err != nil {

		return new(decimalIntUtil030).newEmptyDecimalInt(),
			fmt.Errorf("DecimalInt.CloneOnError()"+
				"Error returned by numStrIntDtoUtil040.cloneInto()"+
				"Error: %v", err)
	}

	return newDestDecInt, nil
}

func (decInt *DecimalInt) CopyIn(source *DecimalInt) error {

	if decInt == nil {
		return errors.New("DecimalInt.CopyIn()\n" +
			"Error: pointer receiver is nil\n")
	}

	err := new(decimalIntUtil040).cloneInto(source, decInt)

	if err != nil {

		return fmt.Errorf("DecimalInt.CloneOnError()"+
			"Error returned by numStrIntDtoUtil040.cloneInto()"+
			"Error: %v", err)
	}

	return nil
}

func (decInt *DecimalInt) CopyOut(destination *DecimalInt) error {

	if decInt == nil {
		return errors.New("DecimalInt.CopyIn()\n" +
			"Error: pointer receiver is nil\n")
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	destination.mu.Lock()
	defer destination.mu.Unlock()

	err := new(decimalIntUtil040).cloneInto(decInt, destination)

	if err != nil {

		return fmt.Errorf("DecimalInt.CloneOnError()"+
			"Error returned by numStrIntDtoUtil040.cloneInto()"+
			"Error: %v", err)
	}

	return nil
}

func (decInt *DecimalInt) NewDecimalInt() *DecimalInt {

	return new(decimalIntUtil030).newEmptyDecimalInt()
}

func (decInt *DecimalInt) SetDecimalIntNumStr(numStr string, decimalSeparator string, thousandsSeparator string) error {

	if decInt == nil {
		return errors.New("DecimalInt.SetDecimalIntNumStr()\n" +
			"Error: pointer receiver is nil\n")
	}

	return new(decimalIntUtil020).setDecIntFromNumStr(decInt, numStr, decimalSeparator, thousandsSeparator)
}
