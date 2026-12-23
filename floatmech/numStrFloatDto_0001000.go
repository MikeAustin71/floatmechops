package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumStrFloatDto is a data transfer object designed to
// describe the elements of a number string representing a
// floating point numeric value.
type NumStrFloatDto struct {
	mu                              orderedFloatMechMutex
	isValid                         bool
	numType                         *NumericValueType
	numericSign                     *NumericSignType
	intElement                      *NumStrIntDto
	fracElement                     *NumStrFracDto
	valueIsZero                     bool
	valueIsPlusOne                  bool
	valueIsMinusOne                 bool
	hasLeadingMinusSign             bool
	hasLeadingAndTrailingParenSigns bool
}

// CloneNoError returns a newly created *NumStrFloatDto object
// which is an exact clone of the host NumStrFloatDto object.
// This method differs from CloneOnError() in that this method
// does not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  An invalid NumStrFloatDto object will return 'false'
// when evaluated by the IsValidNoError() method.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value.  The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFloatDto
// Pointer to a newly created NumStrFloatDto object containing
// duplicate member variable values from the host NumStrFloatDto
// object.
//
// Note: If errors were encountered during processing, this
// NumStrFloatDto object will be returned in an invalid state.
func (nsFloat *NumStrFloatDto) CloneNoError() *NumStrFloatDto {

	invalidNumStrFloatDto := new(NumStrFloatDto)

	new(numStrFloatUtil060).setInvalid(invalidNumStrFloatDto)

	if nsFloat == nil {
		return invalidNumStrFloatDto
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	newNumStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	err := new(numStrFloatUtil080).cloneInto(nsFloat, newNumStrFloatDto)

	if err != nil {
		return invalidNumStrFloatDto
	}

	return newNumStrFloatDto
}

// CloneOnError returns a newly created *NumStrFloatDto object
// which is an exact clone of the host NumStrFloatDto object.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value.  The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFloatDto
// Pointer to a newly created NumStrFloatDto object containing
// duplicate member variable values from the host NumStrFloatDto
// object.
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'.  Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFloat *NumStrFloatDto) CloneOnError() (*NumStrFloatDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CloneOnError()")

	if nsFloat == nil {
		return &NumStrFloatDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsFloat' pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	newNumStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	err := new(numStrFloatUtil080).cloneInto(nsFloat, newNumStrFloatDto)

	if err != nil {
		return &NumStrFloatDto{}, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil080",
			"cloneInto()",
			"",
			"",
			err)
	}

	return newNumStrFloatDto, nil
}

// CopyIn receives an incoming NumStrFloatDto object
// (sourceNumStrFloatDto) and copies its structure member variable
// values into the structure member variables of the host, or
// receiving, NumStrFloatDto object.
//
// Both the host mutex and the source object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially updated state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// sourceNumStrFloatDto *NumStrFloatDto
// Member variable values from this NumStrFloatDto object will
// be copied into the corresponding member variables of the
// host, or receiving, NumStrFloatDto object.  This parameter
// must be a non-nil pointer.
//
// # Return Parameters
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'.  Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFloat *NumStrFloatDto) CopyIn(sourceNumStrFloatDto *NumStrFloatDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CopyIn()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsFloat' pointer receiver is 'nil'")
	}

	if sourceNumStrFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"sourceNumStrFloatDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'sourceNumStrFloatDto' is a nil pointer")
	}

	if sourceNumStrFloatDto == nsFloat {
		return err
	}

	lockFuncPtr := new(numStrFloatUtil070)

	err2 := lockFuncPtr.lockPairNumStrFloatDtoTypes(nsFloat, sourceNumStrFloatDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil070",
			"lockPairNumStrFloatDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrFloatDtoTypes(nsFloat, sourceNumStrFloatDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFloatUtil080).cloneInto(sourceNumStrFloatDto, nsFloat)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil080",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut receives an outgoing NumStrFloatDto object
// (destinationNumStrFloatDto) and copies the host's structure
// member variable values into the structure member variables
// of this destinationNumStrFloatDto NumStrFloatDto object.
//
// Both the host mutex and the destination object's mutex are
// acquired in globally consistent lock order so concurrent
// readers and writers never observe a partially updated state
// and deadlock conditions are eliminated.
//
// # Input Parameters
//
// destinationNumStrFloatDto *NumStrFloatDto
// Member variable values from the host (source) NumStrFloatDto
// object will be copied into corresponding member variables
// of the destinationNumStrFloatDto NumStrFloatDto object.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// If no errors are encountered during processing, this
// parameter will be set to 'nil'.  Otherwise, an appropriate
// error message will be returned in the error object.
func (nsFloat *NumStrFloatDto) CopyOut(destinationNumStrFloatDto *NumStrFloatDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CopyOut()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if destinationNumStrFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destinationNumStrFloatDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'destinationNumStrFloatDto' is a nil pointer")
	}

	if destinationNumStrFloatDto == nsFloat {
		return err
	}

	lockFuncPtr := new(numStrFloatUtil070)

	err2 := lockFuncPtr.lockPairNumStrFloatDtoTypes(nsFloat, destinationNumStrFloatDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil070",
			"lockPairNumStrFloatDtoTypes()",
			"",
			"Lock operation failed",
			err2)
	}

	var unlockErr error

	defer func() {
		unlockErr = lockFuncPtr.unlockPairNumStrFloatDtoTypes(nsFloat, destinationNumStrFloatDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFloatUtil080).cloneInto(nsFloat, destinationNumStrFloatDto)

	if err2 != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil080",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// ExtendFracDigitsWithZero appends deltaExtension zero digits to the
// fractional part of the floating point number string value. This is useful
// when normalizing a value to a fixed number of decimal places. A nil
// fractional element is initialized to a new default instance before
// delegating to the underlying NewNumStrFracDto.
//
// Input Parameters
// ----------------
//
// deltaExtension uint
// 'deltaExtension' is the number of zero digits to append to the fractional
// part of the number.
//
// Return Parameters
// -----------------
//
// error
// Returns nil on success, or a wrapped error if the fractional element
// cannot be extended.
func (nsFloat *NumStrFloatDto) ExtendFracDigitsWithZero(deltaExtension uint) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ExtendFracDigitsWithZero()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloat.fracElement.ExtendFracDigitsWithZero(deltaExtension)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"ExtendFracDigitsWithZero()",
			"",
			"",
			err)
	}

	return nil
}

// GetAbsValFloatNumStr returns the absolute value (unsigned) of the stored
// floating point number as a string. The result is formed by concatenating
// the integer digit absolute value, the decimal separator, and the fractional
// digit absolute value, with no leading sign. A valid NumStrFloatDto is
// required.	A nil receiver or an invalid object returns an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// string, error
// Returns the unsigned number string on success, or an empty string and an
// error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetAbsValFloatNumStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValFloatNumStr()")

	if nsFloat == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return "", errGenericCfg.GetErrorNativeToFunction(
			"", "", "", "",
			"Host NumStrFloatDto object is invalid",
			"Error: NumStrFloatDto object is invalid")
	}

	return string(nsFloat.intElement.intDigitsAbsValueRunes) +
			string(nsFloat.fracElement.decimalSeparatorRunes) +
			string(nsFloat.fracElement.fracDigitsAbsValueRunes),
		nil
}

// GetAbsValueFloatNumRunes returns the absolute value of the host
// floating point number as three separate rune slices: the integer
// digits, the fractional digits, and the decimal separator.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// intRunes, fracRunes, decimalSeparatorRunes []rune, error
// Returns the three rune slices on success, or empty rune slices
// and an error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetAbsValueFloatNumRunes() (intRunes, fracRunes, decimalSeparatorRunes []rune, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValueFloatNumRunes()")

	if nsFloat == nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nsFloat", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"",
				"",
				err)
	}

	intRunes, err = nsFloat.intElement.GetIntNumRunesAbsValue()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrIntDto",
				"GetIntNumRunesAbsValue()",
				"",
				"",
				err)
	}

	fracRunes, err = nsFloat.fracElement.GetFracNumRunesAbsValue()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFracDto",
				"GetFracNumRunesAbsValue()",
				"",
				"",
				err)
	}

	lenDecSepRunes := len(nsFloat.fracElement.decimalSeparatorRunes)

	decSepRunes := make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {
		decSepRunes[i] = nsFloat.fracElement.decimalSeparatorRunes[i]
	}

	return intRunes, fracRunes, decSepRunes, nil
}

// GetFracElementFloatDto returns a clone of the host's fractional
// element.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *NumStrFracDto
// Returns a clone of the fractional element on success, or a
// newly created, invalid NumStrFracDto if the receiver is nil or
// the fractional element is nil.
func (nsFloat *NumStrFloatDto) GetFracElementFloatDto() *NumStrFracDto {

	if nsFloat == nil {
		return new(NumStrFracDto).NewNumStrFracDto()
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()

		return new(NumStrFracDto).NewNumStrFracDto()
	}

	return nsFloat.fracElement.CloneNoError()
}

// GetIntElementFloatDto returns a clone of the host's integer
// element.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// Returns a clone of the integer element on success, or a
// newly created, invalid NumStrIntDto if the receiver is nil or
// the integer element is nil.
func (nsFloat *NumStrFloatDto) GetIntElementFloatDto() *NumStrIntDto {

	if nsFloat == nil {
		return new(NumStrIntDto).NewNumStrIntDto()
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()

		return new(NumStrIntDto).NewNumStrIntDto()
	}

	return nsFloat.intElement.CloneNoError()
}

// GetNumFractionalDigits returns the number of fractional digits
// in the host floating point number.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// uint, error
// Returns the number of fractional digits on success, or 0 and an
// error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetNumFractionalDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumFractionalDigits()")

	if nsFloat == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.fracElement.numFractionalDigits, nil
}

// GetNumIntegerDigits returns the number of integer digits in the
// host floating point number.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// uint, error
// Returns the number of integer digits on success, or 0 and an
// error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetNumIntegerDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumIntegerDigits()")

	if nsFloat == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

// GetNumSign returns the numeric sign of the host floating point
// number.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *NumericSignType, error
// Returns a NumericSignType on success, or an invalid
// NumericSignType and an error if the receiver is nil or the
// object is invalid.
func (nsFloat *NumStrFloatDto) GetNumSign() (numSignType *NumericSignType, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumSign()")

	if nsFloat == nil {
		return new(NumericSignType), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	numSignType = new(NumericSignType)

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return numSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloat.numericSign.IsNegative() {
		numSignType.SetNegativeSign()
	} else if nsFloat.numericSign.IsPositive() {
		numSignType.SetPositiveSign()
	} else {
		numSignType.SetInvalidNumericSign()
	}

	return numSignType, nil
}

// GetSignedFloatNumStr returns the signed floating point number as
// a string.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// string, error
// Returns the signed number string on success, or an empty string
// and an error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetSignedFloatNumStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetSignedFloatNumStr()")

	if nsFloat == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	baseStr := string(nsFloat.intElement.intDigitsAbsValueRunes) +
		string(nsFloat.fracElement.decimalSeparatorRunes) +
		string(nsFloat.fracElement.fracDigitsAbsValueRunes)

	if nsFloat.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

// GetThousandsSeparatorStr returns the thousands separator of the
// host floating point number as a string.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// string, error
// Returns the thousands separator string on success, or an empty
// string and an error if the receiver is nil or the object is
// invalid.
func (nsFloat *NumStrFloatDto) GetThousandsSeparatorStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetThousandsSeparatorStr()")

	if nsFloat == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	return string(nsFloat.intElement.thousandsSeparatorRunes), nil
}

// IsValidNoError reports whether the host NumStrFloatDto object
// is in a valid state.
//
// If the host NumStrFloatDto object evaluates as 'valid', it is:
//
//   - Properly initialized
//
//   - Carrying a valid 'intElement' (NumStrIntDto) member object
//
//   - Carrying a valid 'fracElement' (NumStrFracDto) member object
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.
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
func (nsFloat *NumStrFloatDto) IsValidNoError() bool {

	if nsFloat == nil {
		return false
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	isValid, err := new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host NumStrFloatDto object
// is in a valid state.  This method differs from method
// IsValidNoError() in that this method returns a boolean value of
// 'false' plus an error identifying the defect which triggered
// the invalid status.
//
// The host NumStrFloatDto object is judged 'valid' when it is:
//
//   - Properly initialized
//
//   - Carrying a valid 'intElement' (NumStrIntDto) member object
//
//   - Carrying a valid 'fracElement' (NumStrFracDto) member object
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, a boolean value of 'false' plus a non-nil error is
// returned.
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
func (nsFloat *NumStrFloatDto) IsValidOnError() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"IsValidOnError()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	return new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)
}

// ValueIsZero reports whether the host floating point number is
// zero.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the value is zero; otherwise 'false'.  Returns
// 'false' and an error if the receiver is nil or the object is
// invalid.
func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsZero()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.valueIsZero, nil
}

// ValueIsPlusOne reports whether the host floating point number is
// plus one.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the value is plus one; otherwise 'false'.
// Returns 'false' and an error if the receiver is nil or the
// object is invalid.
func (nsFloat *NumStrFloatDto) ValueIsPlusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsPlusOne()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.valueIsPlusOne, nil
}

// ValueIsMinusOne reports whether the host floating point number is
// minus one.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the value is minus one; otherwise 'false'.
// Returns 'false' and an error if the receiver is nil or the
// object is invalid.
func (nsFloat *NumStrFloatDto) ValueIsMinusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsMinusOne()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.valueIsMinusOne, nil
}

// HasLeadingMinusSign reports whether the host floating point
// number has a leading minus sign.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the number has a leading minus sign; otherwise
// 'false'.  Returns 'false' and an error if the receiver is nil or
// the object is invalid.
func (nsFloat *NumStrFloatDto) HasLeadingMinusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"HasLeadingMinusSign()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.hasLeadingMinusSign, nil
}

// LeadingAndTrailingParenSigns reports whether the host floating
// point number has both leading and trailing parenthesis signs.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the number has both parenthesis signs;
// otherwise 'false'.  Returns 'false' and an error if the receiver
// is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) LeadingAndTrailingParenSigns() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"LeadingAndTrailingParenSigns()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.hasLeadingAndTrailingParenSigns, nil
}

// IsNegativeValue reports whether the host floating point number is
// negative.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool, error
// Returns 'true' if the value is negative; otherwise 'false'.
// Returns 'false' and an error if the receiver is nil or the
// object is invalid.
func (nsFloat *NumStrFloatDto) IsNegativeValue() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"IsNegativeValue()")

	if nsFloat == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.numericSign.IsNegative(), nil
}

// NewNumStrFloatDto creates and returns a pointer to a newly
// allocated NumStrFloatDto object initialized to an invalid state.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *NumStrFloatDto
// Returns a pointer to a newly allocated NumStrFloatDto object in
// an invalid state.
func (nsFloat *NumStrFloatDto) NewNumStrFloatDto() *NumStrFloatDto {

	newNumStrFloatDto := new(NumStrFloatDto)

	new(numStrFloatUtil060).setInvalid(newNumStrFloatDto)

	return newNumStrFloatDto
}

// NormalizeRawNumStrWithReqFracDigits normalizes a raw floating
// point number string, ensuring the fractional component contains
// at least the required number of fractional digits.
//
// Input Parameters
// ----------------
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// Return Parameters
// -----------------
//
// string, *NumericSignType, error
// Returns the normalized number string, the numeric sign, and a
// non-nil error if the receiver is nil or an operation fails.
func (nsFloat *NumStrFloatDto) NormalizeRawNumStrWithReqFracDigits(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) (string, *NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NormalizeRawNumStrWithReqFracDigits()")

	if nsFloat == nil {
		return "", new(NumericSignType), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	return new(numStrFloatUtil020).normalizeRawNumStrWithReqFracDigits(rawNumStr, decimalSeparatorStr, requiredFracDigits)
}

// NormalizeSetNumStrFloatDto normalizes a raw floating point number
// string and stores the result on the host.
//
// Input Parameters
// ----------------
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the input is invalid, or the underlying set
// operation fails.
func (nsFloat *NumStrFloatDto) NormalizeSetNumStrFloatDto(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NormalizeSetNumStrFloatDto()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	baseNumStr, numSignType, err := new(numStrFloatUtil020).normalizeRawNumStrWithReqFracDigits(rawNumStr, decimalSeparatorStr, requiredFracDigits)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil020",
			"normalizeRawNumStrWithReqFracDigits()",
			"",
			"",
			err)
	}

	if numSignType == nil {
		return errGenericCfg.GetErrorNativeToFunction(
			"numSignType", "", "", "",
			"Returned nil NumericSignType",
			"Error: Returned a nil NumericSignType")
	}

	if numSignType.IsNegative() {
		baseNumStr = "-" + baseNumStr
	}

	err = new(numStrFloatUtil030).setNumStrFloat(nsFloat, baseNumStr, decimalSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil030",
			"setNumStrFloat()",
			"",
			"",
			err)
	}

	return nil
}

// NumIntegerDigits returns the number of integer digits in the
// host floating point number.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// uint, error
// Returns the number of integer digits on success, or 0 and an
// error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NumIntegerDigits()")

	if nsFloat == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

// SetDecimalSeparator sets the decimal separator for the host
// floating point number.
//
// Input Parameters
// ----------------
//
// decimalSeparatorStr string
// The decimal separator string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the separator string is empty, or the
// underlying set operation fails.
func (nsFloat *NumStrFloatDto) SetDecimalSeparator(decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetDecimalSeparator()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if decimalSeparatorStr == "" {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloat.fracElement.SetDecimalSeparatorStr(decimalSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetDecimalSeparatorStr()",
			"",
			"",
			err)
	}

	return nil
}

// SetFractionalPart sets the host's fractional element.
//
// Input Parameters
// ----------------
//
// fractionalPart *NumStrFracDto
// The fractional element to assign to the host.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the fractional part is nil, or the
// post-assignment validation fails.
func (nsFloat *NumStrFloatDto) SetFractionalPart(fractionalPart *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetFractionalPart()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if fractionalPart == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"fractionalPart", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'fractionalPart' is a nil pointer")
	}

	isValid, err := fractionalPart.IsValidOnError()

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"IsValidOnError()",
			"Fractional part is invalid",
			"",
			err)
	}

	nsFloat.fracElement = fractionalPart

	if nsFloat.intElement != nil {
		nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

		if err != nil {
			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"",
				"",
				err)
		}
	}

	return nil
}

// SetIntegerPart sets the host's integer element.
//
// Input Parameters
// ----------------
//
// integerPart *NumStrIntDto
// The integer element to assign to the host.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the integer part is nil, or the
// post-assignment validation fails.
func (nsFloat *NumStrFloatDto) SetIntegerPart(integerPart *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetIntegerPart()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"integerPart", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'integerPart' is a nil pointer")
	}

	isValid, err := integerPart.IsValidOnError()

	if !isValid {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"Integer part is invalid",
			"",
			err)
	}

	nsFloat.intElement = integerPart

	if nsFloat.fracElement != nil {
		nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

		if err != nil {
			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"",
				"",
				err)
		}
	}

	return nil
}

// SetIntegerFractionalParts sets both the host's integer and
// fractional elements.
//
// Input Parameters
// ----------------
//
// integerPart *NumStrIntDto
// The integer element to assign to the host.
//
// fractionalPart *NumStrFracDto
// The fractional element to assign to the host.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, either part is nil or invalid, or the
// post-assignment validation fails.
func (nsFloat *NumStrFloatDto) SetIntegerFractionalParts(integerPart *NumStrIntDto, fractionalPart *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetIntegerFractionalParts()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"integerPart", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'integerPart' is a nil pointer")
	}

	if fractionalPart == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"fractionalPart", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'fractionalPart' is a nil pointer")
	}

	_, err := integerPart.IsValidOnError()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"IsValidOnError()",
			"Integer part is invalid",
			"",
			err)
	}

	_, err = fractionalPart.IsValidOnError()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"IsValidOnError()",
			"Fractional part is invalid",
			"",
			err)
	}

	nsFloat.intElement = integerPart

	nsFloat.fracElement = fractionalPart

	_, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	return nil
}

// SetInvalid places the host NumStrFloatDto object into an invalid
// state by resetting its internal member variables.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil or the underlying invalidation operation fails.
func (nsFloat *NumStrFloatDto) SetInvalid() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetInvalid()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	err := new(numStrFloatUtil060).setInvalid(nsFloat)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil060",
			"setInvalid()",
			"",
			"",
			err)
	}

	return nil
}

// SetNumStrFloat parses a base number string and stores the result
// on the host.
//
// Input Parameters
// ----------------
//
// baseStr string
// The base number string to parse.
//
// decimalSeparatorStr string
// The decimal separator string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil or the underlying set operation fails.
func (nsFloat *NumStrFloatDto) SetNumStrFloat(baseStr string, decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetNumStrFloat()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	err := new(numStrFloatUtil030).setNumStrFloat(nsFloat, baseStr, decimalSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil030",
			"setNumStrFloat()",
			"",
			"",
			err)
	}

	return nil
}

// SetThousandsSeparator sets the thousands separator for the host
// floating point number.
//
// Input Parameters
// ----------------
//
// thousandsSeparatorStr string
// The thousands separator string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil or the underlying set operation fails.
func (nsFloat *NumStrFloatDto) SetThousandsSeparator(thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetThousandsSeparator()")

	if nsFloat == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloat.intElement.SetThousandsSeparatorStr(thousandsSeparatorStr)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetThousandsSeparatorStr()",
			"",
			"",
			err)
	}

	return nil
}
