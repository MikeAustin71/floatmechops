package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

type NumStrIntDto struct {
	mu                      sync.Mutex
	isValid                 bool
	numType                 *NumericValueType
	numericSign             *NumericSignType
	numIntegerDigits        uint
	intDigitsAbsValueRunes  []rune
	thousandsSeparatorRunes []rune
	valueIsZero             bool
	valueIsPlusOne          bool
	valueIsMinusOne         bool
	hasLeadingMinusSign     bool
	hasLeadingParenSign     bool
	hasTrailingParenSign    bool
	hasLeadingPlusSign      bool
}

func (nsIntDto *NumStrIntDto) Clone() *NumStrIntDto {

	if nsIntDto == nil {
		return new(NumStrIntDto).NewNumStrIntDto()
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	nsIntDto.isValid, _ = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	newNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	newNumStrIntDto.isValid = nsIntDto.isValid

	if nsIntDto.numType == nil {
		nsIntDto.numType = new(NumericValueType)
		nsIntDto.numType.SetInvalid()
	}

	newNumStrIntDto.numType = nsIntDto.numType.Clone()

	if nsIntDto.numericSign == nil {
		newNumStrIntDto.numericSign = new(NumericSignType)
		newNumStrIntDto.numericSign.SetInvalid()
	}

	newNumStrIntDto.numericSign = nsIntDto.numericSign.Clone()

	newNumStrIntDto.numIntegerDigits = nsIntDto.numIntegerDigits

	if nsIntDto.intDigitsAbsValueRunes == nil {
		nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	}

	newNumStrIntDto.numIntegerDigits = uint(len(nsIntDto.intDigitsAbsValueRunes))

	for i, char := range nsIntDto.intDigitsAbsValueRunes {

		newNumStrIntDto.intDigitsAbsValueRunes[i] = char
	}

	if nsIntDto.thousandsSeparatorRunes == nil {
		nsIntDto.thousandsSeparatorRunes = make([]rune, 0)
	}

	lenThousandsSeparator := len(nsIntDto.thousandsSeparatorRunes)

	newNumStrIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSeparator)

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		newNumStrIntDto.thousandsSeparatorRunes[i] = char
	}

	newNumStrIntDto.valueIsZero = nsIntDto.valueIsZero
	newNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne
	newNumStrIntDto.valueIsMinusOne = nsIntDto.valueIsMinusOne
	newNumStrIntDto.hasLeadingMinusSign = nsIntDto.hasLeadingMinusSign
	newNumStrIntDto.hasLeadingParenSign = nsIntDto.hasLeadingParenSign
	newNumStrIntDto.hasTrailingParenSign = nsIntDto.hasTrailingParenSign
	newNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne

	return newNumStrIntDto
}

func (nsIntDto *NumStrIntDto) CopyOut(destinationNumStrIntDto *NumStrIntDto) error {

	if nsIntDto == nil {
		return errors.New("NumStrIntDto.CopyOut has nil pointer receiver\n")
	}

	if destinationNumStrIntDto == nil {
		return errors.New("input parameter 'destinationNumStrIntDto' is a nil pointer\n")
	}

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Host NumStrIntDto object is invalid.\n"+
			"Error: %v", err2)

		return err
	}

	destinationNumStrIntDto.isValid = nsIntDto.isValid

	destinationNumStrIntDto.numType = nsIntDto.numType.Clone()

	destinationNumStrIntDto.numericSign = nsIntDto.numericSign.Clone()

	destinationNumStrIntDto.numIntegerDigits = nsIntDto.numIntegerDigits

	if nsIntDto.intDigitsAbsValueRunes == nil {
		nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	}

	destinationNumStrIntDto.numIntegerDigits = uint(len(nsIntDto.intDigitsAbsValueRunes))

	for i, char := range nsIntDto.intDigitsAbsValueRunes {

		destinationNumStrIntDto.intDigitsAbsValueRunes[i] = char
	}

	if nsIntDto.thousandsSeparatorRunes == nil {
		nsIntDto.thousandsSeparatorRunes = make([]rune, 0)
	}

	lenThousandsSeparator := len(nsIntDto.thousandsSeparatorRunes)

	destinationNumStrIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSeparator)

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		destinationNumStrIntDto.thousandsSeparatorRunes[i] = char
	}

	destinationNumStrIntDto.valueIsZero = nsIntDto.valueIsZero
	destinationNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne
	destinationNumStrIntDto.valueIsMinusOne = nsIntDto.valueIsMinusOne
	destinationNumStrIntDto.hasLeadingMinusSign = nsIntDto.hasLeadingMinusSign
	destinationNumStrIntDto.hasLeadingParenSign = nsIntDto.hasLeadingParenSign
	destinationNumStrIntDto.hasTrailingParenSign = nsIntDto.hasTrailingParenSign
	destinationNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne

	return nil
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

	return string(nsIntDto.intDigitsAbsValueRunes), nil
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

	runes := make([]rune, len(nsIntDto.thousandsSeparatorRunes))

	for i, char := range nsIntDto.intDigitsAbsValueRunes {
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

func (nsIntDto *NumStrIntDto) GetNumericSignType() (*NumericSignType, error) {

	if nsIntDto == nil {

		return new(NumericSignType), errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err, err2 error

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return new(NumericSignType), err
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

	signedNumStr := string(nsIntDto.intDigitsAbsValueRunes)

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

	return string(nsIntDto.thousandsSeparatorRunes), nil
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

	runes := make([]rune, len(nsIntDto.thousandsSeparatorRunes))

	for i, char := range nsIntDto.thousandsSeparatorRunes {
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

	newNumStrIntDto.isValid = false
	newNumStrIntDto.valueIsZero = false
	newNumStrIntDto.valueIsPlusOne = false
	newNumStrIntDto.valueIsMinusOne = false
	newNumStrIntDto.numType = new(NumericValueType)
	newNumStrIntDto.numType.SetInvalid()
	newNumStrIntDto.numericSign = new(NumericSignType)
	newNumStrIntDto.numericSign.SetInvalid()
	newNumStrIntDto.hasLeadingMinusSign = false
	newNumStrIntDto.hasLeadingParenSign = false
	newNumStrIntDto.hasTrailingParenSign = false
	newNumStrIntDto.hasLeadingPlusSign = false
	newNumStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	newNumStrIntDto.numIntegerDigits = 0
	newNumStrIntDto.thousandsSeparatorRunes = make([]rune, 0)

	return newNumStrIntDto
}

func (nsIntDto *NumStrIntDto) SetInvalid() error {

	if nsIntDto == nil {
		return errors.New("nil NumStrIntDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	return new(numStrIntDtoUtil030).setInvalid(nsIntDto)
}

func (nsIntDto *NumStrIntDto) SetPureIntDigits(pureIntDigitsStr string) error {

	if nsIntDto == nil {
		return errors.New("NumStrIntDto.SetPureIntDigits() pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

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
				!nsIntDto.hasLeadingMinusSign &&
				!nsIntDto.hasLeadingParenSign &&
				!nsIntDto.hasTrailingParenSign &&
				!nsIntDto.hasLeadingPlusSign {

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

	_ = new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	return err
}
