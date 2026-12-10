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

	tempDestDecInt := new(DecimalInt)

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

	var inputRunes, outputRunes []rune
	var lenInputRunes int
	var foundFirstIntDigit bool
	var integerDigitCnt, fractionalDigitCnt uint

	var ok bool

	if len(strElements[0]) > 0 {

		foundFirstIntDigit = false

		inputRunes = []rune(strElements[0])
		lenInputRunes = len(inputRunes)

		outputRunes = make([]rune, 0)

		for i := range lenInputRunes {

			if inputRunes[i] >= '0' && inputRunes[i] <= '9' {
				outputRunes = append(outputRunes, inputRunes[i])
				foundFirstIntDigit = true
				tempDestDecInt.hasTrailingParenSign = false
				integerDigitCnt++
				continue
			}

			if inputRunes[i] == '-' && !foundFirstIntDigit {
				tempDestDecInt.hasLeadingMinusSign = true
			}

			if inputRunes[i] == '(' && !foundFirstIntDigit {
				tempDestDecInt.hasLeadingParenSign = true
			}

			if inputRunes[i] == ')' && foundFirstIntDigit {
				tempDestDecInt.hasTrailingParenSign = true
			}

		}

		intStr := string(outputRunes)

		if len(intStr) > 0 {

			tempDestDecInt.absValIntegerElement, ok = big.NewInt(0).SetString(intStr, 10)

			if !ok {
				return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
					"Error: BigInt conversion failed on integer digits\n"+
					"big.NewInt(0).SetString(intStr, 10)\n"+
					"numStr = %s\n"+
					"Conversion intStr = %s\n", numStr, intStr)
			}

		} else {
			tempDestDecInt.absValIntegerElement = big.NewInt(0)
		}

	}

	if len(strElements[1]) > 1 {

		outputRunes = make([]rune, 0)
		outputRunes = []rune(decimalSeparatorStr)
		lenOutputRunes := len(outputRunes)

		destDecInt.decimalSeparator = make([]rune, lenOutputRunes)

		for i := range lenOutputRunes {
			destDecInt.decimalSeparator[i] = outputRunes[i]
		}

		inputRunes = make([]rune, 0)
		inputRunes = []rune(strElements[1])
		lenInputRunes = len(inputRunes)
		outputRunes = make([]rune, 0)
		foundFirstIntDigit = false

		for i := range lenInputRunes {

			if inputRunes[i] >= '0' && inputRunes[i] <= '9' {
				outputRunes = append(outputRunes, inputRunes[i])
				foundFirstIntDigit = true
				tempDestDecInt.hasTrailingParenSign = false
				fractionalDigitCnt++
			}

			if inputRunes[i] == ')' && foundFirstIntDigit {
				tempDestDecInt.hasTrailingParenSign = false
			}
		}

		fractionStr := string(outputRunes)

		if len(fractionStr) > 0 {
			destDecInt.absValFractionElement, ok = big.NewInt(0).SetString(fractionStr, 10)
			if !ok {
				return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
					"Error: BigInt conversion failed on decimal digits\n"+
					"big.NewInt(0).SetString(decimalStr, 10)\n"+
					"numStr = %s\n"+
					"Conversion decimalStr = %s\n", numStr, fractionStr)
			}
		}

	} else {
		tempDestDecInt.absValFractionElement = big.NewInt(0)
	}

	zeroBigInt := big.NewInt(0)

	oneBigInt := big.NewInt(1)

	if tempDestDecInt.hasLeadingParenSign && tempDestDecInt.hasTrailingParenSign {

		tempDestDecInt.hasLeadingTrailingParenSign = true
		tempDestDecInt.signValue = -1
	}

	if tempDestDecInt.hasLeadingMinusSign {
		tempDestDecInt.hasLeadingMinusSign = true
		tempDestDecInt.signValue = -1
	}

	if integerDigitCnt == 1 && (fractionalDigitCnt == 1 || fractionalDigitCnt == 0) {

		if tempDestDecInt.absValIntegerElement.Cmp(oneBigInt) == 0 && tempDestDecInt.absValFractionElement.Cmp(zeroBigInt) == 0 {
			if tempDestDecInt.signValue == -1 {
				tempDestDecInt.valueIsMinusOne = true
				tempDestDecInt.valueIsPlusOne = false
			}
			tempDestDecInt.valueIsPlusOne = true
			tempDestDecInt.valueIsMinusOne = false
		}

		if tempDestDecInt.absValIntegerElement.Cmp(zeroBigInt) == 0 && tempDestDecInt.absValFractionElement.Cmp(zeroBigInt) == 0 {

			tempDestDecInt.valueIsZero = true
			tempDestDecInt.signValue = 0
		}
	}

	tempDestDecInt.isValid = true

	err = new(decimalIntUtil040).cloneInto(tempDestDecInt, destDecInt)

	if err != nil {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error return from new(decimalIntUtil040).cloneInto(tempDestDecInt, destDecInt)\n"+
			"Error = %v\n", err)
	}

	return nil
}
