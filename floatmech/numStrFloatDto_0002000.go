package floatmech

import (
	"errors"
	"fmt"
	"strings"
)

type numStrFloatUtil020 struct{}

func (nsfU20 *numStrFloatUtil020) normalizeRawNumStr(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) (normalizedNumStr string, err error) {

	if nsfU20 == nil {
		return "", errors.New("nil numStrFloatUtil020")
	}

	if len(rawNumStr) == 0 {
		return "", errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'rawNumStr' is empty.\n")
	}

	if len(decimalSeparatorStr) == 0 {
		return "", errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'decimalSeparator' is empty.\n")
	}

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes == 0 {
		return "", errors.New("normalizeRawNumStr()\n" +
			"Input parameter 'decimalSeparator' is empty.\n")
	}

	if lenDecSepRunes > 5 {
		return "", fmt.Errorf("normalizeRawNumStr()\n"+
			"Decimal Separator is invalid.\n"+
			"Length of 'decimalSeparator' is greater than '5'.\n"+
			"'decimalSeparator' = %s", string(decSepRunes))
	}

	numStrElements := strings.Split(rawNumStr, string(decSepRunes))

	if numStrElements == nil {
		return "", fmt.Errorf("normalizeRawNumStr()\n"+
			"Input parameter 'rawNumStr' is invalid.\n"+
			"'rawNumStr'= %s\n", rawNumStr)
	}

	if len(numStrElements) != 2 {
		return "", fmt.Errorf("normalizeRawNumStr()\n"+
			"Input parameter 'rawNumStr' is invalid.\n"+
			"'rawNumStr'= %s\n", rawNumStr)
	}

	rawIntRunes := []rune(numStrElements[0])

	normalizedIntRunes := make([]rune, 0)

	firstLeadingLeftParenFound := false
	numValidIntFound := 0
	leadingMinusSignFound := false

	for _, char := range rawIntRunes {

		if char >= '1' && char <= '9' {

			numValidIntFound++

			normalizedIntRunes = append(normalizedIntRunes, char)
		}

		if char == '0' && firstLeadingLeftParenFound {
			normalizedIntRunes = append(normalizedIntRunes, char)
		}

		if char == '(' && numValidIntFound == 0 && !leadingMinusSignFound && !firstLeadingLeftParenFound {

			firstLeadingLeftParenFound = true

			normalizedIntRunes = append(normalizedIntRunes, char)
		}

		if char == '-' && numValidIntFound == 0 && !leadingMinusSignFound {

			leadingMinusSignFound = true

			normalizedIntRunes = append(normalizedIntRunes, char)
		}
	}

	lenNormalizedIntRunes := len(normalizedIntRunes)

	if lenNormalizedIntRunes == 0 {
		normalizedIntRunes = append(normalizedIntRunes, '0')
	}

	if len(numStrElements[1]) == 0 {

		if requiredFracDigits == 0 {

			numStrElements[1] = "0"

		} else {

			numStrElements[1] = strings.Repeat("0", int(requiredFracDigits))
		}

	}

	rawFracRunes := []rune(numStrElements[1])

	lenRawFracRunes := len(rawFracRunes)

	if lenRawFracRunes == 0 {
		return "", fmt.Errorf("normalizeRawNumStr()\n"+
			"raw Fractional String runes are invalid.\n"+
			"'rawFracNumStr'= %s\n", string(rawFracRunes))
	}

	normalizedFracRunes := make([]rune, 0)

	numOfFracIntsFound := 0
	firstTrailingRightParenFound := false

	for _, char := range rawFracRunes {

		if char >= '0' && char <= '9' {

			if firstTrailingRightParenFound {
				return "", fmt.Errorf("normalizeRawNumStr()\n"+
					"raw Fractional String string is invalid.\n"+
					"'rawNumStr'= %s\n", rawNumStr)
			}

			numOfFracIntsFound++

			normalizedFracRunes = append(normalizedFracRunes, char)
		}

		if char == ')' {

			if numOfFracIntsFound > 0 && firstLeadingLeftParenFound && !leadingMinusSignFound {
				firstTrailingRightParenFound = true
			}
		}
	}

	lenNormalizedFracRunes := len(normalizedFracRunes)

	if lenNormalizedFracRunes == 0 {

		normalizedFracRunes = append(normalizedFracRunes, '0')

		lenNormalizedFracRunes = len(normalizedFracRunes)
	}

	if uint(lenNormalizedFracRunes) < requiredFracDigits {

		deltaFracDigits := requiredFracDigits - uint(lenNormalizedFracRunes)

		for range deltaFracDigits {

			normalizedFracRunes = append(normalizedFracRunes, '0')

		}

		lenNormalizedFracRunes = len(normalizedFracRunes)
	}

	if firstTrailingRightParenFound {

		normalizedFracRunes = append(normalizedFracRunes, ')')

		lenNormalizedFracRunes = len(normalizedFracRunes)
	}

	numStrFloatStrRunes := make([]rune, 0)

	numStrFloatStrRunes = append(numStrFloatStrRunes, normalizedIntRunes...)

	numStrFloatStrRunes = append(numStrFloatStrRunes, decSepRunes...)

	numStrFloatStrRunes = append(numStrFloatStrRunes, normalizedFracRunes...)

	return string(numStrFloatStrRunes), nil
}
