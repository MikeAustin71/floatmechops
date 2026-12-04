package floatmech

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// FracStrElementFloatDto encapsulates the fractional digits component
//
//	of a floating point number string value.
type FracStrElementFloatDto struct {
	mu                   sync.Mutex
	isValid              bool
	numFractionalDigits  uint
	fracDigitsAbsValue   []rune
	valueIsZero          bool
	hasTrailingParenSign bool
}

// Clone returns an independent deep copy of the receiver, allocating a
// new fractional digit slice so the clone shares no backing array with
// the original. It exists so callers can snapshot the fractional
// digits component without risk of later mutation affecting the copy.
// A nil receiver returns a freshly initialized, empty instance.
//
// Input Parameters
// ----------------
//
// none
//
// Return Parameters
// -----------------
//
// *FracStrElementFloatDto
// Returns a deep copy of the receiver, or a freshly initialized
// instance when the receiver is nil.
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

	newFracStrDto.hasTrailingParenSign = fseFloat.hasTrailingParenSign

	return newFracStrDto
}

// ExtendFracDigitsWithZero appends deltaExtension zero digits to the
// receiver's fractional digits, lengthening the fractional component
// without changing its value. It exists to scale a fractional value by
// powers of ten so digits can be aligned for arithmetic or comparison.
// Requires a non-nil receiver; appends to an empty or nil slice and
// locks the receiver for the duration of the operation.
//
// Input Parameters
// ----------------
//
// deltaExtension uint
// The number of zero digits to append to the fractional digits.
//
// Return Parameters
// -----------------
//
// error
// Returns nil on success, or an error when the receiver is nil.
func (fseFloat *FracStrElementFloatDto) ExtendFracDigitsWithZero(deltaExtension uint) error {

	if fseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	if fseFloat.fracDigitsAbsValue == nil {
		fseFloat.fracDigitsAbsValue = make([]rune, 0)
	}

	zeroExtensionStr := strings.Repeat("0", int(deltaExtension))

	zeroExtensionRunes := []rune(zeroExtensionStr)

	fseFloat.fracDigitsAbsValue = append(fseFloat.fracDigitsAbsValue, zeroExtensionRunes...)

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	return err
}

// GetHasTrailingParenSignFlag reports whether the fractional digits
// component ends with a trailing parenthesis sign, the accounting
// convention used to denote a negative value. It exists so callers can
// detect the sign convention carried by the fractional element.
// Requires a non-nil, valid receiver; locks the receiver while reading.
//
// Input Parameters
// ----------------
//
// none
//
// Return Parameters
// -----------------
//
// bool
// True when the fractional digits carry a trailing parenthesis sign.
//
// error
// Returns an error when the receiver is nil or invalid, else nil.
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

	return fseFloat.hasTrailingParenSign, nil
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
	fseFloat.hasTrailingParenSign = false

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
				fseFloat.hasTrailingParenSign = true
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
	fseFloat.hasTrailingParenSign = false

	return err
}
