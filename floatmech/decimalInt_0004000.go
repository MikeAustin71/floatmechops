package floatmech

import (
	"errors"
	"fmt"
	"math/big"
)

type decimalIntUtil040 struct{}

func (decIntUtil040 *decimalIntUtil040) cloneInto(source *DecimalInt, dest *DecimalInt) error {

	if decIntUtil040 == nil {
		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			"cloneInto() has a nil pointer receiver")
	}

	if source == nil {
		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			"Input parameter 'source' is a nil pointer")
	}

	if dest == nil {
		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			"Input parameter 'dest' is a nil pointer")
	}

	if source.absValIntegerElement == nil {

		source.isValid = false

		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			" source.absValIntegerElement is a nil pointer")
	}

	if source.absValFractionElement == nil {

		source.isValid = false

		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			" source.absValFractionElement is a nil pointer")
	}

	if source.numSignType == nil || !source.numSignType.IsValidNoError() {

		source.isValid = false

		return fmt.Errorf("numStrIntDtoUitl040.cloneInto()\n"+
			"source.numSignType is invalid\n"+
			"source.signValue = %v", source.numSignType)
	}

	if source.decimalSeparator == nil {

		return errors.New("numStrIntDtoUitl040.cloneInto()\n" +
			"source.decimalSeparator is a nil pointer\n")
	}

	dest.isValid = source.isValid

	dest.isPopulated = source.isPopulated

	dest.absValIntegerElement = big.NewInt(0).Set(source.absValIntegerElement)

	dest.intElementIsPopulated = source.intElementIsPopulated

	dest.absValFractionElement = big.NewInt(0).Set(source.absValFractionElement)

	dest.fracElementIsPopulated = source.fracElementIsPopulated

	lenSourceDecimalSeparator := len(source.decimalSeparator)

	dest.decimalSeparator = make([]rune, lenSourceDecimalSeparator)

	for i := range dest.decimalSeparator {
		dest.decimalSeparator[i] = source.decimalSeparator[i]
	}

	lenSourceThousandsSeparator := len(source.thousandsSeparator)

	dest.thousandsSeparator = make([]rune, lenSourceThousandsSeparator)

	for i := range dest.thousandsSeparator {
		dest.thousandsSeparator[i] = source.thousandsSeparator[i]
	}

	dest.valueIsZero = source.valueIsZero

	dest.valueIsFloat = source.valueIsFloat

	dest.valueIsPlusOne = source.valueIsPlusOne

	dest.valueIsMinusOne = source.valueIsMinusOne

	dest.hasLeadingMinusSign = source.hasLeadingMinusSign

	dest.hasLeadingPlusSign = source.hasLeadingPlusSign

	dest.hasLeadingParenSign = source.hasLeadingParenSign

	dest.hasTrailingParenSign = source.hasTrailingParenSign

	dest.hasLeadingTrailingParenSign = source.hasLeadingTrailingParenSign

	if dest.numSignType == nil {
		dest.numSignType = new(NumericSignType)
	}

	err := dest.numSignType.CopyIn(source.numSignType)

	if err != nil {
		return err
	}

	return nil
}
