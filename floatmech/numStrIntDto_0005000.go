package floatmech

import (
	"errors"
	"fmt"
)

type numStrIntDtoUtil050 struct{}

func (nsiUtil50 *numStrIntDtoUtil050) setPureIntDigits(
	nsIntDto *NumStrIntDto, pureIntDigitsStr string) error {

	if nsiUtil50 == nil {
		return errors.New("numStrIntDtoUtil050.setPureIntDigits() pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errors.New("numStrIntDto.setPureIntDigits()\n'" +
			"Input parameter 'nsIntDto *NumStrIntDto' is a nil pointer")
	}

	if len(pureIntDigitsStr) == 0 {
		return errors.New("numStrIntDto.setPureIntDigits()\n'" +
			"Input parameter 'pureIntDigitsStr' is an empty string")

	}

	var err, err2 error

	err2 = new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	if err2 != nil {
		err = fmt.Errorf("NumStrIntDto.SetPureIntDigits()\n"+
			"Error returned by IsValid.\n"+
			"Error: %v", err2)

		return err
	}

	numOfNonZeroDigits := 0

	inputRunes := []rune(pureIntDigitsStr)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errors.New("error: NumStrFloatDto object is invalid. 'pureIntDigitsStr' is an empty string")
	}

	for _, char := range inputRunes {

		if char == '0' {

			if numOfNonZeroDigits > 0 {

				nsIntDto.intDigitsAbsValueRunes = append(nsIntDto.intDigitsAbsValueRunes, char)

			}

			continue
		}

		if char >= '1' && char <= '9' {

			nsIntDto.intDigitsAbsValueRunes =
				append(nsIntDto.intDigitsAbsValueRunes, char)

			numOfNonZeroDigits++

			nsIntDto.hasTrailingParenSign = false

			continue

		}

		if char == '+' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingPlusSign = true
			}

			continue
		}

		if char == '-' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingMinusSign = true
			}

			continue
		}

		if char == '(' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

				nsIntDto.hasLeadingParenSign = true
			}

			continue
		}

		if char == ')' {

			if numOfNonZeroDigits == 0 &&
				!nsIntDto.hasTrailingParenSign {

				nsIntDto.hasTrailingParenSign = true
			}
		}
	} // End of 'for' loop

	if len(nsIntDto.intDigitsAbsValueRunes) == 0 {

		nsIntDto.numericSign.SetPositive()

		nsIntDto.intDigitsAbsValueRunes = append(nsIntDto.intDigitsAbsValueRunes, '0')
	}

	nsIntDto.numIntegerDigits = uint(len(nsIntDto.intDigitsAbsValueRunes))

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		goto errExit
	}

	return nil

errExit:

	err2 = new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	return errors.Join(err, err2)
}
