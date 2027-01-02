package floatmech

import (
	"errors"
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumStrFloatDto is a data transfer object designed to orchestrate
// parsing and storage of number strings containing floating point
// values. The parsed number string components are stored internally
// in two separate rune arrays containing the integer and fractional
// numeric digit characters which together, comprise the original
// floating point numerical value.
//
// This storage architecture facilitates conversion of the numerical
// digit characters to various floating point numerical formats for
// use in mathematical calculations.
//
// Integer numerical digit characters are stored internally in an
// instance of type [NumStrIntDto].
//
// Fractional numerical digit characters are stored internally in an
// instance of type [NumStrFracDto].
//
// Other internal member variables track the number sign, zero or
// one values, validity, populated state, and the valid number
// symbols - plus, minus, and leading and trailing parentheses '()',
// if present in the original number string.
type NumStrFloatDto struct {
	mu              orderedFloatMechMutex
	isValid         bool
	numType         *NumericValueType
	numericSign     *NumericSignType
	intElement      *NumStrIntDto
	fracElement     *NumStrFracDto
	valueIsZero     bool
	valueIsPlusOne  bool
	valueIsMinusOne bool
	numStrSymbols   *NumStrNumSymbolDto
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
func (nsFloatDto *NumStrFloatDto) CloneNoError() *NumStrFloatDto {

	invalidNumStrFloatDto := new(NumStrFloatDto)

	new(numStrFloatUtil090).setInvalidNumStrFloatDto(invalidNumStrFloatDto)

	if nsFloatDto == nil {
		return invalidNumStrFloatDto
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	newNumStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	err := new(numStrFloatUtil080).cloneInto(nsFloatDto, newNumStrFloatDto)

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
func (nsFloatDto *NumStrFloatDto) CloneOnError() (*NumStrFloatDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CloneOnError()")

	if nsFloatDto == nil {
		return &NumStrFloatDto{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: 'nsFloat' pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	newNumStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	err := new(numStrFloatUtil080).cloneInto(nsFloatDto, newNumStrFloatDto)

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
func (nsFloatDto *NumStrFloatDto) CopyIn(sourceNumStrFloatDto *NumStrFloatDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CopyIn()")

	if nsFloatDto == nil {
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

	if sourceNumStrFloatDto == nsFloatDto {
		return err
	}

	lockFuncPtr := new(numStrFloatUtil070)

	err2 := lockFuncPtr.lockPairNumStrFloatDtoTypes(nsFloatDto, sourceNumStrFloatDto)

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
		unlockErr = lockFuncPtr.unlockPairNumStrFloatDtoTypes(nsFloatDto, sourceNumStrFloatDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFloatUtil080).cloneInto(sourceNumStrFloatDto, nsFloatDto)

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
func (nsFloatDto *NumStrFloatDto) CopyOut(destinationNumStrFloatDto *NumStrFloatDto) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"CopyOut()")

	if nsFloatDto == nil {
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

	if destinationNumStrFloatDto == nsFloatDto {
		return err
	}

	lockFuncPtr := new(numStrFloatUtil070)

	err2 := lockFuncPtr.lockPairNumStrFloatDtoTypes(nsFloatDto, destinationNumStrFloatDto)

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
		unlockErr = lockFuncPtr.unlockPairNumStrFloatDtoTypes(nsFloatDto, destinationNumStrFloatDto)
		err = errors.Join(err, unlockErr)
	}()

	err2 = new(numStrFloatUtil080).cloneInto(nsFloatDto, destinationNumStrFloatDto)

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
// fractional part of the floating point number string value. This is
// useful when normalizing a value to a fixed number of decimal places.
// A nil fractional element is initialized to a new default instance
// before delegating to the underlying NewNumStrFracDto.
//
// # Input Parameters
//
// deltaExtension uint
// The number of zero digits to append to the fractional part of
// the floating point number.
//
// # Return Parameters
//
// error
// Returns nil on success, or a wrapped error if the fractional
// element cannot be extended.
func (nsFloatDto *NumStrFloatDto) ExtendFracDigitsWithZero(deltaExtension uint) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ExtendFracDigitsWithZero()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if nsFloatDto.fracElement == nil {
		nsFloatDto.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloatDto.fracElement.ExtendFracDigitsWithZero(deltaExtension)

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

// GetAbsValFloatNumStr returns the absolute value (unsigned) of the
// stored floating point number as a string. The result is formed by
// concatenating the integer digit absolute value, the decimal
// separator, and the fractional digit absolute value, with no leading
// sign. A valid NumStrFloatDto is required. A nil receiver or an
// invalid object returns an error.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// The unsigned number string representing the absolute value of the
// floating point number stored by the host NumStrFloatDto instance.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValFloatNumStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValFloatNumStr()")

	if nsFloatDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if !nsFloatDto.isValid {
		return "", errGenericCfg.GetErrorNativeToFunction(
			"", "", "", "",
			"Host NumStrFloatDto object is invalid",
			"Error: NumStrFloatDto object is invalid")
	}

	return string(nsFloatDto.intElement.intDigitsAbsValueRunes) +
			string(nsFloatDto.fracElement.decimalSeparatorRunes) +
			string(nsFloatDto.fracElement.fracDigitsAbsValueRunes),
		nil
}

// GetAbsValueFloatNumRunes returns the absolute value of the host
// floating point number as three separate rune slices: the integer
// digits, the fractional digits, and the decimal separator.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// intRunes []rune
// The integer digit absolute value rune slice.
//
// fracRunes []rune
// The fractional digit absolute value rune slice.
//
// decimalSeparatorRunes []rune
// The decimal separator rune slice.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValueFloatNumRunes() (intRunes, fracRunes, decimalSeparatorRunes []rune, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValueFloatNumRunes()")

	if nsFloatDto == nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nsFloat", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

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

	if nsFloatDto.isValid == false {

		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
				"Host NumStrFloatDto (nsFloatDto) is invalid",
				err)

	}

	intRunes, err = nsFloatDto.intElement.GetIntNumRunesAbsValue()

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

	fracRunes, err = nsFloatDto.fracElement.GetFracNumRunesAbsValue()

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

	lenDecSepRunes := len(nsFloatDto.fracElement.decimalSeparatorRunes)

	decSepRunes := make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {
		decSepRunes[i] = nsFloatDto.fracElement.decimalSeparatorRunes[i]
	}

	return intRunes, fracRunes, decSepRunes, nil
}

// GetAbsValueFractionRunes returns the fraction digits formatted as
// a rune array along with the decimal separator character, or
// characters, formatted as a rune array.
//
// If the host NumStrFloatDto instance is invalid, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// absFracRunes []rune
// The fraction digits of the host floating point number formatted as
// a rune array expressed as an absolute value.
//
// decimalSeparator []rune
// The character or characters comprising the original decimal separator
// formatted as a rune array.
//
// error
// Returns an error if the host NumStrFloatDto object is invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValueFractionRunes() (
	absValueFracRunes []rune,
	decimalSeparatorRunes []rune,
	err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValFractionRunes()")

	absValueFracRunes = make([]rune, 0)

	decimalSeparatorRunes = make([]rune, 0)

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

		return absValueFracRunes, decimalSeparatorRunes, err
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	absValueFracRunes, decimalSeparatorRunes, err =
		new(numStrFloatUtil020).getAbsValueFractionRunes(
			nsFloatDto,
			"Host NumStrFloatDto (nsFloatDto)")

	if err != nil {

		return absValueFracRunes, decimalSeparatorRunes,
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil020",
				"getAbsValueFractionRunes()",
				"",
				"",
				err)
	}

	return absValueFracRunes, decimalSeparatorRunes, err
}

// GetAbsValueFractionString returns the absolute value fraction
// digits of the host floating point number formatted as a string
// along with the decimal separator character or characters, also
// formatted as a string.
//
// The fraction digits are returned expressed as an absolute value.
// The original decimal separator characters are returned alongside
// the fraction digits so callers can reconstruct the complete
// numeric string if desired.
//
// If the host NumStrFloatDto instance is invalid, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// absValueFractionStr string
// The fraction digits of the host floating point number formatted
// as a string expressed as an absolute value.
//
// decimalSeparatorStr string
// The character or characters comprising the original decimal
// separator formatted as a string.
//
// error
// Returns an error if the host NumStrFloatDto object is invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValueFractionString() (
	absValueFractionStr string,
	decimalSeparatorStr string,
	err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValFractionRunes()")

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloatDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFloatDto' is 'nil'")

		return absValueFractionStr, decimalSeparatorStr, err
	}

	var absValueFracRunes []rune

	var decimalSeparatorRunes []rune

	absValueFracRunes, decimalSeparatorRunes, err =
		new(numStrFloatUtil020).getAbsValueFractionRunes(
			nsFloatDto,
			"Host NumStrFloatDto (nsFloatDto)")

	if err != nil {

		return absValueFractionStr, decimalSeparatorStr,
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil020",
				"getAbsValueFractionRunes()",
				"",
				"",
				err)
	}

	absValueFractionStr = string(absValueFracRunes)
	decimalSeparatorStr = string(decimalSeparatorRunes)

	return absValueFractionStr, decimalSeparatorStr, err
}

// GetAbsValueIntegerRunes returns the absolute value integer digits
// of the host floating point number formatted as a rune array along
// with the thousands separator character or characters, also formatted
// as a rune array.
//
// The integer digits are returned expressed as an absolute value.
// The original thousands separator characters are returned alongside
// the integer digits so callers can reconstruct the complete numeric
// string if desired.
//
// If the host NumStrFloatDto instance is invalid, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// absValueIntegerRunes []rune
// The integer digits of the host floating point number formatted as
// a rune array expressed as an absolute value.
//
// thousandsSeparatorRunes []rune
// The character or characters comprising the original thousands
// separator formatted as a rune array.
//
// error
// Returns an error if the host NumStrFloatDto object is invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValueIntegerRunes() (
	absValueIntegerRunes []rune,
	thousandsSeparatorRunes []rune,
	err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValueIntegerRunes()")

	absValueIntegerRunes = make([]rune, 0)

	thousandsSeparatorRunes = make([]rune, 0)

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloatDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFloatDto' is 'nil'")

		return absValueIntegerRunes, thousandsSeparatorRunes, err
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	absValueIntegerRunes, thousandsSeparatorRunes, err =
		new(numStrFloatUtil020).getAbsValueIntegerRunes(
			nsFloatDto,
			"Host NumStrFloatDto (nsFloatDto)")

	if err != nil {

		return absValueIntegerRunes, thousandsSeparatorRunes,
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil020",
				"getAbsValueIntegerRunes()",
				"",
				"",
				err)
	}

	return absValueIntegerRunes, thousandsSeparatorRunes, err
}

// GetAbsValueIntegerStr returns the absolute value integer digits
// of the host floating point number formatted as a string along
// with the thousands separator character or characters, also
// formatted as a string.
//
// The integer digits are returned expressed as an absolute value.
// The original thousands separator characters are returned alongside
// the integer digits so callers can reconstruct the complete numeric
// string if desired.
//
// If the host NumStrFloatDto instance is invalid, an error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// absValueIntegerStr string
// The integer digits of the host floating point number formatted
// as a string expressed as an absolute value.
//
// thousandsSeparatorStr string
// The character or characters comprising the original thousands
// separator formatted as a string.
//
// error
// Returns an error if the host NumStrFloatDto object is invalid.
func (nsFloatDto *NumStrFloatDto) GetAbsValueIntegerStr() (
	absValueIntegerStr string,
	thousandsSeparatorStr string,
	err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetAbsValueIntegerRunes()")

	var absValueIntegerRunes []rune

	var thousandsSeparatorRunes []rune

	if nsFloatDto == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloatDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFloatDto' is 'nil'")

		return absValueIntegerStr, thousandsSeparatorStr, err
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	absValueIntegerRunes, thousandsSeparatorRunes, err =
		new(numStrFloatUtil020).getAbsValueIntegerRunes(
			nsFloatDto,
			"Host NumStrFloatDto (nsFloatDto)")

	if err != nil {

		return absValueIntegerStr, thousandsSeparatorStr,
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil020",
				"getAbsValueIntegerRunes()",
				"",
				"",
				err)
	}

	absValueIntegerStr = string(absValueIntegerRunes)
	thousandsSeparatorStr = string(thousandsSeparatorRunes)

	return absValueIntegerStr, thousandsSeparatorStr, err
}

// GetFracElementFloatDto returns a clone of the host's fractional
// element.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFracDto
// Returns a clone of the fractional element on success, or a
// newly created, invalid NumStrFracDto if the receiver is nil or
// the fractional element is nil.
func (nsFloatDto *NumStrFloatDto) GetFracElementFloatDto() *NumStrFracDto {

	if nsFloatDto == nil {
		return new(NumStrFracDto).NewNumStrFracDto()
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if nsFloatDto.fracElement == nil {
		nsFloatDto.fracElement = new(NumStrFracDto).NewNumStrFracDto()

		return new(NumStrFracDto).NewNumStrFracDto()
	}

	return nsFloatDto.fracElement.CloneNoError()
}

// GetIntElementFloatDto returns a clone of the host's integer
// element.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrIntDto
// Returns a clone of the integer element on success, or a
// newly created, invalid NumStrIntDto if the receiver is nil or
// the integer element is nil.
func (nsFloatDto *NumStrFloatDto) GetIntElementFloatDto() *NumStrIntDto {

	if nsFloatDto == nil {
		return new(NumStrIntDto).NewNumStrIntDto()
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if nsFloatDto.intElement == nil {
		nsFloatDto.intElement = new(NumStrIntDto).NewNumStrIntDto()

		return new(NumStrIntDto).NewNumStrIntDto()
	}

	return nsFloatDto.intElement.CloneNoError()
}

// GetNumFractionalDigits returns the number of fractional digits
// in the host floating point number.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// uint
// The number of fractional digits.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetNumFractionalDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumFractionalDigits()")

	if nsFloatDto == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.fracElement.numFractionalDigits, nil
}

// GetNumIntegerDigits returns the number of integer digits in the
// host floating point number.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// uint
// The number of integer digits.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetNumIntegerDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumIntegerDigits()")

	if nsFloatDto == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.intElement.numIntegerDigits, nil
}

// GetNumSign returns the numeric sign of the host floating point
// number.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericSignType
// A NumericSignType clone of the host's numeric sign.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetNumSign() (numSignType *NumericSignType, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetNumSign()")

	if nsFloatDto == nil {
		return new(NumericSignType), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	numSignType = new(NumericSignType)

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return numSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return numSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	if nsFloatDto.numericSign.IsNegative() {
		numSignType.SetNegativeSign()
	} else if nsFloatDto.numericSign.IsPositive() {
		numSignType.SetPositiveSign()
	} else {
		numSignType.SetInvalidNumericSign()
	}

	return numSignType, nil
}

// GetSignedFloatNumStr returns the signed floating point number as
// a string.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// The signed number string.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetSignedFloatNumStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetSignedFloatNumStr()")

	if nsFloatDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	baseStr := string(nsFloatDto.intElement.intDigitsAbsValueRunes) +
		string(nsFloatDto.fracElement.decimalSeparatorRunes) +
		string(nsFloatDto.fracElement.fracDigitsAbsValueRunes)

	if nsFloatDto.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

// GetThousandsSeparatorStr returns the thousands separator of the
// host floating point number as a string.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// The thousands separator string.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) GetThousandsSeparatorStr() (string, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"GetThousandsSeparatorStr()")

	if nsFloatDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	if nsFloatDto.intElement == nil {
		nsFloatDto.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	return string(nsFloatDto.intElement.thousandsSeparatorRunes), nil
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
func (nsFloatDto *NumStrFloatDto) IsValidNoError() bool {

	if nsFloatDto == nil {
		return false
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	isValid, err := new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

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
func (nsFloatDto *NumStrFloatDto) IsValidOnError() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"IsValidOnError()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	return new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)
}

// ValueIsZero reports whether the host floating point number is
// zero.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the floating point value is zero.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) ValueIsZero() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsZero()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.valueIsZero, nil
}

// ValueIsPlusOne reports whether the host floating point number is
// plus one.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the floating point value is plus one.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) ValueIsPlusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsPlusOne()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.valueIsPlusOne, nil
}

// ValueIsMinusOne reports whether the host floating point number is
// minus one.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the floating point value is minus one.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) ValueIsMinusOne() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"ValueIsMinusOne()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.valueIsMinusOne, nil
}

// HasLeadingMinusSign reports whether the host floating point
// number has a leading minus sign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the number has a leading minus sign.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) HasLeadingMinusSign() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"HasLeadingMinusSign()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	var hasLeadingMinusSign bool

	hasLeadingMinusSign, err = nsFloatDto.numStrSymbols.GetHasLeadingMinusSign()

	if err != nil {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingMinusSign()",
			"nsFloatDto.numStrSymbols.GetHasLeadingMinusSign()",
			"",
			err)
	}

	return hasLeadingMinusSign, nil
}

// HasLeadingAndTrailingParenSigns reports whether the host floating
// point number has both leading and trailing parenthesis signs.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the number has both parenthesis signs.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) HasLeadingAndTrailingParenSigns() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"HasLeadingAndTrailingParenSigns()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	var hasLeadingAndTrailingParenSigns bool

	hasLeadingAndTrailingParenSigns, err =
		nsFloatDto.numStrSymbols.GetHasLeadingTrailingParenSigns()

	if err != nil {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrNumSymbolDto",
			"GetHasLeadingTrailingParenSigns()",
			"nsFloatDto.numStrSymbols.GetHasLeadingTrailingParenSigns()",
			"",
			err)
	}

	return hasLeadingAndTrailingParenSigns, nil
}

// IsNegativeValue reports whether the host floating point number is
// negative.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Reports whether the floating point value is negative.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) IsNegativeValue() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"IsNegativeValue()")

	if nsFloatDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.numericSign.IsNegative(), nil
}

// NewFromNumStr receives a number string containing a floating point
// value formatted as a string of numeric character digits with
// integer and fractional digit characters separated by a decimal
// separator character or characters. This method then proceeds to
// parse this number string and return a new and fully formatted
// instance of NumStrFloatDto.
//
// # Input Parameters
//
// numStrFloat string
// The number string which will be parsed to extract integer and
// fractional numeric digits used to construct a floating point
// numerical value. An error will be returned under the following
// conditions:
//   - If 'numStrFloat' is an empty string.
//   - If 'numStrFloat' does not contain a decimal separator
//     character as specified by input parameter
//     'decimalSeparatorStr'.
//   - If no valid integer numeric digits are contained in
//     'numStrFloat'.
//   - If no valid fractional numeric digits are contained in
//     'numStrFloat'.
//
// decimalSeparatorStr string
// The decimal separator character or characters used to separate
// integer digits from fractional digits in a floating point number
// string. The USA decimal separator is the period or decimal point
// ('.'). In addition to its use in parsing parameter 'numStrFloat',
// the 'decimalSeparatorStr' will be stored internally for later use
// and inspection. An error will be returned under the following
// conditions:
//   - If 'decimalSeparatorStr' is an empty string.
//   - If 'decimalSeparatorStr' contains more than 5-characters.
//
// thousandsSeparatorStr string
// The character or characters used to separate thousands in
// formatted text output or displays. The USA thousands separator is
// the comma (','). While the 'thousandsSeparatorStr' is not used in
// parsing the number string ('numStrFloat') it stored for later use
// in formatting numerical values for display and is also available
// for inspection. An error will be returned under the following
// conditions:
//   - If 'thousandsSeparatorStr' is an empty string.
//   - If 'thousandsSeparatorStr' contains more than 5-characters.
//
// # Return Parameters
//
// *NumStrFloatDto
// If this method completes successfully, this returned parameter will
// contain a pointer to a valid NumStrFloatDto containing the numerical
// floating point value represented by input parameter 'numStrFloat'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the underlying set operation fails or if any of
// the error conditions cited above are identified.
func (nsFloatDto *NumStrFloatDto) NewFromNumStr(
	numStrFloat string,
	decimalSeparatorStr string,
	thousandsSeparator string) (*NumStrFloatDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NewFromNumStr()")

	newNumStrFloatDto := new(NumStrFloatDto)

	if nsFloatDto == nil {
		return newNumStrFloatDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	err := new(numStrFloatUtil030).setNumStrFloat(newNumStrFloatDto, numStrFloat, decimalSeparatorStr, thousandsSeparator)

	if err != nil {

		return newNumStrFloatDto, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil030",
			"setNumStrFloat()",
			fmt.Sprintf("numStrFloat = %s", numStrFloat),
			"",
			err)
	}

	return newNumStrFloatDto, nil
}

// NewNumStrFloatDto creates and returns a pointer to a newly
// allocated NumStrFloatDto object initialized to an invalid state.
//
// A nil pointer receiver guard is not present and not required by
// this method.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumStrFloatDto
// Returns a pointer to a newly allocated NumStrFloatDto object in
// a valid state with a zero value.
func (nsFloatDto *NumStrFloatDto) NewNumStrFloatDto() *NumStrFloatDto {

	newNumStrFloatDto := new(NumStrFloatDto)

	new(numStrFloatUtil100).setValidAndZeroNumStrFloatDto(newNumStrFloatDto)

	return newNumStrFloatDto
}

// NormalizeRawNumStrWithReqFracDigits normalizes a raw floating
// point number string, ensuring the fractional component contains
// at least the required number of fractional digits.
//
// # Input Parameters
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// thousandsSeparatorStr string
// The character or characters used to separate thousands in
// formatted text output or displays.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// # Return Parameters
//
// string
// The normalized, absolute-value number string.
//
// *NumericSignType
// The numeric sign of the normalized value.
//
// error
// Returns a non-nil error if the receiver is nil or an operation
// fails.
func (nsFloatDto *NumStrFloatDto) NormalizeRawNumStrWithReqFracDigits(
	rawNumStr string,
	decimalSeparatorStr string,
	thousandsSeparatorStr string,
	requiredFracDigits uint) (string, *NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NormalizeRawNumStrWithReqFracDigits()")

	if nsFloatDto == nil {
		return "", new(NumericSignType), errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	normalizedNumStr, numericSignType, err := new(numStrFloatUtil020).
		normalizeRawNumStrWithReqFracDigits(
			rawNumStr, decimalSeparatorStr, thousandsSeparatorStr, requiredFracDigits)

	if err != nil {

		return "", new(NumericSignType),
			errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil020",
				"normalizeRawNumStrWithReqFracDigits()",
				fmt.Sprintf("rawNumStr = \"%s\"\n"+
					"decimalSeparatorStr = \"%s\"\n"+
					"thousandsSeparatorStr = \"%s\"\n"+
					"requiredFracDigits = %d",
					rawNumStr, decimalSeparatorStr, thousandsSeparatorStr, requiredFracDigits),
				"Normalization operation failed",
				err)

	}

	return normalizedNumStr, numericSignType, nil
}

// NormalizeSetNumStrFloatDto normalizes a raw floating point number
// string and stores the result on the host.
//
// # Input Parameters
//
// rawNumStr string
// The raw floating point number string to normalize.
//
// decimalSeparatorStr string
// The decimal separator character sequence used to split
// 'rawNumStr' into its integer and fractional components.
//
// thousandsSeparatorStr string
// The character or characters used to separate thousands in
// formatted text output or displays.
//
// requiredFracDigits uint
// The minimum number of fractional digits required in the
// normalized output.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the input is invalid, or the underlying set
// operation fails.
func (nsFloatDto *NumStrFloatDto) NormalizeSetNumStrFloatDto(
	rawNumStr string,
	decimalSeparatorStr string,
	thousandsSeparatorStr string,
	requiredFracDigits uint) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NormalizeSetNumStrFloatDto()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	baseNumStr, numSignType, err := new(numStrFloatUtil020).
		normalizeRawNumStrWithReqFracDigits(
			rawNumStr, decimalSeparatorStr, thousandsSeparatorStr, requiredFracDigits)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil020",
			"normalizeRawNumStrWithReqFracDigits()",
			fmt.Sprintf("rawNumStr = \"%s\"\n"+
				"decimalSeparatorStr = \"%s\"\n"+
				"thousandsSeparatorStr = \"%s\"\n"+
				"requiredFracDigits = %d",
				rawNumStr, decimalSeparatorStr, thousandsSeparatorStr, requiredFracDigits),
			"Normalization operation failed",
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

	err = new(numStrFloatUtil030).setNumStrFloat(nsFloatDto, baseNumStr, decimalSeparatorStr, thousandsSeparatorStr)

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
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// uint
// The number of integer digits.
//
// error
// Returns an error if the receiver is nil or the object is
// invalid.
func (nsFloatDto *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"NumIntegerDigits()")

	if nsFloatDto == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	var err error

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return 0, errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nsFloatDto.intElement.numIntegerDigits, nil
}

// SetDecimalSeparator sets the decimal separator for the host
// floating point number.
//
// # Input Parameters
//
// decimalSeparatorStr string
// The decimal separator string.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the separator string is empty, or the
// underlying set operation fails.
func (nsFloatDto *NumStrFloatDto) SetDecimalSeparator(decimalSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetDecimalSeparator()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if decimalSeparatorStr == "" {
		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparatorStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparatorStr' is an empty string")
	}

	if nsFloatDto.fracElement == nil {
		nsFloatDto.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloatDto.fracElement.SetDecimalSeparatorStr(decimalSeparatorStr)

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
// # Input Parameters
//
// fractionalPart *NumStrFracDto
// The fractional element to assign to the host.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the fractional part is nil, or the
// post-assignment validation fails.
func (nsFloatDto *NumStrFloatDto) SetFractionalPart(fractionalPart *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetFractionalPart()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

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

	nsFloatDto.fracElement = fractionalPart

	if nsFloatDto.intElement != nil {

		nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

		if err != nil {
			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"",
				"",
				err)
		}

		if nsFloatDto.isValid == false {

			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
				"Host NumStrFloatDto (nsFloatDto) is invalid",
				err)

		}
	}

	return nil
}

// SetIntegerPart sets the host's integer element.
//
// # Input Parameters
//
// integerPart *NumStrIntDto
// The integer element to assign to the host.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the integer part is nil, or the
// post-assignment validation fails.
func (nsFloatDto *NumStrFloatDto) SetIntegerPart(integerPart *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetIntegerPart()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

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

	nsFloatDto.intElement = integerPart

	if nsFloatDto.fracElement != nil {

		nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

		if err != nil {
			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"",
				"",
				err)
		}

		if nsFloatDto.isValid == false {

			return errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatUtil040",
				"isValidOnErrorNumStrFloatDto()",
				"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
				"Host NumStrFloatDto (nsFloatDto) is invalid",
				err)

		}
	}

	return nil
}

// SetIntegerFractionalParts sets both the host's integer and
// fractional elements.
//
// # Input Parameters
//
// integerPart *NumStrIntDto
// The integer element to assign to the host.
//
// fractionalPart *NumStrFracDto
// The fractional element to assign to the host.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, either part is nil or invalid, or the
// post-assignment validation fails.
func (nsFloatDto *NumStrFloatDto) SetIntegerFractionalParts(integerPart *NumStrIntDto, fractionalPart *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetIntegerFractionalParts()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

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

	nsFloatDto.intElement = integerPart

	nsFloatDto.fracElement = fractionalPart

	nsFloatDto.isValid, err = new(numStrFloatUtil040).isValidOnErrorNumStrFloatDto(nsFloatDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"",
			"",
			err)
	}

	if nsFloatDto.isValid == false {

		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrFloatUtil040",
			"isValidOnErrorNumStrFloatDto()",
			"isValidOnErrorNumStrFloatDto(nsFloatDto) == false",
			"Host NumStrFloatDto (nsFloatDto) is invalid",
			err)

	}

	return nil
}

// SetInvalid places the host NumStrFloatDto object into an invalid
// state by resetting its internal member variables.
//
// # Invalid State - Definition
//
// BE ADVISED, creating an instance of NumStrFloatDto in an invalid
// state means that:
// - NumStrFloatDto.isValid = false
// - NumStrFloatDto.numType (NumericValueType) = Invalid
// - NumStrFloatDto.numericSign (NumericSignType) = Invalid
// - NumStrFloatDto.intElement = Invalid
// - NumStrFloatDto.fracElement = Invalid
// - NumStrFloatDto.valueIsZero = false
// - NumStrFloatDto.valueIsPlusOne = false
// - NumStrFloatDto.valueIsMinusOne = false
// - NumStrFloatDto.hasLeadingMinusSign = false
// - NumStrFloatDto.hasLeadingAndTrailingParenSigns = false
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil or the underlying invalidation operation fails.
func (nsFloatDto *NumStrFloatDto) SetInvalid() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetInvalid()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	err := new(numStrFloatUtil060).setInvalid(nsFloatDto)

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

// SetNumStrFloat receives a number string containing a floating
// point value formatted as a string of numeric character digits
// with integer and fractional digit characters separated by a
// decimal separator character or characters. This method then
// proceeds to parse this number string and reconfigure the host
// NumStrFloatDto instance with this new floating point numerical
// value.
//
// # Input Parameters
//
// numStrFloat string
// The number string which will be parsed to extract integer and
// fractional numeric digits used to construct a floating point
// numerical value. An error will be returned under the following
// conditions:
//   - If 'numStrFloat' is an empty string.
//   - If 'numStrFloat' does not contain a decimal separator
//     character as specified by input parameter
//     'decimalSeparatorStr'.
//   - If no valid integer numeric digits are contained in
//     'numStrFloat'.
//   - If no valid fractional numeric digits are contained in
//     'numStrFloat'.
//
// decimalSeparatorStr string
// The decimal separator character or characters used to separate
// integer digits from fractional digits in a floating point number
// string. The USA decimal separator is the period or decimal point
// ('.'). In addition to its use in parsing parameter 'numStrFloat',
// the 'decimalSeparatorStr' will be stored internally for later use
// and inspection. An error will be returned under the following
// conditions:
//   - If 'decimalSeparatorStr' is an empty string.
//   - If 'decimalSeparatorStr' contains more than 5-characters.
//   - If 'decimalSeparatorStr' equals 'thousandsSeparatorStr'
//
// thousandsSeparatorStr string
// The character or characters used to separate thousands in
// formatted text output or displays. The USA thousands separator is
// the comma (','). While the 'thousandsSeparatorStr' is not used in
// parsing the number string ('numStrFloat') it stored for later use
// in formatting numerical values for display and is also available
// for inspection. An error will be returned under the following
// conditions:
//   - If 'thousandsSeparatorStr' is an empty string.
//   - If 'thousandsSeparatorStr' contains more than 5-characters.
//   - If 'thousandsSeparatorStr' equals 'decimalSeparatorStr'
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil, the underlying set operation fails or if any of
// the error conditions cited above are identified.
func (nsFloatDto *NumStrFloatDto) SetNumStrFloat(
	numStrFloat string, decimalSeparatorStr string, thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetNumStrFloat()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	err := new(numStrFloatUtil030).setNumStrFloat(nsFloatDto, numStrFloat, decimalSeparatorStr, thousandsSeparatorStr)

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

// SetThousandsSeparator sets the thousands separator character or
// characters used to separate thousands in number strings formatted
// for display. In the USA the thousands separator is the comma
// character (','). Example: 1,000,000.23
//
// # Input Parameters
//
// thousandsSeparatorStr string
// This string contains the character or characters used to separate
// thousands in number strings formatted for display. In the USA the
// thousands separator is the comma character (',').
// Example: 1,000,000.23
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// receiver is nil or the underlying set operation fails.
func (nsFloatDto *NumStrFloatDto) SetThousandsSeparator(thousandsSeparatorStr string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFloatDto_0001000.go",
		"NumStrFloatDto",
		"SetThousandsSeparator()")

	if nsFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFloat", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsFloatDto.mu.Lock()

	defer nsFloatDto.mu.Unlock()

	if nsFloatDto.intElement == nil {
		nsFloatDto.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloatDto.fracElement == nil {
		nsFloatDto.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	err := nsFloatDto.intElement.SetThousandsSeparatorStr(thousandsSeparatorStr)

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
