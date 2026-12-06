package floatmech

import (
	"errors"
)

type numStrFloatUtil050 struct{}

func (nsfU50 *numStrFloatUtil050) normalizeIntDigitStr(rawIntDigitStr string) (normalizedIntDigitDto *NumStrIntDto, err error) {

	if nsfU50 == nil {
		return &NumStrIntDto{}, errors.New("nil NumStrFloatDto")
	}

	rawIntRunes := []rune(rawIntDigitStr)

	if len(rawIntRunes) == 0 {
		return &NumStrIntDto{}, errors.New("input parameter 'rawIntDigitStr' is empty string")
	}

	normalizedIntDigitDto = new(NumStrIntDto).NewNumStrIntDto()

	numOfNonZeroIntDigitsFound := 0

	for _, char := range rawIntRunes {

		if char >= '1' && char <= '9' {

			normalizedIntDigitDto.intDigitsAbsValueRunes =
				append(normalizedIntDigitDto.intDigitsAbsValueRunes, char)

			numOfNonZeroIntDigitsFound++

			continue
		}

		// Do Not Allow Leading Zeros
		if char == '0' && numOfNonZeroIntDigitsFound > 0 {

			normalizedIntDigitDto.intDigitsAbsValueRunes =
				append(normalizedIntDigitDto.intDigitsAbsValueRunes, char)

			continue
		}

		if char == '-' &&
			numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingMinusSign = true

			continue
		}

		if char == '+' &&
			numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingPlusSign = true
			continue
		}

		if char == '(' && numOfNonZeroIntDigitsFound == 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasLeadingParenSign = true

			continue
		}

		if char == ')' && numOfNonZeroIntDigitsFound > 0 &&
			!normalizedIntDigitDto.hasLeadingMinusSign &&
			!normalizedIntDigitDto.hasLeadingParenSign &&
			!normalizedIntDigitDto.hasTrailingParenSign &&
			!normalizedIntDigitDto.hasLeadingPlusSign {

			normalizedIntDigitDto.hasTrailingParenSign = true
		}

	}

	lenNormalizedIntRunes := len(normalizedIntDigitDto.intDigitsAbsValueRunes)

	if lenNormalizedIntRunes == 0 {
		normalizedIntDigitDto.intDigitsAbsValueRunes =
			append(normalizedIntDigitDto.intDigitsAbsValueRunes, '0')
	}

	_, err = normalizedIntDigitDto.IsValid()

	return normalizedIntDigitDto, err
}
