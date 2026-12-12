package floatmech

import (
	"errors"
	"fmt"
)

// numStrIntDtoUtil030 provides internal state-reset utilities for
// NumStrIntDto objects.
type numStrIntDtoUtil030 struct{}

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

	isValid, err1 := new(numStrIntDtoUtil020).isValidNumStrIntDto(source)

	if err1 != nil {
		return fmt.Errorf("numStrIntDtoUtil030.cloneInto()\n"+
			"Input parameter 'source' failed testing and is invalid.\n"+
			"Error return from numStrIntDtoUtil020).isValidNumStrIntDto()\n"+
			"Error = %v", err1)
	}

	if !isValid {
		return errors.New("numStrIntDtoUtil030.cloneInto()\n" +
			"Input parameter 'source' failed testing and is invalid.\n" +
			"isValid = false - numStrIntDtoUtil020.isValidNumStrIntDto()")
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
