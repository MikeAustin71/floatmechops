package floatmech

import (
	"errors"
	"fmt"
	"math/big"
)

type decimalIntUtil080 struct{}

func (dIntU030 *decimalIntUtil080) setDecIntElementAsInteger(decInt *DecimalInt,
	integerNumStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	if dIntU030 == nil {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()" +
			"Pointer receiver is 'nil'")
	}

	if decInt == nil {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()" +
			"Input parameter decInt (*DecimalInt) is a nil pointer")
	}

	if len(integerNumStr) == 0 {

		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()" +
			"Input parameter integerNumStr is empty")
	}

	if len(decimalSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()" +
			"Input parameter decimalSeparator is empty")
	}

	decSeparatorRunes := []rune(decimalSeparator)

	lenDecSeparatorRunes := len(decSeparatorRunes)

	if lenDecSeparatorRunes == 0 {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()"+
			"Decimal Separator rune array is empty.\n"+
			"Input parameter decimalSeparator = %s.\n", decimalSeparator)
	}

	if len(thousandsSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()" +
			"Input parameter thousandsSeparator is empty")
	}

	thousandsSeparatorRunes := []rune(thousandsSeparator)

	lenThousandsSeparatorRunes := len(thousandsSeparatorRunes)

	if lenThousandsSeparatorRunes == 0 {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()"+
			"'thousandsSeparator' rune array is empty"+
			"Input parameter thousandsSeparator = '%s'", thousandsSeparator)
	}

	numStrIntDto, err := new(decimalIntUtil030).getNumStrIntDtoFromNumStr(integerNumStr)

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"Error returned from decimalIntUtil030.getNumStrIntDtoFromNumStr(integerNumStr)\n"+
			"integerNumStr = %s"+
			"Error: %v", integerNumStr, err.Error())
	}

	tempDestDecInt := new(DecimalInt).NewDecimalInt()

	var ok bool

	tempDestDecInt.absValIntegerElement, ok = big.NewInt(0).SetString(integerNumStr, 10)

	if !ok {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error returned from big.NewInt(0).SetString(absValNumStr, 10)\n"+
			"absValNumStr = %s\n", integerNumStr)
	}

	tempDestDecInt.isValid = true
	tempDestDecInt.isPopulated = true
	tempDestDecInt.intElementIsPopulated = true
	tempDestDecInt.absValFractionElement = big.NewInt(0)
	tempDestDecInt.fracElementIsPopulated = false
	tempDestDecInt.valueIsFloat = false
	tempDestDecInt.decimalSeparator = make([]rune, lenDecSeparatorRunes)

	for i := range lenDecSeparatorRunes {
		tempDestDecInt.decimalSeparator[i] = decSeparatorRunes[i]
	}

	tempDestDecInt.thousandsSeparator = make([]rune, lenThousandsSeparatorRunes)

	for i := range lenThousandsSeparatorRunes {
		tempDestDecInt.thousandsSeparator[i] = thousandsSeparatorRunes[i]
	}

	tempDestDecInt.fracElementIsPopulated = false
	tempDestDecInt.absValFractionElement = big.NewInt(0)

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

	err = tempDestDecInt.numSignType.CopyIn(numSignType)

	if err != nil {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error returned from tempDestDecInt.numSignType.CopyIn(numSignType)\n"+
			"Error: %v", err.Error())
	}

	err = new(decimalIntUtil040).cloneInto(tempDestDecInt, decInt)

	if err != nil {
		return fmt.Errorf("numStrIntDtoUitl020.setDecIntFromNumStr()\n"+
			"Error returned from decimalIntUtil040.cloneInto(tempDestDecInt, destDecInt)\n"+
			"Error: %v", err)
	}

	return nil
}
