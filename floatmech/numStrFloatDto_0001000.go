package floatmech

import (
	"errors"
	"fmt"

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

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloat.fracElement.ExtendFracDigitsWithZero(deltaExtension)

	if err != nil {
		return fmt.Errorf("NumStrFloatDto ExtendFracDigitsWithZero:\n %w", err)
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

	if nsFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	return string(nsFloat.intElement.intDigitsAbsValueRunes) +
			string(nsFloat.fracElement.decimalSeparatorRunes) +
			string(nsFloat.fracElement.fracDigitsAbsValueRunes),
		nil
}

func (nsFloat *NumStrFloatDto) GetAbsValueFloatNumRunes() (intRunes, fracRunes, decimalSeparatorRunes []rune, err error) {

	if nsFloat == nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	intRunes, err = nsFloat.intElement.GetIntNumRunesAbsValue()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	fracRunes, err = nsFloat.fracElement.GetFracNumRunesAbsValue()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	lenDecSepRunes := len(nsFloat.fracElement.decimalSeparatorRunes)

	decSepRunes := make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {
		decSepRunes[i] = nsFloat.fracElement.decimalSeparatorRunes[i]
	}

	return intRunes, fracRunes, decSepRunes, nil
}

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

func (nsFloat *NumStrFloatDto) GetNumFractionalDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.fracElement.numFractionalDigits, nil
}

func (nsFloat *NumStrFloatDto) GetNumIntegerDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

func (nsFloat *NumStrFloatDto) GetNumSign() (numSignType *NumericSignType, err error) {

	if nsFloat == nil {

		return new(NumericSignType), errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	numSignType = new(NumericSignType)

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return numSignType, err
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

func (nsFloat *NumStrFloatDto) GetSignedFloatNumStr() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
	}

	baseStr := string(nsFloat.intElement.intDigitsAbsValueRunes) +
		string(nsFloat.fracElement.decimalSeparatorRunes) +
		string(nsFloat.fracElement.fracDigitsAbsValueRunes)

	if nsFloat.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

func (nsFloat *NumStrFloatDto) GetThousandsSeparatorStr() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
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

func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsZero, nil
}

func (nsFloat *NumStrFloatDto) ValueIsPlusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsPlusOne, nil
}

func (nsFloat *NumStrFloatDto) ValueIsMinusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsMinusOne, nil
}

func (nsFloat *NumStrFloatDto) HasLeadingMinusSign() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.hasLeadingMinusSign, nil
}

func (nsFloat *NumStrFloatDto) LeadingAndTrailingParenSigns() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.hasLeadingAndTrailingParenSigns, nil
}

func (nsFloat *NumStrFloatDto) IsNegativeValue() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.numericSign.IsNegative(), nil
}

func (nsFloat *NumStrFloatDto) NewNumStrFloatDto() *NumStrFloatDto {

	newNumStrFloatDto := new(NumStrFloatDto)

	_ = new(numStrFloatUtil060).setInvalid(newNumStrFloatDto)

	return newNumStrFloatDto
}

func (nsFloat *NumStrFloatDto) NormalizeRawNumStrWithReqFracDigits(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) (string, *NumericSignType, error) {

	if nsFloat == nil {
		return "", new(NumericSignType), errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	return new(numStrFloatUtil020).normalizeRawNumStrWithReqFracDigits(rawNumStr, decimalSeparatorStr, requiredFracDigits)
}

func (nsFloat *NumStrFloatDto) NormalizeSetNumStrFloatDto(rawNumStr string, decimalSeparatorStr string, requiredFracDigits uint) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	baseNumStr, numSignType, err := new(numStrFloatUtil020).normalizeRawNumStrWithReqFracDigits(rawNumStr, decimalSeparatorStr, requiredFracDigits)

	if err != nil {

		return fmt.Errorf("NumStrFloatDto.NormalizeSetNumStrFloatDto()\n"+
			"Error returned while normalizing input parameter 'rawNumStr'\n"+
			"'rawNumStr' = %s\n"+
			"Error: %s", rawNumStr, err.Error())

	}

	if numSignType == nil {
		return errors.New("NumStrFloatDto.NormalizeSetNumStrFloatDto()\n" +
			"Returned a nil NumericSignType")
	}

	if numSignType.IsNegative() {
		baseNumStr = "-" + baseNumStr
	}

	return new(numStrFloatUtil030).setNumStrFloat(nsFloat, baseNumStr, decimalSeparatorStr)
}

func (nsFloat *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

func (nsFloat *NumStrFloatDto) SetDecimalSeparator(decimalSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if decimalSeparatorStr == "" {
		return errors.New("NumStrFloatDto.SetDecimalSeparator()\n" +
			"Input parameter 'decimalSeparatorStr' is an empty string\n")
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	return nsFloat.fracElement.SetDecimalSeparatorStr(decimalSeparatorStr)
}

func (nsFloat *NumStrFloatDto) SetFractionalPart(fractionalPart *NumStrFracDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if fractionalPart == nil {
		return errors.New("error: fractionalPart object is invalid")
	}

	isValid, err := fractionalPart.IsValidOnError()

	if !isValid {
		return fmt.Errorf("error: fractionalPart object is invalid\n"+
			"fractionalPart Error: %s\n", err)
	}

	nsFloat.fracElement = fractionalPart

	if nsFloat.intElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetIntegerPart(integerPart *NumStrIntDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errors.New("error: integerPart	 object is invalid")
	}

	isValid, err := integerPart.IsValidOnError()

	if !isValid {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	if nsFloat.fracElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetIntegerFractionalParts(integerPart *NumStrIntDto, fractionalPart *NumStrFracDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errors.New("error: integerPart	object is invalid\n" +
			"integerPart is a nil pointer\n")
	}

	if fractionalPart == nil {
		return errors.New("error: fractionalPart	object is invalid.\n" +
			"fractionalPart is a nil pointer\n")
	}

	_, err := integerPart.IsValidOnError()

	if err != nil {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	_, err = fractionalPart.IsValidOnError()

	if err != nil {
		return fmt.Errorf("error: Input parameter 'fractionalPart' is invalid\n"+
			"fractionalPart.Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	nsFloat.fracElement = fractionalPart

	_, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloat)

	return err
}

func (nsFloat *NumStrFloatDto) SetInvalid() {

	if nsFloat == nil {

		return
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	_ = new(numStrFloatUtil060).setInvalid(nsFloat)

	return
}

func (nsFloat *NumStrFloatDto) SetNumStrFloat(baseStr string, decimalSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	return new(numStrFloatUtil030).setNumStrFloat(nsFloat, baseStr, decimalSeparatorStr)
}

func (nsFloat *NumStrFloatDto) SetThousandsSeparator(thousandsSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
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
		return fmt.Errorf("NumStrFloatDto.SetThousandsSeparator()\n"+
			"Error: %s", err.Error())

	}

	return nil
}
