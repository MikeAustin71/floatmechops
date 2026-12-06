package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

type IntStrElementFloatDto struct {
	mu                   sync.Mutex
	isValid              bool
	numIntegerDigits     uint
	intDigitsAbsValue    []rune
	valueIsZero          bool
	valueIsOne           bool
	hasLeadingMinusSign  bool
	hasLeadingParenSign  bool
	hasTrailingParenSign bool
}

func (iseFloat *IntStrElementFloatDto) Clone() *IntStrElementFloatDto {

	if iseFloat == nil {
		return new(IntStrElementFloatDto).NewIntStrElementFloatDto()
	}

	newIntStrDto := new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	if iseFloat.intDigitsAbsValue == nil {
		iseFloat.intDigitsAbsValue = make([]rune, 0)
	}

	lenRuneArray := len(iseFloat.intDigitsAbsValue)

	newIntStrDto.intDigitsAbsValue = make([]rune, lenRuneArray)

	for i := range iseFloat.intDigitsAbsValue {

		newIntStrDto.intDigitsAbsValue[i] = iseFloat.intDigitsAbsValue[i]
	}

	newIntStrDto.isValid = iseFloat.isValid
	newIntStrDto.numIntegerDigits = iseFloat.numIntegerDigits
	newIntStrDto.valueIsZero = iseFloat.valueIsZero
	newIntStrDto.valueIsOne = iseFloat.valueIsOne
	newIntStrDto.hasLeadingMinusSign = iseFloat.hasLeadingMinusSign
	newIntStrDto.hasLeadingParenSign = iseFloat.hasLeadingParenSign
	newIntStrDto.hasTrailingParenSign = iseFloat.hasTrailingParenSign

	return newIntStrDto
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingMinusSign() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return false, err
	}

	return iseFloat.hasLeadingMinusSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingParenSign() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return false, err
	}

	return iseFloat.hasLeadingParenSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetHasTrailingParenSign() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return false, err
	}

	return iseFloat.hasTrailingParenSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetNumIntegerDigits() (uint, error) {

	if iseFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return 0, err
	}

	return iseFloat.numIntegerDigits, nil
}

func (iseFloat *IntStrElementFloatDto) GetIntDigitsAbsValueRunes() ([]rune, error) {

	if iseFloat == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return make([]rune, 0), err
	}

	lenRunes := len(iseFloat.intDigitsAbsValue)

	outDigitRunes := make([]rune, lenRunes)

	for i, v := range iseFloat.intDigitsAbsValue {
		outDigitRunes[i] = v
	}

	return outDigitRunes, nil
}

func (iseFloat *IntStrElementFloatDto) GetIntDigitsAbsValueStr() (string, error) {

	if iseFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return "", err
	}

	return string(iseFloat.intDigitsAbsValue), nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsOne() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	isValid, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if !isValid || err != nil {
		return false, err
	}

	return iseFloat.valueIsOne, nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsZero() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	isValid, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if !isValid || err != nil {
		return false, err
	}

	return iseFloat.valueIsZero, nil
}

func (iseFloat *IntStrElementFloatDto) IsValid() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	return new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)
}

func (iseFloat *IntStrElementFloatDto) NewIntStrElementFloatDto() *IntStrElementFloatDto {

	newIntStrElementFloatDto := new(IntStrElementFloatDto)

	newIntStrElementFloatDto.intDigitsAbsValue = make([]rune, 0)

	return newIntStrElementFloatDto
}

// SetPureIntDigits receives a string of integer digits and proceeds to store
// validated numeric digits as data element in the IntStrElementFloatDto structure.
func (iseFloat *IntStrElementFloatDto) SetPureIntDigits(pureIntDigitsStr string) error {

	if iseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	inputRunes := []rune(pureIntDigitsStr)
	lenPureIntDigitsStr := len(inputRunes)

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsOne = false
	iseFloat.valueIsZero = true

	iseFloat.intDigitsAbsValue = make([]rune, 0)

	if lenPureIntDigitsStr == 0 {

		return errors.New("error: Input parameter 'pureIntDigits' is empty an empty string")

	}

	isFirstNonZeroDigit := false

	var err, err2 error

	for _, char := range inputRunes {

		if char == '-' {

			if !isFirstNonZeroDigit && iseFloat.hasLeadingParenSign == false {

				iseFloat.hasLeadingMinusSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid minus sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

				goto errExit
			}
		}

		if char == '(' {

			if !isFirstNonZeroDigit && iseFloat.hasLeadingMinusSign == false {

				iseFloat.hasLeadingParenSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid parenthesis sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))
				goto errExit
			}
		}

		if char == '0' {

			if isFirstNonZeroDigit == true {
				iseFloat.intDigitsAbsValue = append(iseFloat.intDigitsAbsValue, char)
				continue
			}

			// We have no integer digits and no zeros
			if len(iseFloat.intDigitsAbsValue) == 0 {

				iseFloat.intDigitsAbsValue = append(iseFloat.intDigitsAbsValue, char)
			}

			continue

		}

		if char >= '1' && char <= '9' {

			isFirstNonZeroDigit = true

			iseFloat.intDigitsAbsValue = append(iseFloat.intDigitsAbsValue, char)

			continue

		}

		err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' is invalid\n"+
			"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

		goto errExit
	}

	iseFloat.numIntegerDigits = uint(len(iseFloat.intDigitsAbsValue))

	if iseFloat.numIntegerDigits == 1 && iseFloat.intDigitsAbsValue[0] == '1' {
		iseFloat.valueIsOne = true
		iseFloat.valueIsZero = false
	}

	if iseFloat.numIntegerDigits == 1 && iseFloat.intDigitsAbsValue[0] == '0' {
		iseFloat.valueIsOne = false
		iseFloat.valueIsZero = true
	}

	iseFloat.isValid, err2 = new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err2 != nil {
		err = fmt.Errorf("error returned from IsValid check!\n"+
			"Error: '%v'\n", err2)

		goto errExit
	}

	return nil

errExit:

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.intDigitsAbsValue = make([]rune, 0)
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsOne = false
	iseFloat.valueIsZero = true

	return err
}
