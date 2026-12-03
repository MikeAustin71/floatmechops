package floatmech

import (
	"errors"
	"fmt"
	"strings"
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

func (nsFloat *NumStrFloatDto) Clone() *NumStrFloatDto {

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

func (nsFloat *NumStrFloatDto) GetAbsValueFloatNumRunes() (intRunes, fracRunes, decimalSeparatorRunes []rune, err error) {

	if nsFloat == nil {
		return make([]rune, 0),
			make([]rune, 0),
			make([]rune, 0),
			errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	return intRunes, decSepRunes, decSepRunes, nil
}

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

func (nsFloat *NumStrFloatDto) GetNumFractionalDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

func (nsFloat *NumStrFloatDto) GetSignedFloatNumStr() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

func (nsFloat *NumStrFloatDto) GetThousandsSeparator() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return "", err
	}

	if len(nsFloat.thousandsSeparator) == 0 {
		return "", errors.New("error: NumStrFloatDto object is invalid. Thousands separator is empty")
	}

	return string(nsFloat.thousandsSeparator), nil
}

func (nsFloat *NumStrFloatDto) IsValid() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	return nsFloat.isValid, err
}

func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.numericSign.IsNegative(), nil
}

func (nsFloat *NumStrFloatDto) NewNumStrFloatDto() *NumStrFloatDto {

	newNumStrFloatDto := new(NumStrFloatDto)
	newNumStrFloatDto.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()
	newNumStrFloatDto.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	return newNumStrFloatDto
}

func (nsFloat *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

		nsFloat.isValid, _ = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

		nsFloat.isValid, _ = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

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

	_, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	return err
}

func (nsFloat *NumStrFloatDto) SetNumStrFloat(baseStr string, decimalSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if len(baseStr) == 0 {
		return errors.New("error: baseStr is an empty string")
	}

	strComponents := strings.Split(baseStr, decimalSeparatorStr)

	if len(strComponents) != 2 {
		return fmt.Errorf("error: 'baseStr' is invalid\n"+
			"'baseStr': %s\n", baseStr)
	}

	nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalid()
	nsFloat.numericSign.SetInvalid()
	nsFloat.thousandsSeparator = make([]rune, 0)
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false
	nsFloat.decimalSeparator = make([]rune, 0)

	var err, err2 error

	decSepRunes := []rune(decimalSeparatorStr)

	lenDecSepRunes := len(decSepRunes)

	if lenDecSepRunes == 0 {
		err = errors.New("error: Input parameter decimalSeparatorStr is an empty string")

		return err
	}

	if lenDecSepRunes > 5 {
		return fmt.Errorf("error: decimalSeparatorStr is too long. Length is %d, must be 5 or less", lenDecSepRunes)
	}

	nsFloat.decimalSeparator = make([]rune, lenDecSepRunes)

	err2 = nsFloat.intElement.SetPureIntDigits(strComponents[0])

	if err2 != nil {
		err = fmt.Errorf("error: 'base integer string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'intElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.intElement.IsValid()

	if err2 != nil {

		err = fmt.Errorf("error: 'Integer Element' of 'baseStr' is invalid\n"+
			"Error %v", err2)

		return err
	}

	err2 = nsFloat.fracElement.SetPureFracDigits(strComponents[1])

	if err2 != nil {

		err = fmt.Errorf("error: 'base frac string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		return err
	}

	_, err2 = nsFloat.fracElement.IsValid()

	if err2 != nil {
		err = fmt.Errorf("error: 'Fraction part of floating point number string' is invalid\n"+
			"'baseStr': %s\n"+
			"Error from 'fracElement': %v", baseStr, err2.Error())

		goto errExit
	}

	nsFloat.isValid = true

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.intElement.hasLeadingMinusSign || (nsFloat.intElement.hasLeadingParenSign &&
		nsFloat.fracElement.hasTrailingParenSign) {
		nsFloat.numericSign.SetNegative()
	} else {
		nsFloat.numericSign.SetPositive()
	}

	nsFloat.decimalSeparator = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {

		nsFloat.decimalSeparator[i] = decSepRunes[i]
	}

	if nsFloat.intElement.valueIsZero && nsFloat.fracElement.valueIsZero {
		nsFloat.valueIsZero = true
	} else {
		nsFloat.valueIsZero = false
	}

	if nsFloat.intElement.valueIsOne && nsFloat.fracElement.valueIsZero {

		if nsFloat.numericSign.IsNegative() {
			nsFloat.valueIsMinusOne = true
			nsFloat.valueIsPlusOne = false
		} else {
			nsFloat.valueIsMinusOne = false
			nsFloat.valueIsPlusOne = true
		}

	}

	if nsFloat.intElement.hasLeadingMinusSign {
		nsFloat.hasLeadingMinusSign = true
	} else {
		nsFloat.hasLeadingMinusSign = false
	}

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	} else {
		nsFloat.hasLeadingAndTrailingParenSigns = false
	}

	for i := range lenDecSepRunes {
		nsFloat.decimalSeparator[i] = decSepRunes[i]
	}

	return nil

errExit:

	nsFloat.intElement = new(IntStrElementFloatDto).NewIntStrElementFloatDto()

	nsFloat.fracElement = new(FracStrElementFloatDto).NewFracStrElementFloatDto()

	nsFloat.isValid = false
	nsFloat.numType.SetInvalid()
	nsFloat.numericSign.SetInvalid()
	nsFloat.thousandsSeparator = make([]rune, 0)
	nsFloat.valueIsZero = false
	nsFloat.valueIsPlusOne = false
	nsFloat.valueIsMinusOne = false
	nsFloat.hasLeadingMinusSign = false
	nsFloat.hasLeadingAndTrailingParenSigns = false
	nsFloat.decimalSeparator = make([]rune, 0)

	return err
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
