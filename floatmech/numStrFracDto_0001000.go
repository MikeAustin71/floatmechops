package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

type NumStrFracDto struct {
	mu                   sync.Mutex
	isValid              bool
	numType              NumericValueType
	numericSign          NumericSignType
	numFractionalDigits  uint
	fracDigitsAbsValue   []rune
	thousandsSeparator   []rune
	valueIsZero          bool
	valueIsPlusOne       bool
	valueIsMinusOne      bool
	hasLeadingMinusSign  bool
	hasLeadingParenSign  bool
	hasTrailingParenSign bool
	hasLeadingPlusSign   bool
}

func (nsFracDto *NumStrFracDto) GetHasLeadingMinusSign() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.hasLeadingMinusSign, nil
}

func (nsFracDto *NumStrFracDto) GetHasLeadingPlusSign() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}
	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.hasLeadingPlusSign, nil
}

func (nsFracDto *NumStrFracDto) GetHasLeadingParenSign() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.hasLeadingParenSign, nil
}

func (nsFracDto *NumStrFracDto) GetHasLeadingTrailingParenSigns() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	if nsFracDto.hasLeadingParenSign && nsFracDto.hasTrailingParenSign {
		return true, nil
	}

	return false, nil
}

func (nsFracDto *NumStrFracDto) GetHasTrailingParenSign() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.hasTrailingParenSign, nil
}

func (nsFracDto *NumStrFracDto) GetFracNumStrAbsValue() (string, error) {

	if nsFracDto == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return "", err
	}

	return string(nsFracDto.fracDigitsAbsValue), nil
}

func (nsFracDto *NumStrFracDto) GetFracNumRunesAbsValue() ([]rune, error) {

	if nsFracDto == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return make([]rune, 0), err
	}

	runes := make([]rune, len(nsFracDto.thousandsSeparator))

	for i, char := range nsFracDto.fracDigitsAbsValue {
		runes[i] = char
	}

	return runes, nil
}

func (nsFracDto *NumStrFracDto) GetNumericSignType() (NumericSignType, error) {

	if nsFracDto == nil {
		return InvalidSign, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return InvalidSign, err
	}

	return nsFracDto.numericSign, nil
}

func (nsFracDto *NumStrFracDto) GetValueIsOne() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("NumStrFracDto pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	if nsFracDto.valueIsPlusOne || nsFracDto.valueIsMinusOne {
		return true, nil
	}

	return false, nil
}

func (nsFracDto *NumStrFracDto) GetValueIsZero() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("NumStrFracDto pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.valueIsZero, nil
}

func (nsFracDto *NumStrFracDto) IsValid() (bool, error) {

	if nsFracDto == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return false, err
	}

	return nsFracDto.isValid, nil
}

func (nsFracDto *NumStrFracDto) NewNumStrFracDto() *NumStrFracDto {

	newNumStrFracDto := new(NumStrFracDto)

	_ = new(numStrFracDtoUtil030).setInvalid(newNumStrFracDto)

	return newNumStrFracDto
}

func (nsFracDto *NumStrFracDto) SetInvalid() error {

	if nsFracDto == nil {
		return errors.New("nil NumStrFracDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	return new(numStrFracDtoUtil030).setInvalid(nsFracDto)
}

func (nsFracDto *NumStrFracDto) SetPureFracDigits(pureFracDigitsStr string) error {

	if nsFracDto == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	// Set all internal data elements to 'invalid'
	err2 = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	if err2 != nil {
		err = fmt.Errorf("Error returned by setInvalid().\n"+
			"Error: %v", err2)
		return err
	}

	numIntDigitsFound := 0

	inputRunes := []rune(pureFracDigitsStr)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errors.New("error: Input parameter 'pureFracDigitsStr' is an empty string")
	}

	for _, char := range inputRunes {

		if char >= '0' && char <= '9' {

			nsFracDto.fracDigitsAbsValue = append(nsFracDto.fracDigitsAbsValue, char)

			numIntDigitsFound++

			nsFracDto.hasTrailingParenSign = false

			continue
		}

		if char == '+' {

			if numIntDigitsFound == 0 &&
				!nsFracDto.hasLeadingPlusSign &&
				!nsFracDto.hasLeadingMinusSign &&
				!nsFracDto.hasLeadingParenSign &&
				!nsFracDto.hasTrailingParenSign {

				nsFracDto.hasLeadingPlusSign = true
			}

			continue
		}

		if char == '-' {

			if numIntDigitsFound == 0 &&
				!nsFracDto.hasLeadingPlusSign &&
				!nsFracDto.hasLeadingMinusSign &&
				!nsFracDto.hasLeadingParenSign &&
				!nsFracDto.hasTrailingParenSign {

				nsFracDto.hasLeadingMinusSign = true
			}

			continue
		}

		if char == '(' {

			if numIntDigitsFound == 0 &&
				!nsFracDto.hasLeadingPlusSign &&
				!nsFracDto.hasLeadingMinusSign &&
				!nsFracDto.hasLeadingParenSign &&
				!nsFracDto.hasTrailingParenSign {

				nsFracDto.hasLeadingParenSign = true

			}

			continue
		}

		if char == ')' {

			if numIntDigitsFound > 0 &&
				!nsFracDto.hasLeadingPlusSign &&
				!nsFracDto.hasLeadingMinusSign &&
				!nsFracDto.hasLeadingParenSign &&
				!nsFracDto.hasTrailingParenSign {

				nsFracDto.hasTrailingParenSign = true

			}
		}

	} // End of 'for' loop

	if len(nsFracDto.fracDigitsAbsValue) == 0 {
		nsFracDto.fracDigitsAbsValue = append(nsFracDto.fracDigitsAbsValue, '0')
	}

	_, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {
		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)
		goto errExit
	}

	return nil

errExit:

	_ = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	return err
}
