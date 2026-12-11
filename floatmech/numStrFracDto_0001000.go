package floatmech

import (
	"errors"
	"sync"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type NumStrFracDto struct {
	mu                      sync.Mutex
	isValid                 bool
	isPopulated             bool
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

// Clone returns a newly created *NumStrFracDto object which is
// an exact clone of the host NumStrFracDto object.
//
// The clone's slice member variable 'fracDigitsAbsValueRunes' is
// a deep copy of the host's rune slice, created under the host's
// mutex so concurrent readers and writers of the host never
// observe a partially-copied value.  The returned clone is a
// brand-new object owned exclusively by the caller.
//
// The method is 'nil' receiver tolerant: calling Clone() on a nil
// pointer receiver returns a newly initialized but zero-valued
// NumStrFracDto object instead of panicking.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrFracDto
// Pointer to a newly created NumStrFracDto object containing
// duplicate member variable values to those in the host
// NumStrFracDto object.
func (nsFracDto *NumStrFracDto) Clone() *NumStrFracDto {

	newNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	if nsFracDto == nil {
		return newNumStrFracDto
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, _ := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	nsFracDto.isValid = isValid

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

// CopyIn receives an incoming 'NumStrFracDto' object (sourceNumFracDto)
// and copies that source object's structure member variable values into
// the corresponding member variables of the host, or receiving,
// 'NumStrFracDto' object (nsFracDto).
//
// The method acquires the host mutex for the duration of the copy and
// also locks the source object's mutex while reading its member values,
// so concurrent readers and writers of either object never observe a
// partially-copied state.  The slice member 'fracDigitsAbsValueRunes'
// is deep-copied element-by-element; pointers to pointer members such
// as 'numType' and 'numericSign' are cloned via their respective Clone()
// methods so that the host never shares memory with the source.
//
// The method is safe to call on a zero-valued host.  If the source
// object is invalid, an error is returned and the host is left in an
// undefined state.  Upon successful return, the host has been validated
// and reflects the source's member variable values.
//
// Input Parameters
// ----------------
//
// sourceNumFracDto *NumStrFracDto
// Member variable values from this NumStrFracDto object will be
// copied into the corresponding member variables of the host,
// or receiving, NumStrFracDto object.  This parameter must be
// a non-nil pointer to a valid NumStrFracDto.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer,
// if the source object is invalid, or if the post-copy
// validation of the host fails.
func (nsFracDto *NumStrFracDto) CopyIn(sourceNumFracDto *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"CopyIn()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if sourceNumFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"sourceNumFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'sourceNumFracDto' is a nil pointer")
	}

	var err error

	// Check Source is Valid
	sourceNumFracDto.mu.Lock()

	defer sourceNumFracDto.mu.Unlock()

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(sourceNumFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	err = new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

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

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	return nil
}

// CopyOut copies the host (source) NumStrFracDto object's structure
// member variable values into the corresponding member variables of
// the outgoing 'destinationNumStrFracDto' object.
//
// The method locks the host mutex for the duration of the copy and
// also locks the destination object's mutex while writing its member
// values, so concurrent readers and writers of either object never
// observe a partially-copied state.  The slice member
// 'fracDigitsAbsValueRunes' is deep-copied element-by-element;
// pointer members such as 'numType' and 'numericSign' are cloned via
// their respective Clone() methods so that the destination never
// shares memory with the host.
//
// The method validates the host before copying and returns an error
// if the host is invalid.  On successful return, the destination
// object reflects the host's member variable values.
//
// Input Parameters
// ----------------
//
// destinationNumStrFracDto *NumStrFracDto
// Member variable values from the host (source) NumStrFracDto
// object will be copied into corresponding member variables
// of this destinationNumStrFracDto object.  This parameter
// must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// if the host object is invalid, or if the destination's
// setInvalid operation fails during the copy.
func (nsFracDto *NumStrFracDto) CopyOut(destinationNumStrFracDto *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"CopyOut()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if destinationNumStrFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destinationNumStrFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'destinationNumStrFracDto' is a nil pointer")
	}

	var err error

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	lenFracDigits := len(nsFracDto.fracDigitsAbsValueRunes)

	destinationNumStrFracDto.mu.Lock()

	defer destinationNumStrFracDto.mu.Unlock()

	err = new(numStrFracDtoUtil030).setInvalid(destinationNumStrFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil030",
			"setInvalid()",
			"", "",
			err)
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

// ExtendFracDigitsWithZero appends the specified number of '0'
// (zero) rune characters to the end of the host object's
// 'fracDigitsAbsValueRunes' slice and updates the
// 'numFractionalDigits' member variable accordingly.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.  After the 'append', the
// method re-validates the host object; if validation fails, an
// error is returned and the host is left in an undefined state.
//
// If deltaZerosToAdd is zero, the method is a no-op and returns
// nil without modifying the host.
//
// Input Parameters
// ----------------
//
// deltaZerosToAdd uint
// The number of '0' (zero) rune characters to append to the
// end of the host's 'fracDigitsAbsValueRunes' slice.  A value
// of zero results in no modification of the host object.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid
// before or after the append operation.
func (nsFracDto *NumStrFracDto) ExtendFracDigitsWithZero(deltaZerosToAdd uint) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"ExtendFracDigitsWithZero()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if deltaZerosToAdd == 0 {
		return nil
	}

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	lenDeltaZerosToAdd := int(deltaZerosToAdd)

	deltaZeroRunes := make([]rune, lenDeltaZerosToAdd)

	for i := range lenDeltaZerosToAdd {
		deltaZeroRunes[i] = '0'
	}

	nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, deltaZeroRunes...)

	nsFracDto.numFractionalDigits = uint(len(nsFracDto.fracDigitsAbsValueRunes))

	nsFracDto.isValid, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	return nil
}

// GetHasLeadingMinusSign returns the value of the host object's
// 'hasLeadingMinusSign' member variable, which indicates whether
// the fractional numeric string represented by this object carries
// a leading minus ('-') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the fractional numeric string has a leading
// minus sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetHasLeadingMinusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetHasLeadingMinusSign()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.hasLeadingMinusSign, nil
}

// GetHasLeadingPlusSign returns the value of the host object's
// 'hasLeadingPlusSign' member variable, which indicates whether
// the fractional numeric string represented by this object carries
// a leading plus ('+') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the fractional numeric string has a leading
// plus sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetHasLeadingPlusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetHasLeadingPlusSign()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.hasLeadingPlusSign, nil
}

// GetHasLeadingParenSign returns the value of the host object's
// 'hasLeadingParenSign' member variable, which indicates whether
// the fractional numeric string represented by this object carries
// a leading parenthesis ('(') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the fractional numeric string has a leading
// parenthesis sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetHasLeadingParenSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetHasLeadingParenSign()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.hasLeadingParenSign, nil
}

// GetHasLeadingTrailingParenSigns returns 'true' if the host
// object's fractional numeric string is enclosed by both a
// leading parenthesis ('(') sign and a trailing parenthesis (')')
// sign; otherwise it returns 'false'.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before evaluating the sign flags, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if both the leading and trailing parenthesis
// sign characters are present on the fractional numeric
// string; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetHasLeadingTrailingParenSigns() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetHasLeadingTrailingParenSigns()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	if nsFracDto.hasLeadingParenSign && nsFracDto.hasTrailingParenSign {
		return true, nil
	}

	return false, nil
}

// GetHasTrailingParenSign returns the value of the host object's
// 'hasTrailingParenSign' member variable, which indicates whether
// the fractional numeric string represented by this object carries
// a trailing parenthesis (')') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the fractional numeric string has a trailing
// parenthesis sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetHasTrailingParenSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetHasTrailingParenSign()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.hasTrailingParenSign, nil
}

func (nsFracDto *NumStrFracDto) GetFracDecimalSeparatorRunes() ([]rune, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetFracDecimalSeparatorRunes()")

	runeArray := make([]rune, 0)

	if nsFracDto == nil {
		return runeArray, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	_, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return runeArray, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	lenDecSepRunes := len(nsFracDto.decimalSeparatorRunes)

	runeArray = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {

		runeArray[i] = nsFracDto.decimalSeparatorRunes[i]
	}

	return runeArray, nil
}

func (nsFracDto *NumStrFracDto) GetFracDecimalSeparatorStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetFracDecimalSeparatorRunes()")

	if nsFracDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	_, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	return string(nsFracDto.decimalSeparatorRunes), nil
}

// GetFracNumStrAbsValue returns the absolute value of the host
// object's fractional digits as a Go string.  The returned string
// contains the character sequence stored in the host's
// 'fracDigitsAbsValueRunes' slice, converted via string().
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// string
// Returns the absolute value of the fractional digits as a
// string.  The returned string is a copy and is not aliased
// to the host's internal rune slice.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetFracNumStrAbsValue() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetFracNumStrAbsValue()")

	if nsFracDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	_, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	return string(nsFracDto.fracDigitsAbsValueRunes), nil
}

// GetFracNumRunesAbsValue returns the absolute value of the host
// object's fractional digits as a slice of Go rune characters.  The
// returned slice contains a deep copy of the character sequence
// stored in the host's 'fracDigitsAbsValueRunes' member variable.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// []rune
// Returns a deep copy of the host's fractional digit rune slice.
// The returned slice is not aliased to the host's internal rune
// slice, so mutating it does not affect the host object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetFracNumRunesAbsValue() ([]rune, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetFracNumRunesAbsValue()")

	if nsFracDto == nil {
		return make([]rune, 0), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	runes := make([]rune, len(nsFracDto.fracDigitsAbsValueRunes))

	for i, char := range nsFracDto.fracDigitsAbsValueRunes {
		runes[i] = char
	}

	return runes, nil
}

// GetNumberOfFracDigits returns the count of fractional digit
// characters stored in the host object's
// 'fracDigitsAbsValueRunes' member variable.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// uint
// Returns the number of fractional digit characters held by the
// host object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetNumberOfFracDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetNumberOfFracDigits()")

	if nsFracDto == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err error

	nsFracDto.isValid, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	return nsFracDto.numFractionalDigits, nil
}

// GetNumericSignType returns a pointer to the host object's
// 'numericSign' member variable, which describes the sign of the
// fractional numeric string represented by this object.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned and a newly created invalid
// NumericSignType object is returned in place of the host's sign.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumericSignType// Returns the host object's NumericSignType pointer on success.
// On error, returns a newly created invalid NumericSignType.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetNumericSignType() (*NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetNumericSignType()")

	invalidNumSignType := new(NumericSignType)

	invalidNumSignType.SetInvalid()

	if nsFracDto == nil {
		return invalidNumSignType, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return invalidNumSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.numericSign, nil
}

// GetValueIsOne returns 'true' if the fractional numeric string
// represented by the host object has an absolute value of one
// (i.e., its value is plus one or minus one); otherwise 'false'.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before evaluating the value flags, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the absolute value of the fractional numeric
// string is one; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetValueIsOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetValueIsOne()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	if nsFracDto.valueIsPlusOne || nsFracDto.valueIsMinusOne {
		return true, nil
	}

	return false, nil
}

// GetValueIsZero returns the value of the host object's
// 'valueIsZero' member variable, which indicates whether the
// fractional numeric string represented by this object has a
// value of zero.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the fractional numeric string's value is
// zero; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetValueIsZero() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetValueIsZero()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.valueIsZero, nil
}

// IsValid re-validates the host object and reports whether the
// host NumStrFracDto object is currently in a valid state.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  The host's 'isValid' member variable
// is refreshed as a side effect of this call.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the host object passes validation; otherwise
// 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) IsValid() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"IsValid()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)
	}

	nsFracDto.isValid = isValid

	return nsFracDto.isValid, nil
}

// NewNumStrFracDto creates and returns a pointer to a newly
// allocated NumStrFracDto object whose member variables have been
// initialized to an invalid state.
//
// This method does not read or modify the receiver and is therefore
// safe to call on a nil pointer receiver.  The returned object is
// owned exclusively by the caller.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrFracDto
// Returns a pointer to a newly allocated NumStrFracDto object in
// an invalid state.
func (nsFracDto *NumStrFracDto) NewNumStrFracDto() *NumStrFracDto {

	if nsFracDto == nil {
		return new(NumStrFracDto)
	}

	newNumStrFracDto := new(NumStrFracDto)

	err := new(numStrFracDtoUtil030).setInvalid(newNumStrFracDto)

	if err != nil {
		return new(NumStrFracDto)
	}

	return newNumStrFracDto
}

// SetDecimalSeparatorStr sets the host object's decimal separator
// from the provided string.  The string is converted to a rune
// slice and stored in the host's 'decimalSeparatorRunes' member
// variable.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// Input Parameters
// ----------------
//
// decimalSeparatorStr string
// The decimal separator character sequence to store on the host
// object.  This parameter must be a non-empty string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input string is empty.
func (nsFracDto *NumStrFracDto) SetDecimalSeparatorStr(decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"SetDecimalSeparatorStr()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	if len(decimalSeparatorStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' has an empty string")
	}

	err := new(numStrFracDtoUtil040).setDecimalSeparatorRunes(nsFracDto, []rune(decimalSeparatorStr))

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil040",
			"setDecimalSeparatorRunes()",
			"", "",
			err)
	}

	return nil
}

// SetDecimalSeparatorRunes sets the host object's decimal
// separator from the provided rune slice.  The rune slice is
// stored in the host's 'decimalSeparatorRunes' member variable.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// Input Parameters
// ----------------
//
// decimalSeparatorRunes []rune
// The decimal separator rune characters to store on the host
// object.  This parameter must be a non-empty rune slice.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input rune slice is empty.
func (nsFracDto *NumStrFracDto) SetDecimalSeparatorRunes(decimalSeparatorRunes []rune) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"SetDecimalSeparatorRunes()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	err := new(numStrFracDtoUtil040).setDecimalSeparatorRunes(nsFracDto, decimalSeparatorRunes)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil040",
			"setDecimalSeparatorRunes()",
			"", "",
			err)
	}

	return nil
}

// SetInvalid places the host object into an invalid state by
// resetting its internal member variables, marking the object as
// invalid.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the underlying invalidation
// operation fails.
func (nsFracDto *NumStrFracDto) SetInvalid() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"SetInvalid()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	err := new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

	return nil
}

// SetPureFracDigits resets the host object to an invalid state
// and then parses the provided pure fractional digit string,
// populating the host's 'fracDigitsAbsValueRunes' slice with the
// decimal digit characters found and setting the corresponding
// sign flag member variables.
//
// Leading '+' or '-' signs and a leading '(' sign are recorded in
// the corresponding sign flag member variables; a trailing ')'
// sign is recorded when it follows at least one digit.  If no
// digit characters are found, a single '0' digit is stored so the
// host always holds at least one fractional digit.
//
// The method acquires the host mutex for the duration of the
// operation, re-validates the host after parsing, and leaves the
// host in an invalid state if parsing or validation fails.
//
// Input Parameters
// ----------------
//
// pureFracDigitsStr string
// The fractional digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input string is empty, or if
// post-parse validation of the host fails.
func (nsFracDto *NumStrFracDto) SetPureFracDigits(pureFracDigitsStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"SetPureFracDigits()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	// Set all internal data elements to 'invalid'
	err := new(numStrFracDtoUtil030).setInvalid(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

	numIntDigitsFound := 0

	inputRunes := []rune(pureFracDigitsStr)

	lenInputIntDigitsRune := len(inputRunes)

	if lenInputIntDigitsRune == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"pureFracDigitsStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'pureFracDigitsStr' is an empty string")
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
				!nsFracDto.hasTrailingParenSign {

				nsFracDto.hasTrailingParenSign = true

			}
		}

	} // End of 'for' loop

	if len(nsFracDto.fracDigitsAbsValueRunes) == 0 {
		nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, '0')
	}

	_, err = new(numStrFracDtoUtil020).isValidNumStrFracDto(nsFracDto)

	if err != nil {
		errExit := errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidNumStrFracDto()",
			"", "",
			err)

		errSetInvalid := new(numStrFracDtoUtil030).setInvalid(nsFracDto)

		if errSetInvalid != nil {
			return errors.Join(errExit, errGenericCfg.GetErrorFromFunctionCall(
				"numStrFracDtoUtil030",
				"setInvalid()",
				"", "",
				errSetInvalid))
		}

		return errExit
	}

	return nil
}
