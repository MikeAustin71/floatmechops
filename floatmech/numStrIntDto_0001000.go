package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

type NumStrIntDto struct {
	mu                   sync.Mutex
	isValid              bool
	numType              NumericValueType
	numericSign          NumericSignType
	intDigitsAbsValue    []rune
	thousandsSeparator   []rune
	valueIsZero          bool
	valueIsPlusOne       bool
	valueIsMinusOne      bool
	hasLeadingMinusSign  bool
	hasLeadingParenSign  bool
	hasTrailingParenSign bool
	hasLeadingPlusSign   bool
}

func (nsIntDto *NumStrIntDto) GetHasLeadingMinusSign() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.hasLeadingMinusSign, nil
}

func (nsIntDto *NumStrIntDto) GetHasLeadingPlusSign() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}
	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.hasLeadingPlusSign, nil
}

func (nsIntDto *NumStrIntDto) GetHasLeadingParenSign() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.hasLeadingParenSign, nil
}

func (nsIntDto *NumStrIntDto) GetHasLeadingTrailingParenSigns() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	if nsIntDto.hasLeadingParenSign && nsIntDto.hasTrailingParenSign {
		return true, nil
	}

	return false, nil
}

func (nsIntDto *NumStrIntDto) GetHasTrailingParenSign() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.hasTrailingParenSign, nil
}

func (nsIntDto *NumStrIntDto) GetIntNumStrAbsValue() (string, error) {

	if nsIntDto == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return "", err
	}

	return string(nsIntDto.intDigitsAbsValue), nil
}

func (nsIntDto *NumStrIntDto) GetIntNumRunesAbsValue() ([]rune, error) {

	if nsIntDto == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return make([]rune, 0), err
	}

	runes := make([]rune, len(nsIntDto.thousandsSeparator))

	for i, char := range nsIntDto.intDigitsAbsValue {
		runes[i] = char
	}

	return runes, nil
}

func (nsIntDto *NumStrIntDto) GetIsNegativeValue() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	if nsIntDto.numericSign.IsNegative() {

		return true, nil

	}

	return false, nil
}

func (nsIntDto *NumStrIntDto) GetIsPositiveValue() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	if nsIntDto.numericSign.IsPositive() {

		return true, nil

	}

	return false, nil
}

func (nsIntDto *NumStrIntDto) GetNumericSignType() (NumericSignType, error) {

	if nsIntDto == nil {
		return InvalidSign, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return InvalidSign, err
	}

	return nsIntDto.numericSign, nil
}

func (nsIntDto *NumStrIntDto) GetSignedNumStr() (string, error) {

	if nsIntDto == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return "", err
	}

	signedNumStr := string(nsIntDto.intDigitsAbsValue)

	if nsIntDto.numericSign.IsNegative() {
		signedNumStr = "-" + signedNumStr
	}

	return signedNumStr, nil
}

func (nsIntDto *NumStrIntDto) GetThousandsSeparatorStr() (string, error) {

	if nsIntDto == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return "", err
	}

	return string(nsIntDto.thousandsSeparator), nil
}

func (nsIntDto *NumStrIntDto) GetThousandsSeparatorRunes() ([]rune, error) {

	if nsIntDto == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return make([]rune, 0), err
	}

	runes := make([]rune, len(nsIntDto.thousandsSeparator))

	for i, char := range nsIntDto.thousandsSeparator {
		runes[i] = char
	}

	return runes, nil
}

func (nsIntDto *NumStrIntDto) GetValueIsMinusOne() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.valueIsMinusOne, nil
}

func (nsIntDto *NumStrIntDto) GetValueIsPlusOne() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.valueIsPlusOne, nil
}

func (nsIntDto *NumStrIntDto) GetValueIsZero() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.valueIsZero, nil
}

func (nsIntDto *NumStrIntDto) IsValid() (bool, error) {

	if nsIntDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsIntDto.isValid, nil
}

func (nsIntDto *NumStrIntDto) NewNumStrIntDto() *NumStrIntDto {

	newNumStrIntDto := new(NumStrIntDto)

	newNumStrIntDto.intDigitsAbsValue = make([]rune, 0)

	return newNumStrIntDto
}

func (nsIntDto *NumStrIntDto) SetPureIntDigits(pureIntDigitsStr string) error {

	if nsIntDto == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType.SetInteger()
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValue = make([]rune, 0)

	var err, err2 error

	isFirstNonZeroDigit := false

	inputRunes := []rune(pureIntDigitsStr)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errors.New("error: NumStrFloatDto object is invalid. 'pureIntDigitsStr' is an empty string")
	}

	for _, char := range inputRunes {

		if char == '+' {

			if !isFirstNonZeroDigit {

				nsIntDto.hasLeadingPlusSign = true
				nsIntDto.numericSign.SetPositive()

				continue
			}

			err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid plus ('+') sign."+
				"Leading Plus Signs MUST be in the first number string position.\n"+
				"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

			goto errExit
		}

		if char == '-' {

			if !isFirstNonZeroDigit && nsIntDto.hasLeadingParenSign == false {

				nsIntDto.hasLeadingMinusSign = true

				nsIntDto.numericSign.SetNegative()

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid minus sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

				goto errExit
			}
		}

		if char == '(' {

			if !isFirstNonZeroDigit && !nsIntDto.hasLeadingMinusSign {

				nsIntDto.hasLeadingParenSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid parenthesis sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))
				goto errExit
			}
		}

		if char == ')' {

			if isFirstNonZeroDigit && nsIntDto.hasLeadingParenSign == true {
				nsIntDto.hasTrailingParenSign = true
				nsIntDto.numericSign.SetNegative()
			}

		}

		if char == '0' {

			if isFirstNonZeroDigit == true {
				nsIntDto.intDigitsAbsValue = append(nsIntDto.intDigitsAbsValue, char)
			}

			continue
		}

		if char >= '1' && char <= '9' {

			if nsIntDto.hasTrailingParenSign {
				err = fmt.Errorf("Error: Input parameter 'pureIntDigits' contains an invalid closing parenthesis.\n"+
					"Closing parenthesis MUST follow all numeric digits\n"+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr)

				goto errExit
			}

			isFirstNonZeroDigit = true

			nsIntDto.intDigitsAbsValue = append(nsIntDto.intDigitsAbsValue, char)

			continue

		}

		err = fmt.Errorf("error: Input parameter 'pureIntDigits' is invalid\n"+
			"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr)

		goto errExit
	}

	if len(nsIntDto.intDigitsAbsValue) == 0 {
		nsIntDto.numericSign.SetPositive()
		nsIntDto.intDigitsAbsValue = append(nsIntDto.intDigitsAbsValue, '0')
	}

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {
		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)
		goto errExit
	}

	if !nsIntDto.numericSign.IsNegative() {
		nsIntDto.numericSign.SetPositive()
	}

	return nil

errExit:

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType.SetInvalid()
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValue = make([]rune, 0)

	return err
}
