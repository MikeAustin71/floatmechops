package floatmech

import (
	"errors"
	"fmt"
)

type numStrFloatUtil020 struct{}

func (nsfU20 *numStrFloatUtil020) normalizeRawNumStrWithReqFracDigits(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) (normalizedNumStr string, numSign *NumericSignType, err error) {

	if nsfU20 == nil {
		return "",
			new(NumericSignType),
			errors.New("numStrFloatUtil020.normalizeRawNumStrWithReqFracDigits()\n" +
				"normalizeRawNumStrWithReqFracDigits() has nil pointer receiver\n")
	}

	if len(rawNumStr) == 0 {
		return "",
			new(NumericSignType),
			errors.New("numStrFloatUtil020.normalizeRawNumStrWithReqFracDigits()\n" +
				"Input parameter 'rawNumStr' is an empty string\n")

	}

	if len(decimalSeparatorStr) == 0 {
		return "",
			new(NumericSignType),
			errors.New("numStrFloatUtil020.normalizeRawNumStrWithReqFracDigits()\n" +
				"Input parameter 'decimalSeparatorStr' is an empty string\n")

	}

	numStrFloat := new(NumStrFloatDto).NewNumStrFloatDto()

	err = new(numStrFloatUtil030).setNumStrFloat(numStrFloat, rawNumStr, decimalSeparatorStr)

	if err != nil {

		return "",
			new(NumericSignType),
			fmt.Errorf("numStrFloatUtil020.normalizeRawNumStrWithReqFracDigits()\n"+
				"numStrFloatUtil030.setNumStrFloat() failed.\n"+
				"Error: %v\n", err)

	}

	normalizedNumStr, err = numStrFloat.GetAbsValFloatNumStr()

	if err != nil {

		return "",
			new(NumericSignType),
			fmt.Errorf("numStrFloatUtil020.normalizeRawNumStrWithReqFracDigits()\n"+
				"numStrFloatUtil030.setNumStrFloat() failed.\n"+
				"Error: %v\n", err)

	}

	numSign = numStrFloat.numericSign.Clone()

	return normalizedNumStr, numSign, nil
}
