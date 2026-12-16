package floatmech

import (
	"errors"
	"fmt"
)

// numStrIntDtoUtil030 provides internal state-reset utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil030 struct{}

// cloneInto deep-copies the validated member variable values of
// the source NumStrIntDto object into the destination NumStrIntDto
// object.
//
// The source object is re-validated before the copy proceeds.  The
// slice members 'intDigitsAbsValueRunes' and
// 'thousandsSeparatorRunes' are copied element-by-element and the
// pointer members 'numType' and 'numericSign' are copied via their
// respective CopyIn() methods, so the destination object never shares
// memory with the source object.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// Input Parameters
// ----------------
//
// source *NumStrIntDto
// Pointer to the NumStrIntDto object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid
// NumStrIntDto object.
//
// dest *NumStrIntDto
// Pointer to the destination NumStrIntDto object receiving
// the source object's member variable values.  This
// parameter must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, if the source object fails validation, or if any
// copy operation fails.
func (nsiDtoUtil030 *numStrIntDtoUtil030) cloneInto(source *NumStrIntDto, dest *NumStrIntDto) error {

	if nsiDtoUtil030 == nil {
		return errors.New("nsiDtoUtil030.cloneInto()\n" +
			"cloneInto() has a nil pointer receiver")
	}

	if source == nil {
		return errors.New("numStrIntDtoUtil030.cloneInto()\n" +
			"Input parameter 'source' is a nil pointer")
	}

	if dest == nil {
		return errors.New("numStrIntDtoUtil030.cloneInto()\n" +
			"Input parameter 'dest' is a nil pointer")
	}

	var err1, err2 error

	isValid, err1 := new(numStrIntDtoUtil020).isValidOnErrorNumStrIntDto(source)

	if err1 != nil {
		return fmt.Errorf("numStrIntDtoUtil030.cloneInto()\n"+
			"Input parameter 'source' failed testing and is invalid.\n"+
			"Error return from numStrIntDtoUtil020).isValidOnErrorNumStrIntDto()\n"+
			"Error = %v", err1)
	}

	if !isValid {
		return errors.New("numStrIntDtoUtil030.cloneInto()\n" +
			"Input parameter 'source' failed testing and is invalid.\n" +
			"isValid = false - numStrIntDtoUtil020.isValidOnErrorNumStrIntDto()")
	}

	dest.isValid = source.isValid
	dest.isPopulated = source.isPopulated
	dest.valueIsZero = source.valueIsZero
	dest.valueIsPlusOne = source.valueIsPlusOne
	dest.valueIsMinusOne = source.valueIsMinusOne

	err2 = dest.numType.CopyIn(source.numType)

	if err2 != nil {

		return fmt.Errorf("numStrIntDtoUtil030.cloneInto()\n"+
			"Error returned by dest.numType.CopyIn(source.numType)\n"+
			"Error = %v", err2)
	}

	err2 = dest.numericSign.CopyIn(source.numericSign)

	if err2 != nil {

		return fmt.Errorf("numStrIntDtoUtil030.cloneInto()\n"+
			"Error returned by dest.numericSign.CopyIn(source.numType)\n"+
			"Error = %v", err2)
	}

	dest.hasLeadingMinusSign = source.hasLeadingMinusSign
	dest.hasLeadingParenSign = source.hasLeadingParenSign
	dest.hasTrailingParenSign = source.hasTrailingParenSign
	dest.hasLeadingPlusSign = source.hasLeadingPlusSign
	dest.numIntegerDigits = source.numIntegerDigits

	lenSourceRuneArray := len(source.intDigitsAbsValueRunes)

	dest.intDigitsAbsValueRunes = make([]rune, lenSourceRuneArray)

	for i := range lenSourceRuneArray {
		dest.intDigitsAbsValueRunes[i] = rune(source.intDigitsAbsValueRunes[i])
	}

	lenSourceRuneArray = len(dest.thousandsSeparatorRunes)

	dest.thousandsSeparatorRunes = make([]rune, lenSourceRuneArray)

	for i := range lenSourceRuneArray {
		dest.thousandsSeparatorRunes[i] = source.thousandsSeparatorRunes[i]
	}

	return nil
}
