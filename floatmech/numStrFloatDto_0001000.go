package floatmech

import (
	"errors"
	"fmt"
	"sync"
)

// NumStrFloatDto is a data transfer object designed to
// describe the elements of a number string representing a
// floating point numeric value.
type NumStrFloatDto struct {
	mu                              sync.Mutex
	isValid                         bool
	numType                         NumericValueType
	numericSign                     NumericSignType
	intElement                      *IntStrElementFloatDto
	decimalSeparator                []rune
	thousandsSeparator              []rune
	fracElement                     *FracStrElementFloatDto
	valueIsZero                     bool
	valueIsPlusOne                  bool
	valueIsMinusOne                 bool
	hasLeadingMinusSign             bool
	hasLeadingAndTrailingParenSigns bool
}

// Clone returns a deep copy of the NumStrFloatDto object. It allocates a new
// NumStrFloatDto and deep-copies the integer and fractional element sub-DTOs,
// allocates new rune slices for the decimal and thousands separators, and
// copies all scalar state fields. Nil sub-elements are initialized to new
// default instances before cloning so that the resulting DTO is fully
// populated and usable.
//
// Input Parameters
// ----------------
//
// nsFloat *NumStrFloatDto
// 'nsFloat' is the receiver object whose state is cloned. A nil receiver is
// not accepted and will cause a nil pointer dereference.
//
// Return Parameters
// -----------------
//
// *NumStrFloatDto
// Returns a fully initialized deep copy of the receiver.
func (nsFloat *NumStrFloatDto) Clone() *NumStrFloatDto {

	if nsFloat == nil {
		return new(NumStrFloatDto).NewNumStrFloatDto()
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	_, err := new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return new(NumStrFloatDto).NewNumStrFloatDto()
	}

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()
	}

	newNumStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	newNumStrFloatDto.intElement = nsFloat.intElement.Clone()

	newNumStrFloatDto.fracElement = nsFloat.fracElement.Clone()

	newNumStrFloatDto.isValid = nsFloat.isValid

	newNumStrFloatDto.numType = nsFloat.numType

	newNumStrFloatDto.numericSign = nsFloat.numericSign

	lenRuneArray := len(nsFloat.decimalSeparator)

	newNumStrFloatDto.decimalSeparator = make([]rune, lenRuneArray)

	for i := range nsFloat.decimalSeparator {
		newNumStrFloatDto.decimalSeparator[i] = nsFloat.decimalSeparator[i]
	}

	lenRuneArray = len(nsFloat.thousandsSeparator)

	newNumStrFloatDto.thousandsSeparator = make([]rune, lenRuneArray)

	for i := range nsFloat.thousandsSeparator {
		newNumStrFloatDto.thousandsSeparator[i] = nsFloat.thousandsSeparator[i]
	}

	newNumStrFloatDto.valueIsZero = nsFloat.valueIsZero

	newNumStrFloatDto.valueIsPlusOne = nsFloat.valueIsPlusOne

	newNumStrFloatDto.valueIsMinusOne = nsFloat.valueIsMinusOne

	newNumStrFloatDto.hasLeadingMinusSign = nsFloat.hasLeadingMinusSign

	newNumStrFloatDto.hasLeadingAndTrailingParenSigns = nsFloat.hasLeadingAndTrailingParenSigns

	return newNumStrFloatDto
}

// ExtendFracDigitsWithZero appends deltaExtension zero digits to the
// fractional part of the floating point number string value. This is useful
// when normalizing a value to a fixed number of decimal places. A nil
// fractional element is initialized to a new default instance before
// delegating to the underlying FracStrElementFloatDto.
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
		nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()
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

	return string(nsFloat.intElement.intDigitsAbsValue) +
			string(nsFloat.decimalSeparator) +
			string(nsFloat.fracElement.fracDigitsAbsValue),
		nil
}

// GetAbsValueFloatNumRunes returns the absolute value (unsigned) of the
// floating point number as three separate rune slices: the integer digits,
// the fractional digits, and the decimal separator. The object is re-validated
// before returning the values; a nil receiver or an invalid object returns
// empty slices and an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// intRunes []rune
// Returns the integer-part digits of the absolute value.
//
// fracRunes []rune
// Returns the fractional-part digits of the absolute value.
//
// decimalSeparatorRunes []rune
// Returns the decimal separator runes.
//
// err error
// Returns nil on success, or an error if the receiver is nil or the object is
// invalid.
func (nsFloat *NumStrFloatDto) GetAbsValueFloatNumRunes() (intRunes, fracRunes, decimalSeparatorRunes []rune, err error) {

	if nsFloat == nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	intRunes, err = nsFloat.intElement.GetIntDigitsAbsValueRunes()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	fracRunes, err = nsFloat.fracElement.GetFracDigitsAbsValueRunes()

	if err != nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			err
	}

	decSepRunes := make([]rune, len(nsFloat.decimalSeparator))

	for i, char := range nsFloat.decimalSeparator {
		decSepRunes[i] = char
	}

	return intRunes, fracRunes, decSepRunes, nil
}

// GetFracElementFloatDto returns an independent copy of the fractional
// element contained in the NumStrFloatDto. The caller receives a new
// FracStrElementFloatDto instance that is not aliased to the internal state,
// so mutations to the returned value do not affect the receiver. A nil
// receiver or a nil internal fractional element returns a new empty
// FracStrElementFloatDto rather than an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *FracStrElementFloatDto
// Returns a cloned or newly constructed FracStrElementFloatDto representing
// the fractional part of the number.
func (nsFloat *NumStrFloatDto) GetFracElementFloatDto() *FracStrElementFloatDto {

	if nsFloat == nil {
		return new(FracStrElementFloatDto).NewFracStrElementFloatDto()
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.fracElement == nil {

		nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()

		return new(FracStrElementFloatDto).NewFracStrElementFloatDto()
	}

	return nsFloat.fracElement.Clone()
}

// GetIntElementFloatDto returns an independent copy of the integer element
// contained in the NumStrFloatDto. The caller receives a new
// IntStrElementFloatDto instance that is not aliased to the internal state,
// so mutations to the returned value do not affect the receiver. A nil
// receiver or a nil internal integer element returns a new empty
// IntStrElementFloatDto rather than an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// *IntStrElementFloatDto
// Returns a cloned or newly constructed IntStrElementFloatDto representing
// the integer part of the number.
func (nsFloat *NumStrFloatDto) GetIntElementFloatDto() *IntStrElementFloatDto {

	if nsFloat == nil {
		return new(IntStrElementFloatDto).NewIntStrElementFloatDto()
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if nsFloat.intElement == nil {

		nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

		return new(IntStrElementFloatDto).NewIntStrElementFloatDto()
	}

	return nsFloat.intElement.Clone()
}

// GetNumFractionalDigits returns the count of fractional (decimal) digits
// stored in the fractional element of the NumStrFloatDto. The object is
// re-validated before returning the count; a nil receiver or an invalid
// object returns zero and an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// uint
// Returns the number of fractional digits.
//
// error
// Returns nil on success, or an error if the receiver is nil or the object
// is invalid.
func (nsFloat *NumStrFloatDto) GetNumFractionalDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

// GetNumSign returns a new NumericSignType reflecting the sign of the
// NumStrFloatDto value: NegativeSignValue if the value is negative,
// PositiveSignValue if the value is positive, and InvalidSignValue if the sign
// state is neither. The object is re-validated before returning the sign; a
// nil receiver or an invalid object returns a zero-valued NumericSignType
// and an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// numSignType *NumericSignType
// Returns a newly constructed NumericSignType set to Negative, Positive, or
// InvalidSignValue.
//
// err error
// Returns nil on success, or an error if the receiver is nil or the object
// is invalid.
func (nsFloat *NumStrFloatDto) GetNumSign() (numSignType *NumericSignType, err error) {

	if nsFloat == nil {

		return new(NumericSignType), errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	numSignType = new(NumericSignType)

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return numSignType, err
	}

	if nsFloat.numericSign.IsNegative() {

		numSignType.SetNegative()

	} else if nsFloat.numericSign.IsPositive() {

		numSignType.SetPositive()

	} else {

		numSignType.SetInvalid()

	}

	return numSignType, nil
}

// GetSignedFloatNumStr returns the floating point number as a string, with
// a leading "-" sign for negative values. The result is formed by
// concatenating the integer digit absolute value, the decimal separator,
// and the fractional digit absolute value; a leading "-" is prepended when
// the sign is negative. Positive values have no explicit sign character.
// The object is re-validated before returning; a nil receiver or an invalid
// object returns an empty string and an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// string
// Returns the signed number string on success, or an empty string and an
// error if the receiver is nil or the object is invalid.
func (nsFloat *NumStrFloatDto) GetSignedFloatNumStr() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
	}

	baseStr := string(nsFloat.intElement.intDigitsAbsValue) +
		string(nsFloat.decimalSeparator) +
		string(nsFloat.fracElement.fracDigitsAbsValue)

	if nsFloat.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

// GetThousandsSeparator returns the thousands separator character or
// substring configured on the NumStrFloatDto, as a string (for example ","
// in "1,000.5"). The object is re-validated before returning; an empty
// thousands separator, a nil receiver, or an invalid object returns an empty
// string and an error. The separator must have been set via
// SetThousandsSeparator, which constrains it to a non-empty string of 5
// runes or fewer.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// string
// Returns the thousands separator string on success, or an empty string and
// an error if the receiver is nil, the object is invalid, or the separator
// is empty.
func (nsFloat *NumStrFloatDto) GetThousandsSeparator() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
	}

	if len(nsFloat.thousandsSeparator) == 0 {
		return "", errors.New("error: NumStrFloatDto object is invalid. Thousands separator is empty")
	}

	return string(nsFloat.thousandsSeparator), nil
}

// IsValid reports whether the NumStrFloatDto represents a well-formed
// floating point number and re-runs validation, refreshing the cached
// validity state and derived fields (number type, sign, and value flags).
// An object is valid when both its integer and fractional elements are
// present and individually valid. On success the cached isValid field is
// set accordingly and derived state such as the numeric sign and zero,
// plus-one, or minus-one flags is recomputed. A nil receiver returns false
// and an error.
//
// Input Parameters
// ----------------
//
// (no parameters other than the receiver)
//
// Return Parameters
// -----------------
//
// bool
// Returns true if the object is a valid floating point number, or false if
// it is not.
//
// error
// Returns nil on success, or an error if the receiver is nil or if the
// integer or fractional element is invalid.
func (nsFloat *NumStrFloatDto) IsValid() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	return nsFloat.isValid, err
}

// ValueIsZero reports whether the numeric value represented by this
// NumStrFloatDto is exactly zero. The method validates the receiver
// before reading the stored zero indicator, returning an error if the
// receiver is nil, invalid, or fails internal validation.
//
// Input Parameters
// ----------------
//
// nsFloat *NumStrFloatDto
// 'nsFloat' is the receiver whose stored zero flag is inspected.
//
// Return Parameters
// -----------------
//
// bool
// Returns true when the numeric value is zero, false otherwise.
//
// error
// Returns nil on success, or a non-nil error when the receiver is nil
// or fails validation.
func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.numericSign.IsNegative(), nil
}

func (nsFloat *NumStrFloatDto) NewNumStrFloatDto() *NumStrFloatDto {

	newNumStrFloatDto := new(NumStrFloatDto)

	if nsFloat == nil {
		return newNumStrFloatDto
	}

	newNumStrFloatDto.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()
	newNumStrFloatDto.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	decSepInRunes := []rune(decimalSeparatorStr)

	lenDecSepInRunes := len(decSepInRunes)

	if lenDecSepInRunes == 0 {

		return errors.New("error: decimalSeparatorStr is an empty string")
	}

	if lenDecSepInRunes > 5 {
		return fmt.Errorf("error: decimalSeparatorStr is too long. Length is %d, must be 5 or less", lenDecSepInRunes)
	}

	nsFloat.decimalSeparator = make([]rune, lenDecSepInRunes)

	for i := range lenDecSepInRunes {
		nsFloat.decimalSeparator[i] = decSepInRunes[i]
	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetFractionalPart(fractionalPart *FracStrElementFloatDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if fractionalPart == nil {
		return errors.New("error: fractionalPart object is invalid")
	}

	isValid, err := fractionalPart.IsValid()

	if !isValid {
		return fmt.Errorf("error: fractionalPart object is invalid\n"+
			"fractionalPart Error: %s\n", err)
	}

	nsFloat.fracElement = fractionalPart

	if nsFloat.intElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetIntegerPart(integerPart *IntStrElementFloatDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errors.New("error: integerPart	 object is invalid")
	}

	isValid, err := integerPart.IsValid()

	if !isValid {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	if nsFloat.fracElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetIntegerFractionalParts(integerPart *IntStrElementFloatDto, fractionalPart *FracStrElementFloatDto) error {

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

	_, err := integerPart.IsValid()

	if err != nil {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	nsFloat.fracElement = fractionalPart

	_, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	return err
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

	runes := []rune(thousandsSeparatorStr)
	lenRunes := len(runes)

	if lenRunes == 0 {
		return errors.New("error: thousandsSeparatorStr is an empty string")
	}

	if lenRunes > 5 {
		return fmt.Errorf("error: thousandsSeparatorStr is too long. Length is %d, must be 5 or less", lenRunes)
	}

	nsFloat.thousandsSeparator = runes

	return nil
}
