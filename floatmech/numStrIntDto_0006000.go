package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrIntDtoUtil060 provides internal invalidation utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil060 struct{}

// setEmptyAndInvalid resets the input NumStrIntDto object to an
// empty and invalid state, setting all internal member variables
// to their default or zero values.
//
// Upon completion, the input object's 'isValid' flag is set to
// 'false', its 'intDigitsAbsValueRunes' slice is set to a zero
// length slice, its 'numType' and 'numericSign' member pointers
// are replaced with newly allocated invalid objects, and its
// 'thousandsSeparatorRunes' slice is reset to a single comma ','
// character.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// Input Parameters
// ----------------
//
// nsIntDto *NumStrIntDto
// Pointer to the NumStrIntDto object being reset to the empty
// and invalid state.  This parameter must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the input object is a nil
// pointer.
func (nsiDU060 *numStrIntDtoUtil060) setEmptyAndInvalid(nsIntDto *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0006000.go",
		"numStrIntDtoUtil060",
		"setEmptyAndValid()")

	if nsiDU060 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDU060", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsIntDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'nsIntDto' is a nil pointer")
	}

	nsIntDto.isValid = false
	nsIntDto.isPopulated = false // false = Is Empty
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType = new(NumericValueType)
	nsIntDto.numType.SetInvalid()
	nsIntDto.numericSign = new(NumericSignType)
	nsIntDto.numericSign.SetInvalid()
	nsIntDto.hasLeadingMinusSign = false
	nsIntDto.hasLeadingParenSign = false
	nsIntDto.hasTrailingParenSign = false
	nsIntDto.hasLeadingTrailingParenSigns = false
	nsIntDto.hasLeadingPlusSign = false
	nsIntDto.intDigitsAbsValueRunes = make([]rune, 0)
	nsIntDto.numIntegerDigits = 0
	nsIntDto.thousandsSeparatorRunes = make([]rune, 1)
	nsIntDto.thousandsSeparatorRunes[0] = ','

	return nil
}
