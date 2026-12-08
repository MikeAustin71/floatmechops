package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

type NumStrFracDto struct {
	mu                      sync.Mutex
	isValid                 bool
	numType                 *NumericValueType
	numericSign             *NumericSignType
	numFractionalDigits     uint
	fracDigitsAbsValueRunes []rune
	decimalSeparatorRunes   []rune
	valueIsZero             bool
	valueIsPlusOne          bool
	valueIsMinusOne         bool
	hasLeadingMinusSign     bool
	hasLeadingParenSign     bool
	hasTrailingParenSign    bool
	hasLeadingPlusSign      bool
}

func (nsFracDto *NumStrFracDto) Clone() *NumStrFracDto {

	newNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	if nsFracDto == nil {
		return newNumStrFracDto
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	nsFracDto.isValid, _ = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if !nsFracDto.isValid {
		return newNumStrFracDto
	}

	newNumStrFracDto.isValid = nsFracDto.isValid
	newNumStrFracDto.numType = nsFracDto.numType.Clone()
	newNumStrFracDto.numericSign = nsFracDto.numericSign.Clone()

	if nsFracDto.fracDigitsAbsValueRunes == nil {
		newNumStrFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
	}

	lenFracDigits := len(nsFracDto.fracDigitsAbsValueRunes)

	newNumStrFracDto.numFractionalDigits = uint(lenFracDigits)

	newNumStrFracDto.fracDigitsAbsValueRunes = make([]rune, lenFracDigits)

	for i, char := range nsFracDto.fracDigitsAbsValueRunes {
		newNumStrFracDto.fracDigitsAbsValueRunes[i] = char
	}

	newNumStrFracDto.valueIsZero = nsFracDto.valueIsZero
	newNumStrFracDto.valueIsPlusOne = nsFracDto.valueIsPlusOne
	newNumStrFracDto.valueIsMinusOne = nsFracDto.valueIsMinusOne
	newNumStrFracDto.hasLeadingMinusSign = nsFracDto.hasLeadingMinusSign
	newNumStrFracDto.hasLeadingParenSign = nsFracDto.hasLeadingParenSign
	newNumStrFracDto.hasTrailingParenSign = nsFracDto.hasTrailingParenSign
	newNumStrFracDto.hasLeadingPlusSign = nsFracDto.hasLeadingPlusSign

	return newNumStrFracDto
}

func (nsFracDto *NumStrFracDto) CopyIn(sourceNumFracDto *NumStrFracDto) error {

	if nsFracDto == nil {
		return errors.New("NumStrFracDto.CopyIn()\n" +
			"Pointer receiver is 'nil'\n")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if sourceNumFracDto == nil {
		return errors.New("NumStrFracDto.CopyIn()\n" +
			"Input parameter 'sourceNumFracDto' is a nil pointer.\n")
	}

	var err error

	// Check Source is Valid
	sourceNumFracDto.mu.Lock()

	defer sourceNumFracDto.mu.Unlock()

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(sourceNumFracDto)

	if err != nil {

		return fmt.Errorf("NumStrFracDto.CopyIn()\n"+
			"Source NumStrFracDto is invalid.\n"+
			"Error: %s.\n", err.Error())
	}

	err = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	if err != nil {

		return fmt.Errorf("NumStrFracDto.CopyIn()\n"+
			"Host 'setInvalid' operation failed.\n"+
			"Error: %s.\n", err.Error())
	}

	sourceNumFracDto.mu.Lock()

	sourceFracDigitsLen := len(sourceNumFracDto.fracDigitsAbsValueRunes)

	nsFracDto.isValid = sourceNumFracDto.isValid
	nsFracDto.numType = sourceNumFracDto.numType.Clone()
	nsFracDto.numericSign = sourceNumFracDto.numericSign.Clone()
	nsFracDto.fracDigitsAbsValueRunes = make([]rune, sourceFracDigitsLen)
	nsFracDto.numFractionalDigits = 0

	for i, char := range sourceNumFracDto.fracDigitsAbsValueRunes {
		nsFracDto.fracDigitsAbsValueRunes[i] = char
		nsFracDto.numFractionalDigits++
	}

	nsFracDto.valueIsZero = sourceNumFracDto.valueIsZero
	nsFracDto.valueIsPlusOne = sourceNumFracDto.valueIsPlusOne
	nsFracDto.valueIsMinusOne = sourceNumFracDto.valueIsMinusOne
	nsFracDto.hasLeadingMinusSign = sourceNumFracDto.hasLeadingMinusSign
	nsFracDto.hasLeadingParenSign = sourceNumFracDto.hasLeadingParenSign
	nsFracDto.hasTrailingParenSign = sourceNumFracDto.hasTrailingParenSign
	nsFracDto.hasLeadingPlusSign = sourceNumFracDto.hasLeadingPlusSign

	sourceNumFracDto.mu.Unlock()

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {

		return fmt.Errorf("NumStrFracDto.CopyIn()\n"+
			"After Copy In operation, Host NumStrFracDto is invalid."+
			"Error: %s.\n", err.Error())
	}

	return nil
}

func (nsFracDto *NumStrFracDto) CopyOut(destinationNumStrFracDto *NumStrFracDto) error {

	if nsFracDto == nil {
		return errors.New("NumStrFracDto.CopyOut has nil pointer receiver\n")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if destinationNumStrFracDto == nil {
		return errors.New("NumStrFracDto.CopyOut\n" +
			"input parameter 'destinationNumStrFracDto' is nil pointer\n")
	}

	var err error

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return fmt.Errorf("NumStrFracDto.CopyOut\n"+
			"Error returned from numStrFracDtoUtil020.isValidNumStrFracDto()"+
			"Error: %s.\n", err.Error())
	}

	lenFracDigits := len(nsFracDto.fracDigitsAbsValueRunes)

	destinationNumStrFracDto.mu.Lock()

	defer destinationNumStrFracDto.mu.Unlock()

	err = new(numStrFracDtoUtil030).setInvalid(destinationNumStrFracDto)

	if err != nil {

		return fmt.Errorf("NumStrFracDto.CopyIn()\n"+
			"'destinationNumStrFracDto' Set Invalid operation failed.\n"+
			"Error: %s.\n", err.Error())
	}

	destinationNumStrFracDto.numType = nsFracDto.numType.Clone()
	destinationNumStrFracDto.numericSign = nsFracDto.numericSign.Clone()
	destinationNumStrFracDto.numFractionalDigits = uint(lenFracDigits)
	destinationNumStrFracDto.fracDigitsAbsValueRunes = make([]rune, lenFracDigits)

	for i, char := range nsFracDto.fracDigitsAbsValueRunes {
		destinationNumStrFracDto.fracDigitsAbsValueRunes[i] = char
	}

	destinationNumStrFracDto.valueIsZero = nsFracDto.valueIsZero
	destinationNumStrFracDto.valueIsPlusOne = nsFracDto.valueIsPlusOne
	destinationNumStrFracDto.valueIsMinusOne = nsFracDto.valueIsMinusOne
	destinationNumStrFracDto.hasLeadingMinusSign = nsFracDto.hasLeadingMinusSign
	destinationNumStrFracDto.hasLeadingParenSign = nsFracDto.hasLeadingParenSign
	destinationNumStrFracDto.hasTrailingParenSign = nsFracDto.hasTrailingParenSign
	destinationNumStrFracDto.hasLeadingPlusSign = nsFracDto.hasLeadingPlusSign

	return nil
}

func (nsFracDto *NumStrFracDto) ExtendFracDigitsWithZero(deltaZerosToAdd uint) error {

	if nsFracDto == nil {

		return errors.New("NumStrFracDto.ExtendFracDigitsWithZero()\n" +
			"pointer receiver is nil. \n")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if deltaZerosToAdd == 0 {
		return nil
	}

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("NumStrFracDto.ExtendFracDigitsWithZero()\n"+
			"NumStrFracDto object is invalid.\n"+
			"Error: %v", err2)

		return err
	}

	lenDeltaZerosToAdd := int(deltaZerosToAdd)

	deltaZeroRunes := make([]rune, lenDeltaZerosToAdd)

	for i := range lenDeltaZerosToAdd {
		deltaZeroRunes[i] = '0'
	}

	nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, deltaZeroRunes...)

	nsFracDto.numFractionalDigits = uint(len(nsFracDto.fracDigitsAbsValueRunes))

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("NumStrFracDto.ExtendFracDigitsWithZero()\n"+
			"After adding zero's to its fractional digits, NumStrFracDto is invalid.\n"+
			"Error: %v", err2)

		return err
	}

	return nil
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

	return string(nsFracDto.fracDigitsAbsValueRunes), nil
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

	runes := make([]rune, len(nsFracDto.fracDigitsAbsValueRunes))

	for i, char := range nsFracDto.fracDigitsAbsValueRunes {
		runes[i] = char
	}

	return runes, nil
}

func (nsFracDto *NumStrFracDto) GetNumberOfFracDigits() (uint, error) {

	if nsFracDto == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return 0, err
	}

	return uint(len(string(nsFracDto.fracDigitsAbsValueRunes))), nil
}

func (nsFracDto *NumStrFracDto) GetNumericSignType() (*NumericSignType, error) {

	invalidNumSignType := new(NumericSignType)

	invalidNumSignType.SetInvalid()

	if nsFracDto == nil {
		return invalidNumSignType, errors.New("nil NumStrFloatDto")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err, err2 error

	nsFracDto.isValid, err2 = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err2 != nil {

		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)

		return invalidNumSignType, err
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

func (nsFracDto *NumStrFracDto) SetDecimalSeparatorStr(decimalSeparatorStr string) error {

	if nsFracDto == nil {
		return errors.New("NumStrFracDto.SetDecimalSeparatorStr()\n" +
			"SetDecimalSeparatorStr() has nil pointer receiver")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if len(decimalSeparatorStr) == 0 {
		return errors.New("NumStrFracDto.SetDecimalSeparatorStr()\n +" +
			"Input parameter 'decimalSeparatorStr' has an empty string")
	}

	return new(numStrFracDtoUtil040).setDecimalSeparatorRunes(nsFracDto, []rune(decimalSeparatorStr))
}

func (nsFracDto *NumStrFracDto) SetDecimalSeparatorRunes(decimalSeparatorRunes []rune) error {

	if nsFracDto == nil {
		return errors.New("NumStrFracDto.SetDecimalSeparatorRunes()\n" +
			"SetDecimalSeparatorRunes() has nil pointer receiver")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	return new(numStrFracDtoUtil040).setDecimalSeparatorRunes(nsFracDto, decimalSeparatorRunes)
}

func (nsFracDto *NumStrFracDto) SetInvalid() error {

	if nsFracDto == nil {

		return errors.New("NumStrFracDto.SetInvalid()\n +" +
			"SetInvalid() has nil pointer receiver")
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

			nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, char)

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

	if len(nsFracDto.fracDigitsAbsValueRunes) == 0 {
		nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, '0')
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
