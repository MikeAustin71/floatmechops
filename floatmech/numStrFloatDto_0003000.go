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
		return errors.New("error: baseStr is an empty string")
	}

	strComponents := strings.Split(baseStr, decimalSeparatorStr)

	if len(strComponents) != 2 {
		return fmt.Errorf("error: 'baseStr' is invalid\n"+
			"'baseStr': %s\n", baseStr)
	}

	nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalid()
	nsFloat.numericSign.SetInvalid()
	nsFloat.thousandsSeparator = make([]rune, 0)
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false
	nsFloat.decimalSeparator = make([]rune, 0)

	var err, err2 error

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes == 0 {
		err = errors.New("error: Input parameter decimalSeparatorStr is an empty string")

		return err
	}

	if lenDecSepRunes > 5 {
		return fmt.Errorf("error: decimalSeparatorStr is too long. Length is %d, must be 5 or less", lenDecSepRunes)
	}

	nsFloat.decimalSeparator = make([]rune, lenDecSepRunes)

	err2 = nsFloat.intElement.SetPureIntDigits(strComponents[0])

	if err2 != nil {
		err = fmt.Errorf("error: 'base integer string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'intElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.intElement.IsValid()

	if err2 != nil {

		err = fmt.Errorf("error: 'Integer Element' of 'baseStr' is invalid\n"+
			"Error %v", err2)

		return err
	}

	err2 = nsFloat.fracElement.SetPureFracDigits(strComponents[1])

	if err2 != nil {

		err = fmt.Errorf("error: 'base frac string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.fracElement.IsValid()

	if err2 != nil {
		err = fmt.Errorf("error: 'Fraction part of floating point number string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		goto errExit
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.intElement.hasLeadingMinusSign || (nsFloat.intElement.hasLeadingParenSign &&
		nsFloat.fracElement.hasTrailingRightParenSign) {
		nsFloat.numericSign.SetNegative()
	} else {
		nsFloat.numericSign.SetPositive()
	}

	nsFloat.decimalSeparator = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {

		nsFloat.decimalSeparator[i] = decSepRunes[i]
	}

	if nsFloat.intElement.valueIsZero && nsFloat.fracElement.valueIsZero {
		nsFloat.valueIsZero = true
	} else {
		nsFloat.valueIsZero = false
	}

	if nsFloat.intElement.valueIsOne && nsFloat.fracElement.valueIsZero {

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

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingRightParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	} else {
		nsFloat.hasLeadingAndTrailingParenSigns = false
	}

	for i := range lenDecSepRunes {
		nsFloat.decimalSeparator[i] = decSepRunes[i]
	}

	return nil

errExit:

	nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalid()
	nsFloat.numericSign.SetInvalid()
	nsFloat.thousandsSeparator = make([]rune, 0)
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false
	nsFloat.decimalSeparator = make([]rune, 0)

	return err
}
