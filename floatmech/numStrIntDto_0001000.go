package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumStrIntDto is designed to parse, extract and store the integer
// numeric digit characters from a number string. These extracted
// integer numeric digit characters are stored internally as a rune
// array of characters.
//
// Other internal member variables track the number sign, zero or
// one values, validity, populated state, and the valid number
// symbols - plus, minus, and leading and trailing parentheses '()',
// if present in the original number string.
//
// NumStrIntDto is configured to operate in one of two modes.
//
// Stand-Alone Mode: NumStrIntDto can receive and process a full
// integer or floating point number strings. In the case of a
// floating point number string, fractional digits are discarded
// and only integer digits are parsed and stored in NumStrIntDto
// internal member variables.
//
// Orchestration Mode: NumStrIntDto is also capable of operating
// in conjunction with other types to separate and extract the
// integer components of floating point number strings. One example
// of this is type [NumStrFloatDto] which includes both type
// NumStrIntDto and [NumStrFracDto] as internal member variables
// coordinated to process entire floating point number strings. In
// this case, NumStrIntDto is responsible for parsing, extracting
// and storing the integer element of the floating point number
// string.
//
// IMPORTANT: Unlike [NumStrFracDto], NumStrIntDto does not allow
// leading zeros. For example, a number string of "0005" will be
// converted to its integer equivalent of "5".
//
// Each NumStrIntDto object is guarded by a sync.Mutex so concurrent
// readers and writers never observe a partially-updated state.
type NumStrIntDto struct {
	mu                      orderedFloatMechMutex
	isValid                 bool
	isPopulated             bool // True when at least one integer digit has been parsed
	numType                 *NumericValueType
	numericSign             *NumericSignType
	numIntegerDigits        uint
	intDigitsAbsValueRunes  []rune
	thousandsSeparatorRunes []rune
	valueIsZero             bool
	valueIsPlusOne          bool
	valueIsMinusOne         bool
	rawNumStrSymbols        *NumStrNumSymbolDto
	validNumStrSymbols      *NumStrNumSymbolDto
}

// CloneNoError returns a newly created *NumStrIntDto object which is
// an exact clone of the host NumStrIntDto object.  The method never
// returns an error; any failure condition is handled silently by
// returning an object placed into an empty and invalid state.
//
// The clone's member variables, including pointer members such as
// 'numType' and 'numericSign', are deep-copied so the returned clone
// never shares memory with the host object.  The host mutex is
// acquired for the duration of the clone operation so concurrent
// readers and writers of the host never observe a partially-copied
// state.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, an empty and invalid NumStrIntDto object is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrIntDto
// Returns a pointer to a newly allocated NumStrIntDto object
// containing duplicate member variable values to those in the
// host NumStrIntDto object.  If the pointer receiver is nil,
// or if the host object fails validation or the deep copy
// fails, an empty and invalid NumStrIntDto object is returned
// in place of the clone.
func (nsIntDto *NumStrIntDto) CloneNoError() *NumStrIntDto {

	invalidNumStrIntDto := new(NumStrIntDto)

	err := new(numStrIntDtoUtil060).setEmptyAndInvalid(invalidNumStrIntDto)

	if err != nil {
		return invalidNumStrIntDto
	}

	if nsIntDto == nil {
		return invalidNumStrIntDto
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	newNumStrIntDto, err := new(numStrIntDtoUtil040).newZeroNumStrIntDto()

	if err != nil {
		return invalidNumStrIntDto
	}

	isValid, err := new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil || !isValid {
		return invalidNumStrIntDto
	}

	err = new(numStrIntDtoUtil030).cloneInto(nsIntDto, newNumStrIntDto)

	if err != nil {
		return invalidNumStrIntDto
	}

	return newNumStrIntDto
}

// CloneOnError returns a newly created *NumStrIntDto object which
// is an exact clone of the host NumStrIntDto object, together with
// an error describing the outcome of the operation.
//
// The clone's member variables, including pointer members such as
// 'numType' and 'numericSign', are deep-copied so the returned
// clone never shares memory with the host object.  The host mutex is
// acquired for the duration of the clone operation so concurrent
// readers and writers of the host never observe a partially-copied
// state.
//
// Unlike CloneNoError(), this method reports failures through the
// returned error value.  An error is returned when the pointer
// receiver is nil, when the host object fails validation, or when
// the deep copy operation fails.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrIntDto
// On success, returns a pointer to a newly allocated
// NumStrIntDto object containing duplicate member variable
// values to those in the host NumStrIntDto object.  On error,
// returns an empty and invalid NumStrIntDto object in place
// of the clone.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid, or
// if the deep copy operation fails.
func (nsIntDto *NumStrIntDto) CloneOnError() (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"CloneOnError()")

	invalidNumStrIntDto := new(NumStrIntDto)

	err := new(numStrIntDtoUtil060).setEmptyAndInvalid(invalidNumStrIntDto)

	if err != nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndInvalid(invalidNumStrIntDto)",
			"",
			"",
			err)
	}

	if nsIntDto == nil {
		return &NumStrIntDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto",
			"",
			"",
			"",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	newNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	isValid, err := new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {

		return newNumStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(nsIntDto)",
			"Host NumStrIntDto object is invalid",
			"",
			err)

	}

	if !isValid {

		return newNumStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto(nsIntDto)",
			"isValidOnErrorNumStrIntDto returned 'false'",
			"Host 'NumStrIntDto' object is invalid",
			err)
	}

	err = new(numStrIntDtoUtil030).cloneInto(nsIntDto, newNumStrIntDto)

	if err != nil {
		return invalidNumStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto()",
			"",
			"",
			err)
	}

	return newNumStrIntDto, nil
}

// CopyIn receives an incoming 'NumStrIntDto' object
// (sourceNumStrIntDto) and copies that source object's structure
// member variable values into the corresponding member variables of
// the host, or receiving, 'NumStrIntDto' object (nsIntDto).
//
// Both the host mutex and the source object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially-copied state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// sourceNumStrIntDto *NumStrIntDto
// Member variable values from this NumStrIntDto object will be
// copied into the corresponding member variables of the host,
// or receiving, NumStrIntDto object.  This parameter must be
// a non-nil pointer to a valid NumStrIntDto.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer,
// if the source object is invalid, or if the post-copy
// validation of the host fails.
func (nsIntDto *NumStrIntDto) CopyIn(sourceNumStrIntDto *NumStrIntDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"CopyIn()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if sourceNumStrIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"sourceNumStrIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'sourceNumStrIntDto' is a nil pointer")
	}

	if sourceNumStrIntDto == nsIntDto {
		return err
	}

	lockFuncPtr := new(numStrIntDtoUtil070)

	err2 := lockFuncPtr.lockPairNumStrIntDtoTypes(nsIntDto, sourceNumStrIntDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil070",
			"lockPairNumStrIntDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrIntDtoTypes(nsIntDto, sourceNumStrIntDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrIntDtoUtil030).cloneInto(sourceNumStrIntDto, nsIntDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut copies the host (source) NumStrIntDto object's structure
// member variable values into the corresponding member variables of
// the outgoing 'destinationNumStrIntDto' object.
//
// Both the host mutex and the destination object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially-copied state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// destinationNumStrIntDto *NumStrIntDto
// Member variable values from the host (source) NumStrIntDto
// object will be copied into corresponding member variables
// of this destinationNumStrIntDto object.  This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// if the host object is invalid, or if the post-copy validation
// of the destination fails.
func (nsIntDto *NumStrIntDto) CopyOut(destinationNumStrIntDto *NumStrIntDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"CopyOut()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if destinationNumStrIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destinationNumStrIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'destinationNumStrIntDto' is a nil pointer")
	}

	if destinationNumStrIntDto == nsIntDto {
		return err
	}

	lockFuncPtr := new(numStrIntDtoUtil070)

	err2 := lockFuncPtr.lockPairNumStrIntDtoTypes(nsIntDto, destinationNumStrIntDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil070",
			"lockPairNumStrIntDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrIntDtoTypes(nsIntDto, destinationNumStrIntDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrIntDtoUtil030).cloneInto(nsIntDto, destinationNumStrIntDto)

	if err2 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// GetHasLeadingMinusSign returns the value of the host object's
// 'hasLeadingMinusSign' member variable, which indicates whether
// the integer numeric string represented by this object carries
// a leading minus ('-') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a leading
// minus sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetHasLeadingMinusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetHasLeadingMinusSign()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	hasLeadingMinusSign, err := nsIntDto.validNumStrSymbols.GetHasLeadingMinusSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingMinusSign()",
			"nsIntDto.validNumStrSymbols.GetHasLeadingMinusSign()",
			"",
			err)
	}

	return hasLeadingMinusSign, nil
}

// GetHasLeadingPlusSign returns the value of the host object's
// 'hasLeadingPlusSign' member variable, which indicates whether
// the integer numeric string represented by this object carries
// a leading plus ('+') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a leading
// plus sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetHasLeadingPlusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetHasLeadingPlusSign()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	hasLeadingPlusSign, err := nsIntDto.validNumStrSymbols.GetHasLeadingPlusSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingPlusSign()",
			"nsIntDto.validNumStrSymbols.GetHasLeadingPlusSign()",
			"",
			err)
	}

	return hasLeadingPlusSign, nil
}

// GetHasLeadingParenSign returns the value of the host object's
// 'hasLeadingParenSign' member variable, which indicates whether
// the integer numeric string represented by this object carries
// a leading parenthesis '(' sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a leading
// parenthesis sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetHasLeadingParenSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetHasLeadingParenSign()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	hasLeadingParenSign, err := nsIntDto.validNumStrSymbols.GetHasLeadingParenSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingParenSign()",
			"nsIntDto.validNumStrSymbols.GetHasLeadingParenSign()",
			"",
			err)
	}

	return hasLeadingParenSign, nil
}

// GetHasLeadingTrailingParenSigns returns 'true' if the host
// object's integer numeric string is enclosed by both a leading
// parenthesis ('(') sign and a trailing parenthesis (')') sign;
// otherwise it returns 'false'.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before evaluating the sign flags, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if both the leading and trailing parenthesis
// sign characters are present on the integer numeric
// string; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetHasLeadingTrailingParenSigns() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetHasLeadingTrailingParenSigns()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	hasLeadingTrailingParenSigns, err := nsIntDto.validNumStrSymbols.GetHasLeadingTrailingParenSigns()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingTrailingParenSigns()",
			"nsIntDto.validNumStrSymbols.GetHasLeadingTrailingParenSigns()",
			"",
			err)
	}

	return hasLeadingTrailingParenSigns, nil
}

// GetHasTrailingParenSign returns the value of the host object's
// 'hasTrailingParenSign' member variable, which indicates whether
// the integer numeric string represented by this object carries
// a trailing parenthesis (')') sign character.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a trailing
// parenthesis sign character; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetHasTrailingParenSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetHasTrailingParenSign()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	hasTrailingParenSign, err := nsIntDto.validNumStrSymbols.GetHasTrailingParenSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasTrailingParenSign()",
			"nsIntDto.validNumStrSymbols.GetHasTrailingParenSign()",
			"",
			err)
	}

	return hasTrailingParenSign, nil
}

// GetIntNumRunesAbsValue returns the absolute value of the host
// object's integer digits as a slice of Go rune characters.  The
// returned slice contains a deep copy of the character sequence
// stored in the host's 'intDigitsAbsValueRunes' member variable.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// []rune
// Returns a deep copy of the host's integer digit rune slice.
// The returned slice is not aliased to the host's internal rune
// slice, so mutating it does not affect the host object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetIntNumRunesAbsValue() ([]rune, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetIntNumRunesAbsValue()")

	if nsIntDto == nil {
		return make([]rune, 0), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return make([]rune, 0), errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	runes := make([]rune, len(nsIntDto.intDigitsAbsValueRunes))

	for i, char := range nsIntDto.intDigitsAbsValueRunes {
		runes[i] = char
	}

	return runes, nil
}

// GetIntNumStrAbsValueStr returns the absolute value of the host
// object's integer digits as a Go string.  The returned string
// contains the character sequence stored in the host's
// 'intDigitsAbsValueRunes' slice, converted via string().
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the absolute value of the integer digits as a
// string.  The returned string is a copy and is not aliased
// to the host's internal rune slice.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetIntNumStrAbsValueStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetIntNumStrAbsValueStr()")

	if nsIntDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return "", errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return string(nsIntDto.intDigitsAbsValueRunes), nil
}

// GetIsNegativeValue returns 'true' if the integer numeric string
// represented by the host object carries a negative numeric sign;
// otherwise it returns 'false'.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before evaluating the sign, the method
// re-validates the host object; if validation fails, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a negative
// numeric sign; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetIsNegativeValue() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetIsNegativeValue()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	if nsIntDto.numericSign.IsNegative() {
		return true, nil
	}

	return false, nil
}

// GetIsPopulated returns the value of the host object's
// 'isPopulated' member variable, which indicates whether the host
// NumStrIntDto object is populated with valid values.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object is populated with valid
// values; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetIsPopulated() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetIsPopulated()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return nsIntDto.isPopulated, nil
}

// GetIsPositiveValue returns 'true' if the integer numeric string
// represented by the host object carries a positive numeric sign;
// otherwise it returns 'false'.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before evaluating the sign, the method
// re-validates the host object; if validation fails, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string has a positive
// numeric sign; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetIsPositiveValue() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetIsPositiveValue()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	if nsIntDto.numericSign.IsPositive() {
		return true, nil
	}

	return false, nil
}

// GetNumericSignType returns a pointer to the host object's
// 'numericSign' member variable, which describes the sign of the
// integer numeric string represented by this object.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned and a newly created invalid
// NumericSignType object is returned in place of the host's sign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericSignType
// Returns the host object's NumericSignType pointer on success.
// On error, returns a newly created invalid NumericSignType.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetNumericSignType() (*NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetNumericSignType()")

	invalidNumSignType := new(NumericSignType)

	invalidNumSignType.SetInvalidNumericSign()

	if nsIntDto == nil {
		return invalidNumSignType, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return invalidNumSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return invalidNumSignType, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return nsIntDto.numericSign, nil
}

// GetSignedNumStr returns the signed integer numeric string
// represented by the host object as a Go string.  If the host's
// numeric sign is negative, a leading minus ('-') character is
// prepended to the absolute value digit string.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the signed integer numeric string.  The returned
// string is a copy and is not aliased to the host's internal
// rune slice.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetSignedNumStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetSignedNumStr()")

	if nsIntDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return "", errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	signedNumStr := string(nsIntDto.intDigitsAbsValueRunes)

	if nsIntDto.numericSign.IsNegative() {
		signedNumStr = "-" + signedNumStr
	}

	return signedNumStr, nil
}

// GetThousandsSeparatorStr returns the thousands separator of the
// host object as a Go string.  The returned string contains the
// character sequence stored in the host's
// 'thousandsSeparatorRunes' slice, converted via string().
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the thousands separator as a string.  The returned
// string is a copy and is not aliased to the host's internal
// rune slice.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetThousandsSeparatorStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetThousandsSeparatorStr()")

	if nsIntDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return "", errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return string(nsIntDto.thousandsSeparatorRunes), nil
}

// GetThousandsSeparatorRunes returns the thousands separator of
// the host object as a slice of Go rune characters.  The returned
// slice contains a deep copy of the character sequence stored in
// the host's 'thousandsSeparatorRunes' member variable.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// []rune
// Returns a deep copy of the host's thousands separator rune
// slice.  The returned slice is not aliased to the host's
// internal rune slice, so mutating it does not affect the host
// object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetThousandsSeparatorRunes() ([]rune, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetThousandsSeparatorRunes()")

	if nsIntDto == nil {
		return make([]rune, 0), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return make([]rune, 0), errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	runes := make([]rune, len(nsIntDto.thousandsSeparatorRunes))

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		runes[i] = char
	}

	return runes, nil
}

// GetValueIsMinusOne returns the value of the host object's
// 'valueIsMinusOne' member variable, which indicates whether the
// integer numeric string represented by this object has an
// absolute value of one and a negative numeric sign.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string's value is
// minus one; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetValueIsMinusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetValueIsMinusOne()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return nsIntDto.valueIsMinusOne, nil
}

// GetValueIsPlusOne returns the value of the host object's
// 'valueIsPlusOne' member variable, which indicates whether the
// integer numeric string represented by this object has an
// absolute value of one and a non-negative numeric sign.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string's value is
// plus one; otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetValueIsPlusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetValueIsPlusOne()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return nsIntDto.valueIsPlusOne, nil
}

// GetValueIsZero returns the value of the host object's
// 'valueIsZero' member variable, which indicates whether the
// integer numeric string represented by this object has a value
// of zero.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  Before returning the member value, the
// method re-validates the host object; if validation fails, an
// error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the integer numeric string's value is zero;
// otherwise 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) GetValueIsZero() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetValueIsZero()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidOnErrorNumStrIntDto()",
			"", "",
			err)
	}

	if !nsIntDto.isValid {
		return false, errGenericCfg.GetErrorNativeToFunction(
			"nsIntDto.isValid",
			"", "", "",
			"numStrIntDtoUtil020.isValidOnErrorNumStrIntDto() returned 'false'",
			"The current NumStrDto instance is invalid.")
	}

	return nsIntDto.valueIsZero, nil
}

// IsValidNoError reports whether the host NumStrIntDto object is
// currently in a valid state.  This method never returns an error;
// every failure condition is reported as a boolean value of 'false'.
//
// The host NumStrIntDto object is judged 'valid' when it is:
//
//   - Properly initialized
//
//   - Populated with at least one integer digit character
//
//   - Carrying a valid 'numType' member object
//
//   - Carrying a valid 'numericSign' member object
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  The host's 'isValid' member variable
// is refreshed as a side effect of this call.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, a boolean value of 'false' is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object passes validation; otherwise
// 'false'.
func (nsIntDto *NumStrIntDto) IsValidNoError() bool {

	if nsIntDto == nil {
		return false
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	isValid, err := new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host NumStrIntDto object is
// currently in a valid state.  This method differs from method
// IsValidNoError() in that this method returns a boolean value of
// 'false' plus an error identifying the defect which triggered the
// invalid status.
//
// The host NumStrIntDto object is judged 'valid' when it is:
//
//   - Properly initialized
//
//   - Populated with at least one integer digit character
//
//   - Carrying a valid 'numType' member object
//
//   - Carrying a valid 'numericSign' member object
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  The host's 'isValid' member variable
// is refreshed as a side effect of this call.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, a boolean value of 'false' plus a non-nil error is returned.
//
// # Error Handling Conventions
//
// All public and private methods follow the project error-handling
// conventions defined in skill 'go-coding-style-error-handling'
// using configurations created via
// [errpref.ErrorGenericFactory.NewErrorGenericConfig]:
//
//   - Nil pointer receivers or arguments produce an
//     [errpref.ErrorInputParameterNilPointer] error via
//     [errpref.ErrorGenericFactory.GetErrorInputParameterNilPointer].
//   - Out-of-range input parameters produce an
//     [errpref.ErrorInputParameterOutOfRange] error via
//     [errpref.ErrorGenericFactory.GetErrorInputParameterOutOfRange].
//   - Subordinate function errors are wrapped in an
//     [errpref.ErrorFromFunctionCall] error via
//     [errpref.ErrorGenericFactory.GetErrorFromFunctionCall].
//   - Validation or internal logic failures produce either a wrapped
//     validator error or an [errpref.ErrorNativeToFunction] error via
//     [errpref.ErrorGenericFactory.GetErrorNativeToFunction],
//     depending on the method.
//
// Methods that return (value, error) pairs, where the 'value' is a
// bool or string, return the zero value alongside the non-nil error.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object passes validation; otherwise
// 'false'.
//
// error
// If the host object evaluates as 'invalid', this return parameter
// contains an error message identifying the underlying defect.
// Otherwise, this return parameter is set to 'nil'.
func (nsIntDto *NumStrIntDto) IsValidOnError() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"IsValidOnError()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	return new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(nsIntDto)
}

// NewFromNumStr creates and returns a pointer to a newly allocated
// NumStrIntDto object whose member variables have been initialized
// based on the integer numeric digits extracted from input parameter
// 'pureIntDigitsStr'. These extracted integer numeric digit
// characters are stored in the returned NumStrFracDto object's
// internal member variable 'intDigitsAbsValueRunes' rune array.
//
// 'decimalSeparatorStr' is an optional parameter used to parse
// numerical integer digits from floating point number strings.
//
// The input parameter 'thousandsSeparatorStr' character(s) is parsed
// and stored for later use in displaying integer number strings.
//
// Number symbols including '+', '-',  and leading and trailing
// parentheses '()' characters extracted from the number string are
// saved in internal member variables.
//
// Note:
//
// By convention, '-0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, '+0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, a '0' value will set number sign to 'positive'.
//
// By convention, leading zeros will be automatically deleted from an
// integer number string. Integer numeric values never begin with
// zero unless they have a zero value. If the integer numeric value
// is in fact zero, one zero will be preserved as the first an only
// digit in the integer value zero.
//   - Example 1: 00003 yields 3
//   - Example 2: 00000 yields 0
//   - Example 3: -01000 yields -1000
//
// By convention, when multiple leading plus signs and/or leading
// minus signs appear in a number string before the first non-zero
// digit, the last leading sign will be accepted and previous leading
// signs will be ignored.
//   - Example 1: -+345 yields a value of +345
//   - Example 2: +-+-345 yields a value of -345
//   - Example 3: (+345) yields a value of +345
//
// By convention, Leading and Trailing parenthesis will only be
// recorded if both are present. There must be a Leading parenthesis
// at the beginning of the integer number and a Trailing parenthesis
// at the end of the integer number. Otherwise, both Leading and
// Trailing parentheses will be ignored.
//
// # Input Parameters
//
// pureIntDigitsStr string
// The integer digit character sequence to parse into the host
// object. This method can process both pure integer number strings
// and floating point number strings. If input parameter
// "decimalSeparator" is a non-empty string, 'pureIntDigitsStr' will
// be treated as a floating point number string and only integer
// digits to the left of the decimal separator will be recognized,
// parsed and stored as integer numeric digits.
//
//		Examples Of 'pureIntDigitsStr' Floating Point Parsing:
//		Assume 'decimalSeparatorStr' = "."
//		- pureIntDigitsStr = 123.456  Yields Integer: 123
//		- pureIntDigitsStr = 123456   Yields Integer: 123456
//		- pureIntDigitsStr = 0005.3   Yields Integer: 5
//		- pureIntDigitsStr = 759621.  Yields Integer: 759621
//
//		Examples Of 'pureIntDigitsStr' Integer Number String Parsing:
//		Assume 'decimalSeparatorStr' = ""
//		- pureIntDigitsStr = 123.456  Yields Integer: 123456
//		- pureIntDigitsStr = 123x456  Yields Integer: 123456
//		- pureIntDigitsStr = 0005     Yields Integer: 5
//	 - pureIntDigitsStr = 0000     Yields Integer: 0
//
//		An error will be returned under the following conditions:
//		- If 'pureIntDigitsStr' is an empty string
//		- If no valid integer numeric digits are contained in
//		  'pureIntDigitsStr'.
//
// decimalSeparatorStr string
// A 'decimalSeparator' is a character or characters used to separate
// integer and fractional digits in a floating point number string.
// In the USA, the period or decimal point ('.') is used to separate
// integer and fractional digits. Example: 123.45
//
// IMPORTANT: The 'decimalSeparator' string is an 'optional'
// parameter and NOT required. If 'decimalSeparatorStr' is passed as
// an empty string, no error will be returned.
//
// The 'decimalSeparatorStr' determines whether input parameter
// 'pureIntDigitsStr' will be processed as a floating point number
// string with integer and fractional components, or as a pure
// integer number string composed exclusively of integer numerical
// digits. If 'decimalSeparatorStr' is an empty string,
// 'pureIntDigitsStr' will be treated as pure integer number string.
// If 'decimalSeparatorStr' is a non-empty string, 'pureIntDigitsStr'
// will be treated as floating point number string and only integer
// digits to the left of 'decimalSeparatorStr' will be parsed and
// stored.
//
// An error will be returned if 'decimalSeparatorStr' contains more
// than 5-characters.
//
// thousandsSeparatorStr string
// This string contains the character or characters used to separate
// thousands in number strings formatted for display. In the USA the
// thousands separator is the comma character (',').
// Example: 1,000,000
//
// If the 'thousandsSeparatorStr' parameter is an empty string, an
// error will be returned.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the pointer
// receiver is nil, if number string parsing operation fails or if
// any of the error conditions cited above are identified.
func (nsIntDto *NumStrIntDto) NewFromNumStr(
	pureIntDigitsStr string,
	decimalSeparatorStr string,
	thousandsSeparatorStr string) (*NumStrIntDto, error) {

	newNumStrIntDto := new(NumStrIntDto)

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"NewFromNumStr()")

	if nsIntDto == nil {
		return newNumStrIntDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	err := new(numStrIntDtoUtil050).setPureIntDigits(
		newNumStrIntDto, pureIntDigitsStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		return newNumStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil050",
			"setPureIntDigits()",
			"", "",
			err)
	}

	return newNumStrIntDto, nil
}

// NewNumStrIntDto creates and returns a pointer to a newly
// allocated NumStrIntDto object whose member variables have been
// initialized to a valid state with a numeric value of zero.
//
// This method does not read or modify the receiver and is therefore
// safe to call on a nil pointer receiver.  The returned object is
// owned exclusively by the caller.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrIntDto
// Returns a pointer to a newly allocated NumStrIntDto object in
// a valid state with a numeric value of zero.
func (nsIntDto *NumStrIntDto) NewNumStrIntDto() *NumStrIntDto {

	newNumStrIntDto := new(NumStrIntDto)

	new(numStrIntDtoUtil090).setValidAndZeroNumStrIntDto(newNumStrIntDto)

	return newNumStrIntDto
}

// SetInvalid places the host object into an invalid state by
// resetting its internal member variables to empty and invalid
// values.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// # Invalid State - Definition
// BE ADVISED, Creating an instance of NumStrIntDto in
// an invalid state means that:
// - numStrIntDto.isValid = false
// - numStrIntDto.isPopulated = false
// - numStrIntDto.numType (NumericValueType) = Invalid
// - numStrIntDto.numericSign (NumericSignType) = Invalid
// - numStrIntDto.intDigitsAbsValueRunes = make([]rune, 0)
// - numStrIntDto.thousandsSeparatorRunes = make([]rune, 0)
// - numStrIntDto.valueIsZero = false
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the underlying invalidation
// operation fails.
func (nsIntDto *NumStrIntDto) SetInvalid() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"SetInvalid()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	err := new(numStrIntDtoUtil060).setEmptyAndInvalid(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil060",
			"setEmptyAndInvalid()",
			"", "",
			err)
	}

	return nil
}

// SetPureIntDigits resets the host NumStrIntDto object values based
// on the number string passed as input parameter 'pureIntDigitsStr'.
// This number string is then parsed and the integer numeric digit
// characters are extracted and stored in the host NumStrIntDto
// internal member variable rune array,'intDigitsAbsValueRunes'.
//
// Number symbols including '+', '-',  leading and trailing
// parentheses '()' characters extracted from the number string are
// saved in internal member variables.
//
// This method acquires the host mutex for the duration of the
// parsing operation and re-validates the host NumStrIntDto object
// after parsing. If parsing operation fails the original host
// NumStrIntDto values are preserved, and not altered.
//
// Note:
//
// By convention, '-0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, '+0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// By convention, a '0' value will set number sign to 'positive'.
//
// By convention, leading zeros will be automatically deleted from an
// integer number string. Integer numeric values never begin with
// zero unless they have a zero value. If the integer numeric value
// is in fact zero, one zero will be preserved as the first an only
// digit in the integer value zero.
//   - Example 1: 00003 yields 3
//   - Example 2: 00000 yields 0
//   - Example 3: -01000 yields -1000
//
// By convention, when multiple leading plus signs and/or leading
// minus signs appear in a number string before the first non-zero
// digit, the last leading sign will be accepted and previous leading
// signs will be ignored.
//   - Example 1: -+345 yields a value of +345
//   - Example 2: +-+-345 yields a value of -345
//   - Example 3: (+345) yields a value of +345
//
// By convention, Leading and Trailing parenthesis will only be
// recorded if both are present. There must be a Leading parenthesis
// at the beginning of the integer number and a Trailing parenthesis
// at the end of the integer number. Otherwise, both Leading and
// Trailing parentheses will be ignored.
//
// # Input Parameters
//
// pureIntDigitsStr string
// The integer digit character sequence to parse into the host
// object. This method can process both pure integer number strings
// and floating point number strings. If input parameter
// "decimalSeparator" is a non-empty string, 'pureIntDigitsStr' will
// be treated as a floating point number string and only integer
// digits to the left of the decimal separator will be recognized,
// parsed and stored as integer numeric digits.
//
//		Examples Of 'pureIntDigitsStr' Floating Point Parsing:
//		Assume 'decimalSeparatorStr' = "."
//		- pureIntDigitsStr = 123.456  Yields Integer: 123
//		- pureIntDigitsStr = 123456   Yields Integer: 123456
//		- pureIntDigitsStr = 0005.3   Yields Integer: 5
//		- pureIntDigitsStr = 759621.  Yields Integer: 759621
//
//		Examples Of 'pureIntDigitsStr' Integer Number String Parsing:
//		Assume 'decimalSeparatorStr' = ""
//		- pureIntDigitsStr = 123.456  Yields Integer: 123456
//		- pureIntDigitsStr = 123x456  Yields Integer: 123456
//		- pureIntDigitsStr = 0005     Yields Integer: 5
//	 - pureIntDigitsStr = 0000     Yields Integer: 0
//
//		An error will be returned under the following conditions:
//		- If 'pureIntDigitsStr' is an empty string
//		- If no valid integer numeric digits are contained in
//		  'pureIntDigitsStr'.
//
// decimalSeparatorStr string
// A 'decimalSeparator' is a character or characters used to separate
// integer and fractional digits in a floating point number string.
// In the USA, the period or decimal point ('.') is used to separate
// integer and fractional digits. Example: 123.45
//
// IMPORTANT: The 'decimalSeparator' string is an 'optional'
// parameter and NOT required. If 'decimalSeparatorStr' is passed as
// an empty string, no error will be returned.
//
// The 'decimalSeparatorStr' determines whether input parameter
// 'pureIntDigitsStr' will be processed as a floating point number
// string with integer and fractional components, or as a pure
// integer number string composed exclusively of integer numerical
// digits. If 'decimalSeparatorStr' is an empty string,
// 'pureIntDigitsStr' will be treated as pure integer number string.
// If 'decimalSeparatorStr' is a non-empty string, 'pureIntDigitsStr'
// will be treated as floating point number string and only integer
// digits to the left of 'decimalSeparatorStr' will be parsed and
// stored.
//
// An error will be returned if 'decimalSeparatorStr' contains more
// than 5-characters.
//
// thousandsSeparatorStr string
// This string contains the character or characters used to separate
// thousands in number strings formatted for display. In the USA the
// thousands separator is the comma character (',').
// Example: 1,000,000
//
// If the 'thousandsSeparatorStr' parameter is an empty string, an
// error will be returned.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the pointer
// receiver is nil, if number string parsing operation fails or if
// any of the error conditions cited above are identified.
func (nsIntDto *NumStrIntDto) SetPureIntDigits(
	pureIntDigitsStr string, decimalSeparatorStr string, thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"SetPureIntDigits()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	err := new(numStrIntDtoUtil050).setPureIntDigits(
		nsIntDto, pureIntDigitsStr, decimalSeparatorStr, thousandsSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil050",
			"setPureIntDigits()",
			"", "",
			err)
	}

	return nil
}

// SetThousandsSeparatorStr sets the host object's thousands
// separator from the provided string.  The string is converted to
// a rune slice and stored in the host's
// 'thousandsSeparatorRunes' member variable.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// # Input Parameters
//
// thousandsSeparatorStr string
// The thousands separator character sequence to store on the host
// object.  This parameter must be a non-empty string.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input string is empty.
func (nsIntDto *NumStrIntDto) SetThousandsSeparatorStr(thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"SetThousandsSeparatorStr()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	if len(thousandsSeparatorStr) == 0 {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'thousandsSeparatorStr' is an empty string")
	}

	err := new(numStrIntDtoUtil040).
		setThousandsSeparatorRunes(nsIntDto, []rune(thousandsSeparatorStr))

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil040",
			"setThousandsSeparatorRunes()",
			"", "",
			err)
	}

	return nil
}

// SetThousandsSeparatorRunes sets the host object's thousands
// separator from the provided rune slice.  The rune slice is
// stored in the host's 'thousandsSeparatorRunes' member variable.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// # Input Parameters
//
// thousandsSeparatorRunes []rune
// The thousands separator rune characters to store on the host
// object.  This parameter must be a non-empty rune slice.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input rune slice is empty.
func (nsIntDto *NumStrIntDto) SetThousandsSeparatorRunes(thousandsSeparatorRunes []rune) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"SetThousandsSeparatorRunes()")

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	err := new(numStrIntDtoUtil040).
		setThousandsSeparatorRunes(nsIntDto, thousandsSeparatorRunes)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil040",
			"setThousandsSeparatorRunes()",
			"", "",
			err)
	}

	return nil
}
