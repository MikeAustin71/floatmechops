package floatmech

import (
	"sync"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumStrIntDto encapsulates the integer numerical value portion of
// a number string, including the absolute value digit characters,
// the numeric sign, and any thousands separator characters.
type NumStrIntDto struct {
	mu                      sync.Mutex
	isValid                 bool
	isPopulated             bool // Opposite of isEmpty
	numType                 *NumericValueType
	numericSign             *NumericSignType
	numIntegerDigits        uint
	intDigitsAbsValueRunes  []rune
	thousandsSeparatorRunes []rune
	valueIsZero             bool
	valueIsPlusOne          bool
	valueIsMinusOne         bool
	hasLeadingMinusSign     bool
	hasLeadingParenSign     bool
	hasTrailingParenSign    bool
	hasLeadingPlusSign      bool
}

// Clone returns a newly created *NumStrIntDto object which is
// an exact clone of the host NumStrIntDto object.
//
// The clone's slice member variable 'intDigitsAbsValueRunes' is
// a deep copy of the host's rune slice, created under the host's
// mutex so concurrent readers and writers of the host never
// observe a partially-copied value.  The returned clone is a
// brand-new object owned exclusively by the caller.
//
// The method is 'nil' receiver tolerant: calling Clone() on a nil
// pointer receiver returns a newly initialized but zero-valued
// NumStrIntDto object instead of panicking.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// Pointer to a newly created NumStrIntDto object containing
// duplicate member variable values to those in the host
// NumStrIntDto object.
func (nsIntDto *NumStrIntDto) Clone() *NumStrIntDto {

	invalidNumStrIntDto := new(NumStrIntDto)

	_ = new(numStrIntDtoUtil030).setInvalid(invalidNumStrIntDto)

	if nsIntDto == nil {
		return invalidNumStrIntDto
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	newNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	isValid, _ := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	nsIntDto.isValid = isValid

	if !nsIntDto.isValid {
		return newNumStrIntDto
	}

	newNumStrIntDto.isValid = nsIntDto.isValid
	newNumStrIntDto.numType = nsIntDto.numType.Clone()
	newNumStrIntDto.numericSign = nsIntDto.numericSign.Clone()

	if nsIntDto.intDigitsAbsValueRunes == nil {
		nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	}

	lenIntDigits := len(nsIntDto.intDigitsAbsValueRunes)

	newNumStrIntDto.numIntegerDigits = uint(lenIntDigits)

	newNumStrIntDto.intDigitsAbsValueRunes = make([]rune, lenIntDigits)

	for i, char := range nsIntDto.intDigitsAbsValueRunes {
		newNumStrIntDto.intDigitsAbsValueRunes[i] = char
	}

	if nsIntDto.thousandsSeparatorRunes == nil {
		nsIntDto.thousandsSeparatorRunes = make([]rune, 0)
	}

	lenThousandsSeparator := len(nsIntDto.thousandsSeparatorRunes)

	newNumStrIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSeparator)

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		newNumStrIntDto.thousandsSeparatorRunes[i] = char
	}

	newNumStrIntDto.valueIsZero = nsIntDto.valueIsZero
	newNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne
	newNumStrIntDto.valueIsMinusOne = nsIntDto.valueIsMinusOne
	newNumStrIntDto.hasLeadingMinusSign = nsIntDto.hasLeadingMinusSign
	newNumStrIntDto.hasLeadingParenSign = nsIntDto.hasLeadingParenSign
	newNumStrIntDto.hasTrailingParenSign = nsIntDto.hasTrailingParenSign
	newNumStrIntDto.hasLeadingPlusSign = nsIntDto.hasLeadingPlusSign

	return newNumStrIntDto
}

// CopyIn receives an incoming 'NumStrIntDto' object
// (sourceNumStrIntDto) and copies that source object's structure
// member variable values into the corresponding member variables of
// the host, or receiving, 'NumStrIntDto' object (nsIntDto).
//
// The method acquires the host mutex for the duration of the copy and
// also locks the source object's mutex while reading its member
// values, so concurrent readers and writers of either object never
// observe a partially-copied state.  The slice member
// 'intDigitsAbsValueRunes' is deep-copied element-by-element;
// pointers to pointer members such as 'numType' and 'numericSign'
// are cloned via their respective Clone() methods so that the host
// never shares memory with the source.
//
// The method is safe to call on a zero-valued host.  If the source
// object is invalid, an error is returned and the host is left in an
// undefined state.  Upon successful return, the host has been
// validated and reflects the source's member variable values.
//
// Input Parameters
// ----------------
//
// sourceNumStrIntDto *NumStrIntDto
// Member variable values from this NumStrIntDto object will be
// copied into the corresponding member variables of the host,
// or receiving, NumStrIntDto object.  This parameter must be
// a non-nil pointer to a valid NumStrIntDto.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer,
// if the source object is invalid, or if the post-copy
// validation of the host fails.
func (nsIntDto *NumStrIntDto) CopyIn(sourceNumStrIntDto *NumStrIntDto) error {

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

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	if sourceNumStrIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"sourceNumStrIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'sourceNumStrIntDto' is a nil pointer")
	}

	var err error

	// Check Source is Valid
	sourceNumStrIntDto.mu.Lock()

	defer sourceNumStrIntDto.mu.Unlock()

	_, err = new(numStrIntDtoUtil020).isValidNumStrIntDto(sourceNumStrIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	err = new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

	sourceRuneArrayLen := len(sourceNumStrIntDto.intDigitsAbsValueRunes)

	nsIntDto.isValid = sourceNumStrIntDto.isValid
	nsIntDto.numType = sourceNumStrIntDto.numType.Clone()
	nsIntDto.numericSign = sourceNumStrIntDto.numericSign.Clone()
	nsIntDto.intDigitsAbsValueRunes = make([]rune, sourceRuneArrayLen)
	nsIntDto.numIntegerDigits = 0

	for i, char := range sourceNumStrIntDto.intDigitsAbsValueRunes {
		nsIntDto.intDigitsAbsValueRunes[i] = char
		nsIntDto.numIntegerDigits++
	}

	sourceRuneArrayLen = len(sourceNumStrIntDto.thousandsSeparatorRunes)
	nsIntDto.thousandsSeparatorRunes = make([]rune, sourceRuneArrayLen)

	for i, char := range sourceNumStrIntDto.thousandsSeparatorRunes {
		nsIntDto.thousandsSeparatorRunes[i] = char
	}

	nsIntDto.valueIsZero = sourceNumStrIntDto.valueIsZero
	nsIntDto.valueIsPlusOne = sourceNumStrIntDto.valueIsPlusOne
	nsIntDto.valueIsMinusOne = sourceNumStrIntDto.valueIsMinusOne
	nsIntDto.hasLeadingMinusSign = sourceNumStrIntDto.hasLeadingMinusSign
	nsIntDto.hasLeadingParenSign = sourceNumStrIntDto.hasLeadingParenSign
	nsIntDto.hasTrailingParenSign = sourceNumStrIntDto.hasTrailingParenSign
	nsIntDto.hasLeadingPlusSign = sourceNumStrIntDto.hasLeadingPlusSign

	_, err = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	return nil
}

// CopyOut copies the host (source) NumStrIntDto object's structure
// member variable values into the corresponding member variables of
// the outgoing 'destinationNumStrIntDto' object.
//
// The method locks the host mutex for the duration of the copy and
// also locks the destination object's mutex while writing its member
// values, so concurrent readers and writers of either object never
// observe a partially-copied state.  The slice member
// 'intDigitsAbsValueRunes' is deep-copied element-by-element;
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
// destinationNumStrIntDto *NumStrIntDto
// Member variable values from the host (source) NumStrIntDto
// object will be copied into corresponding member variables
// of this destinationNumStrIntDto object.  This parameter
// must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// if the host object is invalid, or if the post-copy validation
// of the destination fails.
func (nsIntDto *NumStrIntDto) CopyOut(destinationNumStrIntDto *NumStrIntDto) error {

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

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	if destinationNumStrIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destinationNumStrIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'destinationNumStrIntDto' is a nil pointer")
	}

	var err error

	nsIntDto.isValid, err = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	lenThousandsSeparator := len(nsIntDto.thousandsSeparatorRunes)

	lenIntDigits := len(nsIntDto.intDigitsAbsValueRunes)

	destinationNumStrIntDto.mu.Lock()

	defer destinationNumStrIntDto.mu.Unlock()

	err = new(numStrIntDtoUtil030).setInvalid(destinationNumStrIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

	destinationNumStrIntDto.isValid = nsIntDto.isValid
	destinationNumStrIntDto.numType = nsIntDto.numType.Clone()
	destinationNumStrIntDto.numericSign = nsIntDto.numericSign.Clone()
	destinationNumStrIntDto.numIntegerDigits = uint(lenIntDigits)
	destinationNumStrIntDto.intDigitsAbsValueRunes = make([]rune, lenIntDigits)

	for i, char := range nsIntDto.intDigitsAbsValueRunes {
		destinationNumStrIntDto.intDigitsAbsValueRunes[i] = char
	}

	destinationNumStrIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSeparator)

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		destinationNumStrIntDto.thousandsSeparatorRunes[i] = char
	}

	destinationNumStrIntDto.valueIsZero = nsIntDto.valueIsZero
	destinationNumStrIntDto.valueIsPlusOne = nsIntDto.valueIsPlusOne
	destinationNumStrIntDto.valueIsMinusOne = nsIntDto.valueIsMinusOne
	destinationNumStrIntDto.hasLeadingMinusSign = nsIntDto.hasLeadingMinusSign
	destinationNumStrIntDto.hasLeadingParenSign = nsIntDto.hasLeadingParenSign
	destinationNumStrIntDto.hasTrailingParenSign = nsIntDto.hasTrailingParenSign
	destinationNumStrIntDto.hasLeadingPlusSign = nsIntDto.hasLeadingPlusSign

	_, err = new(numStrIntDtoUtil020).isValidNumStrIntDto(destinationNumStrIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	return nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.hasLeadingMinusSign, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.hasLeadingPlusSign, nil
}

// GetHasLeadingParenSign returns the value of the host object's
// 'hasLeadingParenSign' member variable, which indicates whether
// the integer numeric string represented by this object carries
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.hasLeadingParenSign, nil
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	if nsIntDto.hasLeadingParenSign && nsIntDto.hasTrailingParenSign {
		return true, nil
	}

	return false, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.hasTrailingParenSign, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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
		"GetIntNumStrAbsValue()")

	if nsIntDto == nil {
		return "", errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return string(nsIntDto.intDigitsAbsValueRunes), nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	runes := make([]rune, len(nsIntDto.intDigitsAbsValueRunes))

	for i, char := range nsIntDto.intDigitsAbsValueRunes {
		runes[i] = char
	}

	return runes, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	if nsIntDto.numericSign.IsNegative() {
		return true, nil
	}

	return false, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	invalidNumSignType.SetInvalid()

	if nsIntDto == nil {
		return invalidNumSignType, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return invalidNumSignType, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return "", errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return make([]rune, 0), errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	runes := make([]rune, len(nsIntDto.thousandsSeparatorRunes))

	for i, char := range nsIntDto.thousandsSeparatorRunes {
		runes[i] = char
	}

	return runes, nil
}

func (nsIntDto *NumStrIntDto) GetValueIsEmptyAndValid() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"GetValueIsEmptyAndValid()")

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	_, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	if nsIntDto.isValid == true && nsIntDto.isPopulated == false {

		// NumStrIntDto is valid and NumStrIntDto is empty
		return true, nil
	}

	return false, nil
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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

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
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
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

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.valueIsZero, nil
}

// IsValid re-validates the host object and reports whether the
// host NumStrIntDto object is currently in a valid state.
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
func (nsIntDto *NumStrIntDto) IsValid() (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"NumStrIntDto",
		"IsValid()")

	if nsIntDto == nil {
		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	isValid, err := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err != nil {
		return false, errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil020",
			"isValidNumStrIntDto()",
			"", "",
			err)
	}

	nsIntDto.isValid = isValid

	return nsIntDto.isValid, nil
}

// NewNumStrIntDto creates and returns a pointer to a newly
// allocated NumStrIntDto object whose member variables have been
// initialized to an empty and valid state.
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
// *NumStrIntDto
// Returns a pointer to a newly allocated NumStrIntDto object in
// an invalid state.
func (nsIntDto *NumStrIntDto) NewNumStrIntDto() *NumStrIntDto {

	newNumStrIntDto, _ := new(numStrIntDtoUtil040).newEmptyNumStrIntDto()

	return newNumStrIntDto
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

	err := new(numStrIntDtoUtil030).setInvalid(nsIntDto)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"numStrIntDtoUtil030",
			"setInvalid()",
			"", "",
			err)
	}

	return nil
}

// SetPureIntDigits resets the host object to an invalid state and
// then parses the provided pure integer digit string, populating
// the host's 'intDigitsAbsValueRunes' slice with the decimal digit
// characters found and setting the corresponding sign flag member
// variables.
//
// Leading '+' or '-' signs and a leading '(' sign are recorded in
// the corresponding sign flag member variables; a trailing ')'
// sign is recorded when it precedes any non-zero digit.  If no
// digit characters are found, a single '0' digit is stored so the
// host always holds at least one integer digit.
//
// The method acquires the host mutex for the duration of the
// operation, re-validates the host after parsing, and leaves the
// host in an invalid state if parsing or validation fails.
//
// Note
// ----
// By convention '-0' will be automatically reset to '0' with number
// sign set to 'positive'.
//
// Input Parameters
// ----------------
//
// pureIntDigitsStr string
// The integer digit character sequence to parse into the host
// object.  This parameter must be a non-empty string.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the input string is empty, or if
// post-parse validation of the host fails.
func (nsIntDto *NumStrIntDto) SetPureIntDigits(pureIntDigitsStr string) error {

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

	err := new(numStrIntDtoUtil050).setPureIntDigits(nsIntDto, pureIntDigitsStr)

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
// Input Parameters
// ----------------
//
// thousandsSeparatorStr string
// The thousands separator character sequence to store on the host
// object.  This parameter must be a non-empty string.
//
// Return Parameters
// -----------------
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
// Input Parameters
// ----------------
//
// thousandsSeparatorRunes []rune
// The thousands separator rune characters to store on the host
// object.  This parameter must be a non-empty rune slice.
//
// Return Parameters
// -----------------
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
