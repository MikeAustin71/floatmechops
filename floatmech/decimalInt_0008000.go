package floatmech

import (
	"errors"
	"fmt"
	"math/big"
)

type decimalIntUtil080 struct{}

// setDecIntElementAsInteger
//
// Note: Decimal Separator defaults to the USA period or decimal point '.'.
func (dIntU080 *decimalIntUtil080) setDecIntElementAsInteger(decInt *DecimalInt,
	integerNumStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	if dIntU080 == nil {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()\n" +
			"Pointer receiver is 'nil'\n")
	}

	if decInt == nil {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()\n" +
			"Input parameter decInt (*DecimalInt) is a nil pointer\n")
	}

	if len(integerNumStr) == 0 {

		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()\n" +
			"Input parameter integerNumStr is empty\n")
	}

	if len(thousandsSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()\n" +
			"Input parameter thousandsSeparator is empty\n")
	}

	if len(decimalSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntElementAsInteger()\n" +
			"Input parameter decimalSeparator is empty\n")
	}

	decSeparatorRunes := []rune(decimalSeparator)

	lenDecSeparatorRunes := len(decSeparatorRunes)

	if lenDecSeparatorRunes == 0 {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"Input parameter decimalSeparator converted to a zero length rune array\n"+
			"Input parameter decimalSeparator = %s\n", decimalSeparator)
	}

	thousandsSeparatorRunes := []rune(thousandsSeparator)

	lenThousandsSeparatorRunes := len(thousandsSeparatorRunes)

	if lenThousandsSeparatorRunes == 0 {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"'thousandsSeparator' converted to a zero length rune array\n"+
			"Input parameter thousandsSeparator = '%s'\n", thousandsSeparator)
	}

	numStrIntDto, err := new(decimalIntUtil030).getNumStrIntDtoFromNumStr(integerNumStr, thousandsSeparator)

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"Error returned from decimalIntUtil030.getNumStrIntDtoFromNumStr(integerNumStr)\n"+
			"integerNumStr = %s"+
			"Error: %v", integerNumStr, err.Error())
	}

	tempDestDecInt := new(DecimalInt).NewDecimalInt()

	var ok bool

	intStrAbsValue, err := numStrIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"Error returned from numStrIntDto.GetIntNumStrAbsValue()\n"+
			"integerNumStr = %s\n"+
			"Error: %v\n", integerNumStr, err.Error())
	}

	tempDestDecInt.absValIntegerElement, ok = big.NewInt(0).SetString(intStrAbsValue, 10)

	if !ok {
		return fmt.Errorf("decimalIntUtil080.setDecIntElementAsInteger()\n"+
			"Error returned from big.NewInt(0).SetString(absValNumStr, 10)\n"+
			"intStrAbsValue = %s\n"+
			"'ok' = %v", intStrAbsValue, ok)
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

	if !numSignType.IsValidNoError() {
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

func (dIntU080 *decimalIntUtil080) setDecIntFloatPointValue(decInt *DecimalInt,
	integerNumStr string,
	fractionNumStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	if dIntU080 == nil {
		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Pointer receiver is 'nil'\n")
	}

	if decInt == nil {
		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Input parameter decInt (*DecimalInt) is a nil pointer\n")
	}

	if len(integerNumStr) == 0 {

		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Input parameter integerNumStr is empty\n")
	}

	if len(fractionNumStr) == 0 {
		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Input parameter fractionNumStr is empty\n")
	}

	if len(thousandsSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Input parameter thousandsSeparator is empty\n")
	}

	if len(decimalSeparator) == 0 {
		return errors.New("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Input parameter decimalSeparator is empty\n")
	}

	numStrIntDto, err := new(decimalIntUtil030).getNumStrIntDtoFromNumStr(integerNumStr, thousandsSeparator)

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntFloatPointValue()\n"+
			"Error returned from decimalIntUtil030.getNumStrIntDtoFromNumStr(integerNumStr)\n"+
			"integerNumStr = %s"+
			"Error: %v", integerNumStr, err.Error())
	}

	numStrFracDto, err := new(decimalIntUtil030).getNumStrFracDtoFromNumStr(fractionNumStr, decimalSeparator)

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntFloatPointValue()\n" +
			"Error returned from (decimalIntUtil030).getNumStrFracDtoFromNumStr(fractionNumStr, decimalSeparator)\n")
	}

	tempDestDecInt := new(DecimalInt).NewDecimalInt()

	intStrAbsValue, err := numStrIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntFloatPointValue()\n"+
			"Error returned from numStrIntDto.GetIntNumStrAbsValue()\n"+
			"integerNumStr = %s\n"+
			"Error = %v\n", integerNumStr, err.Error())
	}

	fracStrAbsValue, err := numStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		return fmt.Errorf("decimalIntUtil080.setDecIntFloatPointValue()\n"+
			"Error returned from numStrFracDto.GetIntNumStrAbsValue()\n"+
			"fractionNumStr = %s\n"+
			"Error = %v\n", fractionNumStr, err.Error())
	}

	var ok bool

	tempDestDecInt.absValIntegerElement, ok = big.NewInt(0).SetString(intStrAbsValue, 10)

	if !ok {
		return fmt.Errorf("numStrIntDtoUitl080.setDecIntFloatPointValue()\n"+
			"Error returned from big.NewInt(0).SetString(intStrAbsValue, 10)\n"+
			"intStrAbsValue = %s\n"+
			"ok = %v", intStrAbsValue, ok)
	}

	tempDestDecInt.intElementIsPopulated = true

	tempDestDecInt.absValFractionElement, ok = big.NewInt(0).SetString(fracStrAbsValue, 10)

	if !ok {
		return fmt.Errorf("numStrIntDtoUitl080.setDecIntFloatPointValue()\n"+
			"Error returned from big.NewInt(0).SetString(fracStrAbsValue, 10)\n"+
			"fracStrAbsValue = %s\n"+
			"ok = %v", fracStrAbsValue, ok)
	}

	tempDestDecInt.fracElementIsPopulated = true
	tempDestDecInt.valueIsFloat = true

	tempDestDecInt.thousandsSeparator, err = numStrIntDto.GetThousandsSeparatorRunes()

	if err != nil {

		return fmt.Errorf("numStrIntDtoUitl080.setDecIntFloatPointValue()\n"+
			"Error returned from numStrIntDto.GetThousandsSeparatorRunes()\n"+
			"Error = %v", err)

	}

	tempDestDecInt.decimalSeparator, err = numStrFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {

		return fmt.Errorf("numStrIntDtoUitl080.setDecIntFloatPointValue()\n"+
			"Error returned from numStrFracDto.GetFracDecimalSeparatorRunes()\n"+
			"Error = %v", err)
	}

	tempDestDecInt.isValid = true
	tempDestDecInt.isPopulated = true

	integerIsZeroValue, _ := numStrIntDto.GetValueIsZero()

	fractionIsZeroValue, _ := numStrFracDto.GetValueIsZero()

	if integerIsZeroValue && fractionIsZeroValue {
		tempDestDecInt.valueIsZero = true
	} else {
		tempDestDecInt.valueIsZero = false
	}

	tempDestDecInt.valueIsPlusOne, _ = numStrIntDto.GetValueIsPlusOne()

	if tempDestDecInt.valueIsPlusOne && fractionIsZeroValue {

		tempDestDecInt.valueIsPlusOne = true
	} else {
		tempDestDecInt.valueIsPlusOne = false
	}

	tempDestDecInt.valueIsMinusOne, _ = numStrIntDto.GetValueIsMinusOne()

	if tempDestDecInt.valueIsMinusOne && fractionIsZeroValue {
		tempDestDecInt.valueIsMinusOne = true
	} else {
		tempDestDecInt.valueIsMinusOne = false
	}

	tempDestDecInt.hasLeadingMinusSign, _ = numStrIntDto.GetHasLeadingMinusSign()
	tempDestDecInt.hasLeadingPlusSign, _ = numStrIntDto.GetHasLeadingPlusSign()
	tempDestDecInt.hasLeadingParenSign, _ = numStrIntDto.GetHasLeadingParenSign()

	tempDestDecInt.hasTrailingParenSign, _ = numStrFracDto.GetHasTrailingParenSign()

	if tempDestDecInt.hasLeadingParenSign && tempDestDecInt.hasTrailingParenSign {

		tempDestDecInt.hasLeadingTrailingParenSign = true

	} else {

		tempDestDecInt.hasLeadingTrailingParenSign = false
	}

	numSignType, _ := numStrIntDto.GetNumericSignType()

	if !numSignType.IsValidNoError() {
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

	return nil
}
