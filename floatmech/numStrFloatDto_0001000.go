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
	numType                         *NumericValueType
	numericSign                     *NumericSignType
	intElement                      *NumStrIntDto
	decimalSeparator                []rune
	thousandsSeparatorRunes         []rune
	fracElement                     *NumStrFracDto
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
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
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

	lenRuneArray = len(nsFloat.thousandsSeparatorRunes)

	newNumStrFloatDto.thousandsSeparatorRunes = make([]rune, lenRuneArray)

	for i := range nsFloat.thousandsSeparatorRunes {
		newNumStrFloatDto.thousandsSeparatorRunes[i] = nsFloat.thousandsSeparatorRunes[i]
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
			string(nsFloat.decimalSeparator) +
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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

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

	decSepRunes := make([]rune, len(nsFloat.decimalSeparator))

	for i, char := range nsFloat.decimalSeparator {
		decSepRunes[i] = char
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

	return nsFloat.fracElement.Clone()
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

	return nsFloat.intElement.Clone()
}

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

	baseStr := string(nsFloat.intElement.intDigitsAbsValueRunes) +
		string(nsFloat.decimalSeparator) +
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

	nsFloat.isValid, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
	}

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	if nsFloat.thousandsSeparatorRunes == nil {
		nsFloat.thousandsSeparatorRunes = make([]rune, 0)
	}

	LenIntElementThousandsSepRunes := len(nsFloat.intElement.thousandsSeparatorRunes)

	LenNumStrFloatDtoThousandsSepRunes := len(nsFloat.thousandsSeparatorRunes)

	var isValid bool

	isValid, _ = nsFloat.intElement.IsValid()

	if LenIntElementThousandsSepRunes > 0 && isValid {

		return string(nsFloat.intElement.thousandsSeparatorRunes), nil
	}

	if LenNumStrFloatDtoThousandsSepRunes > 0 {

		return string(nsFloat.thousandsSeparatorRunes), nil
	}

	return "", nil
}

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

func (nsFloat *NumStrFloatDto) SetFractionalPart(fractionalPart *NumStrFracDto) error {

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

func (nsFloat *NumStrFloatDto) SetIntegerPart(integerPart *NumStrIntDto) error {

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

	_, err := integerPart.IsValid()

	if err != nil {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	_, err = fractionalPart.IsValid()

	if err != nil {
		return fmt.Errorf("error: Input parameter 'fractionalPart' is invalid\n"+
			"fractionalPart.Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	nsFloat.fracElement = fractionalPart

	_, err = new(numStrFloatUtil040).isValidNumStrFloatDto(nsFloat)

	return err
}

func (nsFloat *NumStrFloatDto) SetInvalid() {

	if nsFloat != nil {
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

	lenThousandsRunes := len(nsFloat.intElement.thousandsSeparatorRunes)

	nsFloat.thousandsSeparatorRunes = make([]rune, lenThousandsRunes)

	for i := range lenThousandsRunes {
		nsFloat.thousandsSeparatorRunes[i] = nsFloat.intElement.thousandsSeparatorRunes[i]
	}

	return nil
}
