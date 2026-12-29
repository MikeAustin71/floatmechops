package floatmech

import (
	"errors"
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumStrFracDto holds the parsed components of a fractional
// numeric string value.
//
// IMPORTANT: Unlike NumStrIntDto, this type preserves leading
// zeros in the fractional part, as they are significant for
// fractional precision. For example, "0005" remains "0005".
//
// Additionally, this type is more permissive in accepting
// non-numeric input, returning "0" for invalid digit sequences
// rather than returning an error.
//
// NumStrFracDto internal member variables store the absolute
// fractional digit characters, the decimal separator characters,
// the numeric sign indicators and associated value status flags.
//
// The object is guarded by a sync.Mutex so concurrent readers and
// writers never observe a partially-updated state.  Member
// variables track validity, populated state, whether the value is
// zero, plus one, or minus one, and which sign characters
// (leading minus, leading plus, leading parenthesis, trailing
// parenthesis) were present on the parsed numeric string.
type NumStrFracDto struct {
	mu                      orderedFloatMechMutex
	isValid                 bool
	isPopulated             bool
	numType                 *NumericValueType
	numericSign             *NumericSignType
	numFractionalDigits     uint
	fracDigitsAbsValueRunes []rune
	decimalSeparatorRunes   []rune
	valueIsZero             bool
	valueIsPlusOne          bool
	rawNumStrSymbols        *NumStrNumSymbolDto
	validNumStrSymbols      *NumStrNumSymbolDto
	valueIsMinusOne         bool
}

// CloneNoError returns a newly created *NumStrFracDto object
// which is an exact clone of the host NumStrFracDto object.
// This method differs from CloneOnError() in that this method
// does not return an error.
//
// If errors are encountered, this method returns an invalid
// clone. A NumStrFracDto object in an invalid state will
// return 'false' when evaluated by the IsValid() method.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value. The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFracDto
// Pointer to a newly created NumStrFracDto object containing
// duplicate member variable values from the host NumStrFracDto
// object.
//
// Note: If errors were encountered during processing, this
// NumStrFracDto object will be returned in an invalid state.
func (nsFracDto *NumStrFracDto) CloneNoError() *NumStrFracDto {

	invalidNumStrFracDto := &NumStrFracDto{}

	err := new(numStrFracDtoUtil030).setInvalid(invalidNumStrFracDto)

	if err != nil {
		invalidNumStrFracDto.isValid = false
		return invalidNumStrFracDto
	}

	if nsFracDto == nil {
		return invalidNumStrFracDto
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	newNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	nsFracDto.isValid, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if !nsFracDto.isValid || err != nil {

		return invalidNumStrFracDto
	}

	err = new(numStrFracDtoUtil060).cloneInto(nsFracDto, newNumStrFracDto)

	if err != nil {
		return invalidNumStrFracDto
	}

	return newNumStrFracDto
}

// CloneOnError returns a newly created *NumStrFracDto object
// which is an exact clone of the host NumStrFracDto object.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value. The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFracDto
// Pointer to a newly created NumStrFracDto object containing
// duplicate member variable values from the host NumStrFracDto
// object.
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'. Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFracDto *NumStrFracDto) CloneOnError() (*NumStrFracDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"CloneOnError()")

	if nsFracDto == nil {
		return &NumStrFracDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsFracDto' pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	newNumStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := new(numStrFracDtoUtil060).cloneInto(nsFracDto, newNumStrFracDto)

	if err != nil {
		return &NumStrFracDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil060",
			"cloneInto()",
			"cloneInto(nsFracDto, newNumStrFracDto)",
			"",
			err)
	}

	return newNumStrFracDto, nil
}

// CopyIn receives an incoming NumStrFracDto object
// (sourceNumFracDto) and copies its structure member variable
// values into the structure member variables of the host, or
// receiving, NumStrFracDto object.
//
// Both the host mutex and the source object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially updated state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// sourceNumFracDto *NumStrFracDto
// Member variable values from this NumStrFracDto object will
// be copied into the corresponding member variables of the
// host, or receiving, NumStrFracDto object. This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'. Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFracDto *NumStrFracDto) CopyIn(sourceNumFracDto *NumStrFracDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"CopyIn()")

	if nsFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsFracDto' pointer receiver is 'nil'")
	}

	if sourceNumFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"sourceNumFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'sourceNumFracDto' is a nil pointer")
	}

	// Identical-Pointer Guard
	if sourceNumFracDto == nsFracDto {
		return err
	}

	lockFuncPtr := new(numStrFracDtoUtil070)

	err2 := lockFuncPtr.lockPairNumStrFracDtoTypes(nsFracDto, sourceNumFracDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil070",
			"lockPairNumStrFracDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrFracDtoTypes(nsFracDto, sourceNumFracDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFracDtoUtil060).cloneInto(sourceNumFracDto, nsFracDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil060",
			"cloneInto()",
			"cloneInto(sourceNumFracDto, nsFracDto)",
			"",
			err2)
	}

	return err
}

// CopyOut receives an outgoing NumStrFracDto object
// (destinationNumStrFracDto) and copies the host's structure
// member variable values into the structure member variables
// of this destinationNumStrFracDto NumStrFracDto object.
//
// Both the host mutex and the destination object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially updated state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// destinationNumStrFracDto *NumStrFracDto
// Member variable values from the host (source) NumStrFracDto
// object will be copied into corresponding member variables
// of the destinationNumStrFracDto NumStrFracDto object. This
// parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'. Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFracDto *NumStrFracDto) CopyOut(destinationNumStrFracDto *NumStrFracDto) (err error) {

	err = nil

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

	if destinationNumStrFracDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destinationNumStrFracDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'destinationNumStrFracDto' is a nil pointer")
	}

	if destinationNumStrFracDto == nsFracDto {
		return err
	}

	lockFuncPtr := new(numStrFracDtoUtil070)

	err2 := lockFuncPtr.lockPairNumStrFracDtoTypes(nsFracDto, destinationNumStrFracDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil070",
			"lockPairNumStrFracDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrFracDtoTypes(nsFracDto, destinationNumStrFracDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFracDtoUtil060).cloneInto(nsFracDto, destinationNumStrFracDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil060",
			"cloneInto()",
			"cloneInto(nsFracDto, destinationNumStrFracDto)",
			"",
			err2)
	}

	return err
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
// # Input Parameters
//
// deltaZerosToAdd uint
// The number of '0' (zero) rune characters to append to the
// end of the host's 'fracDigitsAbsValueRunes' slice.  A value
// of zero results in no modification of the host object.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !nsFracDto.isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

	nsFracDto.isValid = isValid

	lenDeltaZerosToAdd := int(deltaZerosToAdd)

	deltaZeroRunes := make([]rune, lenDeltaZerosToAdd)

	for i := range lenDeltaZerosToAdd {
		deltaZeroRunes[i] = '0'
	}

	nsFracDto.fracDigitsAbsValueRunes = append(nsFracDto.fracDigitsAbsValueRunes, deltaZeroRunes...)

	nsFracDto.numFractionalDigits = uint(len(nsFracDto.fracDigitsAbsValueRunes))

	nsFracDto.isValid, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !nsFracDto.isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	var hasLeadingMinusSign bool

	hasLeadingMinusSign, err = nsFracDto.validNumStrSymbols.GetHasLeadingMinusSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingMinusSign()",
			"nsFracDto.validNumStrSymbols.GetHasLeadingMinusSign()",
			"",
			err)
	}

	return hasLeadingMinusSign, nil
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	var hasLeadingPlusSign bool

	hasLeadingPlusSign, err = nsFracDto.validNumStrSymbols.GetHasLeadingPlusSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingPlusSign()",
			"nsFracDto.validNumStrSymbols.GetHasLeadingPlusSign()",
			"",
			err)
	}

	return hasLeadingPlusSign, nil
}

// GetHasLeadingParenSign returns the value of the host object's
// 'hasLeadingParenSign' member variable, which indicates whether
// the fractional numeric string represented by this object carries
// a leading parenthesis ['('] sign character.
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	var hasLeadingParenSign bool

	hasLeadingParenSign, err = nsFracDto.validNumStrSymbols.GetHasLeadingParenSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingParenSign()",
			"nsFracDto.validNumStrSymbols.GetHasLeadingParenSign()",
			"",
			err)
	}

	return hasLeadingParenSign, nil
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	var hasLeadingTrailingParenSigns bool

	hasLeadingTrailingParenSigns, err = nsFracDto.validNumStrSymbols.GetHasLeadingTrailingParenSigns()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingTrailingParenSigns()",
			"nsFracDto.validNumStrSymbols.GetHasLeadingTrailingParenSigns()",
			"",
			err)
	}

	return hasLeadingTrailingParenSigns, nil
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	var hasTrailingParenSign bool

	hasTrailingParenSign, err = nsFracDto.validNumStrSymbols.GetHasTrailingParenSign()

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasTrailingParenSign()",
			"nsFracDto.validNumStrSymbols.GetHasTrailingParenSign()",
			"",
			err)
	}

	return hasTrailingParenSign, nil
}

// GetFracDecimalSeparatorRunes returns a deep copy of the host
// object's decimal separator characters as a slice of Go rune
// characters.  The returned slice contains the character sequence
// stored in the host's 'decimalSeparatorRunes' member variable.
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
// Returns a deep copy of the host's decimal separator rune
// slice.  The returned slice is not aliased to the host's
// internal rune slice, so mutating it does not affect the host
// object.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return runeArray, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return runeArray, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

	lenDecSepRunes := len(nsFracDto.decimalSeparatorRunes)

	runeArray = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {

		runeArray[i] = nsFracDto.decimalSeparatorRunes[i]
	}

	return runeArray, nil
}

// GetFracDecimalSeparatorStr returns the decimal separator
// characters held by the host object as a Go string.  The
// returned string is constructed from the host's
// 'decimalSeparatorRunes' member variable, converted via
// string().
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
// Returns the host's decimal separator characters as a string.
// The returned string is a copy and is not aliased to the
// host's internal rune slice.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsFracDto *NumStrFracDto) GetFracDecimalSeparatorStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetFracDecimalSeparatorStr()")

	if nsFracDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	nsFracDto.isValid, err = new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !nsFracDto.isValid {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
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
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericSignType
// Returns the host object's NumericSignType pointer on
// success.  On error, returns a newly created invalid
// NumericSignType.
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

	invalidNumSignType.SetInvalidNumericSign()

	if nsFracDto == nil {
		return invalidNumSignType, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return invalidNumSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return invalidNumSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

	return nsFracDto.numericSign, nil
}

func (nsFracDto *NumStrFracDto) GetRawNumStrNumSymbols() (*NumStrNumSymbolDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"GetRawNumStrNumSymbols()")

	rawNumStrNumSymbolDto := new(NumStrNumSymbolDto)

	if nsFracDto == nil {
		return rawNumStrNumSymbolDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return rawNumStrNumSymbolDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if isValid == false {

		return rawNumStrNumSymbolDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValid == false",
			"",
			errors.New("isValidOnErrorNumStrFracDto(nsFracDto) == false"))
	}

	rawNumStrNumSymbolDto, err = nsFracDto.rawNumStrSymbols.CloneOnError()

	if err != nil {

		return rawNumStrNumSymbolDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"CloneOnError()",
			"nsFracDto.rawNumStrSymbols.CloneOnError()",
			"",
			err)

	}

	return rawNumStrNumSymbolDto, nil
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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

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
// # Input Parameters
//
// None.
//
// # Return Parameters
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

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"", "",
			err)
	}

	if !isValid {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil020",
			"isValidOnErrorNumStrFracDto()",
			"isValidOnErrorNumStrFracDto() == 'false'",
			"Host NumStrFracDto (nsFracDto) is invalid",
			errors.New("isValidOnErrorNumStrFracDto() returned 'false'"))
	}

	return nsFracDto.valueIsZero, nil
}

// IsValidNoError reports whether the host NumStrFracDto object is
// in a valid state.
//
// If the host NumStrFracDto object evaluates as 'valid', it is:
//
//   - Properly initialized
//
//   - Contains a valid fractional numeric string value
//
//   - Contains valid values for internal member variables
//     'numType', 'numericSign', and
//     'numFractionalDigits'.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object is valid; otherwise 'false'.
func (nsFracDto *NumStrFracDto) IsValidNoError() bool {

	if nsFracDto == nil {
		return false
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	isValid, err := new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host NumStrFracDto object is
// in a valid state. This method differs from method
// IsValidNoError() in that this method returns a boolean value of
// 'false' plus an error identifying the defect which triggered
// the invalid status.
//
// If the host NumStrFracDto object evaluates as 'valid', it is:
//
//   - Properly initialized
//
//   - Contains a valid fractional numeric string value
//
//   - Contains valid values for internal member variables
//     'numType', 'numericSign', and
//     'numFractionalDigits'.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object is valid; otherwise 'false'.
//
// error
// If the host object evaluates as 'invalid', an error message is
// returned identifying the underlying defect.  Otherwise, this
// return parameter is set to 'nil'.
func (nsFracDto *NumStrFracDto) IsValidOnError() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"IsValidOnError()")

	if nsFracDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	return new(numStrFracDtoUtil020).isValidOnErrorNumStrFracDto(nsFracDto)
}

// NewFromNumStr creates and returns a pointer to a newly allocated
// NumStrFracDto object whose member variables have been initialized
// based on the fractional numeric digits provided by input parameter
// 'fracDigitsNumStr'.
//
// If this method is called with a nil pointer receiver an error will
// be returned.
//
// If either of input parameters 'fracDigitsNumStr' or
// 'decimalSeparatorStr' are empty strings, an error will be returned.
//
// # Input Parameters
//
// fracDigitsNumStr string
// The fractional digit character sequence to parse into the new,
// returned NumStrFracDto object.  This parameter must be a non-empty
// string.
//
// decimalSeparatorStr string
// The decimal separator string applied to the returned NumStrFracDto
// object's 'decimalSeparatorRunes' member variable.  Any string
// value is accepted and is not required to appear within
// 'fracDigitsNumStr'. The decimal separator is used to separate
// integer and decimal digits in a floating point numerical value. In
// the USA, the decimal separator is a period ('.'). Example: 57.44
//
// If 'decimalSeparatorStr' is an empty string, an error will be
// returned. If 'decimalSeparatorStr' is more than five (5)
// characters, an error will be returned.
//
// # Return Parameters
//
// *NumStrFracDto
// Returns a pointer to a newly allocated NumStrFracDto object in
// initialized with the fractional digits extracted from input
// parameter, 'fracDigitsNumStr'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if 'pureFracDigitsStr' is an empty
// string, or if post-parse validation of the host fails.
func (nsFracDto *NumStrFracDto) NewFromNumStr(fracDigitsNumStr string, decimalSeparatorStr string) (*NumStrFracDto, error) {

	newNumStrFracDto := new(NumStrFracDto)

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0001000.go",
		"NumStrFracDto",
		"NewFromNumStr()")

	// non-nil pointer receiver required
	if nsFracDto == nil {
		return newNumStrFracDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFracDto.mu.Lock()

	defer nsFracDto.mu.Unlock()

	var err error

	new(numStrFracDtoUtil100).setValidAndZeroNumStrFracDto(newNumStrFracDto)

	err = new(numStrFracDtoUtil080).setPureFracDigits(
		newNumStrFracDto, fracDigitsNumStr, decimalSeparatorStr)

	if err != nil {

		return newNumStrFracDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil080",
			"setPureFracDigits()",
			fmt.Sprintf("fracDigitsNumStr = \"%s\\n"+
				"decimalSeparatorStr = \"%s\"", fracDigitsNumStr, decimalSeparatorStr),
			"",
			err)

	}

	err = new(numStrFracDtoUtil080).setPureFracDigits(
		newNumStrFracDto, fracDigitsNumStr, decimalSeparatorStr)

	if err != nil {

		return newNumStrFracDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil080",
			"setPureFracDigits()",
			"Configuring newNumStrFracDto",
			"",
			err)

	}

	// newNumStrFracDto has been validated by
	// numStrFracDtoUtil080.setPureFracDigits()
	return newNumStrFracDto, nil
}

// NewNumStrFracDto creates and returns a pointer to a newly
// allocated NumStrFracDto object whose member variables have been
// initialized to a valid zero state.
//
// The returned object reports 'isValid' == true, 'isPopulated' ==
// true and 'valueIsZero' == true, its numeric value is the single
// fractional digit '0', its numeric type is fraction part, its
// numeric sign is positive, and its decimal separator is '.'.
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
// *NumStrFracDto
// Returns a pointer to a newly allocated NumStrFracDto object in
// a valid zero state.
func (nsFracDto *NumStrFracDto) NewNumStrFracDto() *NumStrFracDto {

	// Pointer receiver guard NOT needed.

	newValidZeroNumStrFracDto := new(NumStrFracDto)

	new(numStrFracDtoUtil100).setValidAndZeroNumStrFracDto(newValidZeroNumStrFracDto)

	return newValidZeroNumStrFracDto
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
// # Input Parameters
//
// decimalSeparatorStr string
// The decimal separator character sequence to store on the host
// object.  This parameter must be a non-empty string.
//
// # Return Parameters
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
// # Input Parameters
//
// decimalSeparatorRunes []rune
// The decimal separator rune characters to store on the host
// object.  This parameter must be a non-empty rune slice.
//
// # Return Parameters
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
// resetting its internal member variables to empty and invalid
// values.
//
// The method acquires the host mutex for the duration of the
// operation so concurrent readers and writers of the host never
// observe a partially-updated state.
//
// # Invalid State - Definition
// BE ADVISED, creating an instance of NumStrFracDto in an
// invalid state means that:
// - NumStrFracDto.isValid = false
// - NumStrFracDto.isPopulated = false
// - NumStrFracDto.numType (NumericValueType) = Invalid
// - NumStrFracDto.numericSign (NumericSignType) = Invalid
// - NumStrFracDto.fracDigitsAbsValueRunes = make([]rune, 0)
// - NumStrFracDto.decimalSeparatorRunes = make([]rune, 0)
// - NumStrFracDto.valueIsZero = false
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

// SetPureFracDigits parses the provided pure fractional digit
// string, populating the host's 'fracDigitsAbsValueRunes' slice
// with the decimal digit characters found and setting the
// corresponding sign flag member variables.
//
// Leading '+' or '-' signs and a leading '(' sign are recorded in
// the corresponding sign flag member variables; a trailing ')'
// sign is recorded when it follows at least numerical digit.  If no
// digit characters are found, a single '0' digit is stored so the
// host always holds at least one fractional digit.
//
// The decimal separator character, or characters, is stored in the
// host object for later use. If decimal separator is an empty
// string, an error will be returned. If the decimal separator is
// more than five (5) characters, an error will be returned.
//
// The method acquires the host mutex for the duration of the
// operation, re-validates the host after parsing, and leaves the
// host in an invalid state if parsing or validation fails.
//
// # Input Parameters
//
// pureFracDigitsStr string
// The fractional digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// decimalSeparatorStr string
// The decimal separator string is applied to the host object's
// 'decimalSeparatorRunes' member variable.  Any string value is
// accepted and is not required to appear within 'pureFracDigitsStr'.
// The decimal separator is used to separate integer and decimal
// digits in a floating point numerical value. In the USA, the
// decimal separator is a period ('.'). Example: 57.44
//
// If this parameter is an empty string, an error will be returned.
// If the decimal separator string is more than five (5) characters,
// an error will be returned.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if 'pureFracDigitsStr' is an empty
// string, or if post-parse validation of the host fails.
func (nsFracDto *NumStrFracDto) SetPureFracDigits(pureFracDigitsStr string, decimalSeparatorStr string) error {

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

	err := new(numStrFracDtoUtil080).setPureFracDigits(
		nsFracDto, pureFracDigitsStr, decimalSeparatorStr)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFracDtoUtil080",
			"setPureFracDigits()",
			"",
			"",
			err)

	}

	return nil
}
