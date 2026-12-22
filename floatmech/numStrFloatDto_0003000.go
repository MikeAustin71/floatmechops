package floatmech

import (
	"errors"
	"fmt"
	"strings"
)

type numStrFloatUtil030 struct{}

func (nsfU30 *numStrFloatUtil030) setNumStrFloat(nsFloat *NumStrFloatDto, baseStr string, decimalSeparatorStr string) error {

	if nsfU30 == nil {
		return errors.New("nil numStrFloatUtil030")
	}

	if nsFloat == nil {
		return fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n" +
			"Input parameter 'nsFloat' is nil\n")
	}

	if len(baseStr) == 0 {
		return errors.New("numStrFloatUtil030.setNumStrFloat()\n" +
			"Input parameter 'baseStr' is empty\n")
	}

	if len(decimalSeparatorStr) == 0 {
		return errors.New("numStrFloatUtil030.setNumStrFloat()\n" +
			"Input parameter 'decimalSeparatorStr' is empty\n")
	}

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes == 0 {
		return errors.New("error: Input parameter decimalSeparatorStr is an empty string")
	}

	if lenDecSepRunes > 5 {
		return fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: Decimal Separator Runes is too long.\n"+
			"Maximum Decimal Separator Runes length is 5\n"+
			"Input Decimal Separator Runes length is %d\n", lenDecSepRunes)
	}

	strComponents := strings.Split(baseStr, decimalSeparatorStr)

	if len(strComponents) != 2 {
		return fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: 'baseStr' is invalid\n"+
			"'baseStr': %s\n", baseStr)
	}

	nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()

	nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalidNumericValueType()
	nsFloat.numericSign.SetInvalidNumericSign()
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false

	var err, err2 error

	err2 = nsFloat.intElement.SetPureIntDigits(strComponents[0])

	if err2 != nil {
		err = fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: 'base integer string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'intElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.intElement.IsValidOnError()

	if err2 != nil {

		err = fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: 'Integer Element' of 'baseStr' is invalid\n"+
			"Error %v", err2)

		return err
	}

	err2 = nsFloat.fracElement.SetPureFracDigits(strComponents[1], ".")

	if err2 != nil {

		err = fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: 'base frac string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.fracElement.IsValidOnError()

	if err2 != nil {
		err = fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"error: 'Fraction part of floating point number string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		goto errExit
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.intElement.hasLeadingMinusSign || (nsFloat.intElement.hasLeadingParenSign &&
		nsFloat.fracElement.hasTrailingParenSign) {
		nsFloat.numericSign.SetNegativeSign()
	} else {
		nsFloat.numericSign.SetPositiveSign()
	}

	err2 = nsFloat.fracElement.SetDecimalSeparatorRunes(decSepRunes)

	if err2 != nil {
		err = fmt.Errorf("numStrFloatUtil030.setNumStrFloat()\n"+
			"Error returned by nsFloat.fracElement.SetDecimalSeparatorRunes()\n"+
			"Error: %v", err2.Error())

		goto errExit
	}

	if nsFloat.intElement.valueIsZero && nsFloat.fracElement.valueIsZero {
		nsFloat.valueIsZero = true
	} else {
		nsFloat.valueIsZero = false
	}

	if nsFloat.intElement.valueIsPlusOne && nsFloat.fracElement.valueIsZero {

		if nsFloat.numericSign.IsNegative() {
			nsFloat.valueIsMinusOne = true
			nsFloat.valueIsPlusOne = false
		} else {
			nsFloat.valueIsMinusOne = false
			nsFloat.valueIsPlusOne = true
		}

	}

	if nsFloat.intElement.hasLeadingMinusSign {
		nsFloat.hasLeadingMinusSign = true
	} else {
		nsFloat.hasLeadingMinusSign = false
	}

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	} else {
		nsFloat.hasLeadingAndTrailingParenSigns = false
	}

	return nil

errExit:

	nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()

	nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalidNumericValueType()
	nsFloat.numericSign.SetInvalidNumericSign()
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false

	return err
}
