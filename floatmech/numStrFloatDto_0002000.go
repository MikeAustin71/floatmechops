package floatmech

import (
	"errors"
	"fmt"
	"strings"
)

type numStrFloatUtil020 struct{}

func (nsfU20 *numStrFloatUtil020) normalizeRawNumStrWithReqFracDigits(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) (normalizedNumStr string, numSign *NumericSignType, err error) {

	if nsfU20 == nil {
		return "", new(NumericSignType), errors.New("nil numStrFloatUtil020")
	}

	numSign = new(NumericSignType)

	if len(rawNumStr) == 0 {
		return "", numSign, errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'rawNumStr' is empty.\n")
	}

	if len(decimalSeparatorStr) == 0 {
		return "", numSign, errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'decimalSeparator' is empty.\n")
	}

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes == 0 {
		return "", numSign, errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'decimalSeparator' is empty.\n")
	}

	if lenDecSepRunes > 5 {
		return "", numSign, fmt.Errorf("normalizeRawNumStr()\n"+
			"Decimal Separator is invalid.\n"+
			"Length of 'decimalSeparator' is greater than '5'.\n"+
			"'decimalSeparator' = %s", string(decSepRunes))
	}

	numStrElements := strings.Split(rawNumStr, string(decSepRunes))

	if numStrElements == nil {
		return "", numSign, fmt.Errorf("normalizeRawNumStr()\n"+
			"Input parameter 'rawNumStr' is invalid.\n"+
			"'rawNumStr'= %s\n", rawNumStr)
	}

	if len(numStrElements) != 2 {
		return "", numSign, fmt.Errorf("normalizeRawNumStr()\n"+
			"Input parameter 'rawNumStr' is invalid.\n"+
			"'rawNumStr'= %s\n", rawNumStr)
	}

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err = numStrIntDto.SetPureIntDigits(numStrElements[0])

	if err != nil {
		return "", numSign, fmt.Errorf("NumStrIntDto.SetPureIntDigits(numStrElements[0]) returned error\n"+
			"Error: %v\n", err.Error())
	}

	intNumStrAbsValue, err := numStrIntDto.GetIntNumStrAbsValue()

	if err != nil {
		return "", numSign, fmt.Errorf("NumStrIntDto.GetIntNumStrAbsValue() returned error\n"+
			"Error: %v\n", err.Error())
	}

	numStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err = numStrFracDto.SetPureFracDigits(numStrElements[1])

	if err != nil {
		return "", numSign, fmt.Errorf("NumStrFracDto.SetPureFracDigits(numStrElements[1]) returned error\n"+
			"Error: %v\n", err.Error())
	}

	fracNumStrAbsValue, err := numStrFracDto.GetFracNumStrAbsValue()

	if err != nil {
		return "", numSign, fmt.Errorf("NumStrFracDto.GetFracNumStrAbsValue() returned error\n"+
			"Error: %v\n", err.Error())
	}

	lenFracNumStrAbsValue := len(fracNumStrAbsValue)

	if uint(lenFracNumStrAbsValue) < requiredFracDigits {

		deltaAddZeros := requiredFracDigits - uint(lenFracNumStrAbsValue)

		deltaZeroStr := strings.Repeat("0", int(deltaAddZeros))

		fracNumStrAbsValue += deltaZeroStr
	}

	if numStrIntDto.hasLeadingMinusSign {
		numSign.SetNegative()
	} else if numStrIntDto.hasLeadingParenSign && numStrFracDto.hasTrailingParenSign {
		numSign.SetNegative()
	} else {
		numSign.SetPositive()
	}

	return intNumStrAbsValue + string(decSepRunes) + fracNumStrAbsValue, numSign, nil
}
