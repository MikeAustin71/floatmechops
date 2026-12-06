package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

// FracStrElementFloatDto encapsulates the fractional digits component
//
//	of a floating point number string value.
type FracStrElementFloatDto struct {
	mu                        sync.Mutex
	isValid                   bool
	numFractionalDigits       uint
	fracDigitsAbsValue        []rune
	valueIsZero               bool
	hasTrailingRightParenSign bool
}

// Clone returns a deep copy of the FracStrElementFloatDto object. The copy
// allocates a new fractional digits rune slice and copies each rune so that
// the clone and the original do not share underlying array memory. It also
// copies the scalar state fields. A nil receiver yields a new, empty DTO.
//
// Input Parameters
// ----------------
//
// fseFloat *FracStrElementFloatDto
// 'fseFloat' is the receiver object whose state is copied. A nil pointer is
// accepted and results in a new, empty DTO being returned.
//
// Return Parameters
// -----------------
//
// *FracStrElementFloatDto
// Returns a deep copy of the receiver, or a new empty DTO when the receiver is nil.
func (fseFloat *FracStrElementFloatDto) Clone() *FracStrElementFloatDto {

	newFracStrDto := new(FracStrElementFloatDto).NewFracStrElementFloatDto()

	if fseFloat == nil {
		return newFracStrDto
	}

	if fseFloat.fracDigitsAbsValue == nil {
		fseFloat.fracDigitsAbsValue = make([]rune, 0)
	}

	lenRuneArray := len(fseFloat.fracDigitsAbsValue)

	newFracStrDto.fracDigitsAbsValue = make([]rune, lenRuneArray)

	for i := range lenRuneArray {

		newFracStrDto.fracDigitsAbsValue[i] = fseFloat.fracDigitsAbsValue[i]

	}

	newFracStrDto.isValid = fseFloat.isValid

	newFracStrDto.numFractionalDigits = uint(lenRuneArray)

	newFracStrDto.valueIsZero = fseFloat.valueIsZero

	newFracStrDto.hasTrailingRightParenSign = fseFloat.hasTrailingRightParenSign

	return newFracStrDto
}

func (fseFloat *FracStrElementFloatDto) ExtendFracDigitsWithZero(deltaExtension uint) error {

	if fseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	intDeltaExtension := int(deltaExtension)

	newRunes := make([]rune, intDeltaExtension)

	for i := range intDeltaExtension {
		newRunes[i] = '0'
	}

	if fseFloat.fracDigitsAbsValue == nil || len(fseFloat.fracDigitsAbsValue) == 0 {

		fseFloat.fracDigitsAbsValue = newRunes

		return nil
	}

	fseFloat.fracDigitsAbsValue = append(fseFloat.fracDigitsAbsValue, newRunes...)

	return nil
}

func (fseFloat *FracStrElementFloatDto) GetHasTrailingParenSignFlag() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return false, err
	}

	return fseFloat.hasTrailingRightParenSign, nil
}

func (fseFloat *FracStrElementFloatDto) GetNumberOfFracDigits() (uint, error) {

	if fseFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return 0, err
	}

	return fseFloat.numFractionalDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetFracDigitsAbsValueRunes() ([]rune, error) {

	if fseFloat == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return make([]rune, 0), err
	}

	outDigits := make([]rune, len(fseFloat.fracDigitsAbsValue))

	for i, v := range fseFloat.fracDigitsAbsValue {
		outDigits[i] = v
	}

	return outDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetFracDigitsAbsValueStr() (string, error) {

	if fseFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return "", err
	}

	return string(fseFloat.fracDigitsAbsValue), nil
}

func (fseFloat *FracStrElementFloatDto) GetValueIsZeroFlag() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	var err error

	fseFloat.isValid, err = new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	return fseFloat.valueIsZero, err
}

func (fseFloat *FracStrElementFloatDto) IsValid() (bool, error) {

	if fseFloat == nil {

		return false, errors.New("nil FracStrElementFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	return new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)
}

func (fseFloat *FracStrElementFloatDto) NewFracStrElementFloatDto() *FracStrElementFloatDto {

	fracStr := new(FracStrElementFloatDto)

	fracStr.fracDigitsAbsValue = make([]rune, 0)

	return fracStr
}

func (fseFloat *FracStrElementFloatDto) SetPureFracDigits(pureFracDigits string) error {

	if fseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingRightParenSign = false

	var err, err2 error
	var lastIdx int

	runes := []rune(pureFracDigits)
	lenRunes := len(runes)

	fseFloat.fracDigitsAbsValue = make([]rune, 0)

	if pureFracDigits == "" {

		err = errors.New("pureFracDigits is an empty string")

		goto errExit
	}

	if lenRunes == 0 {
		return errors.New("error: pureFracDigits is an empty string")
	}

	lastIdx = lenRunes - 1

	for idx, char := range runes {

		if char == '0' {
			fseFloat.fracDigitsAbsValue = append(fseFloat.fracDigitsAbsValue, char)
			continue
		}

		if char >= '1' && char <= '9' {
			fseFloat.valueIsZero = false
			fseFloat.fracDigitsAbsValue = append(fseFloat.fracDigitsAbsValue, char)
			continue
		}

		if idx == lastIdx {
			if char == ')' {
				fseFloat.hasTrailingRightParenSign = true
				continue
			}
		}

		err = errors.New(fmt.Sprintf("PureFracDigits contains invalid character %s\n"+
			"pureFracDigits= %s\n", string(char), pureFracDigits))

		goto errExit
	}

	fseFloat.numFractionalDigits = uint(len(fseFloat.fracDigitsAbsValue))

	fseFloat.isValid, err2 = new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err2 != nil {

		err = fmt.Errorf("Error Returned from FracStrElementFloatDto validation\n"+
			"Error= %v\n", err2)

		goto errExit
	}

	return err

errExit:

	fseFloat.fracDigitsAbsValue = make([]rune, 0)
	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingRightParenSign = false

	return err
}
