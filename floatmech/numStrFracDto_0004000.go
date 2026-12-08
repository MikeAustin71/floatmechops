package floatmech

import (
	"errors"
	"fmt"
)

type numStrFracDtoUtil040 struct{}

func (nsiUtil40 *numStrFracDtoUtil040) setDecimalSeparatorRunes(
	nsFracDto *NumStrFracDto, decimalSeparatorRunes []rune) error {

	if nsiUtil40 == nil {
		return errors.New("numStrFracDtoUtil040.setDecimalSeparatorRunes() pointer receiver is 'nil'")
	}

	if nsFracDto == nil {
		return errors.New("numStrFracDtoUtil040.setDecimalSeparatorRunes()\n" +
			"Input parameter 'nsFracDto *NumStrFracDto' is a nil pointer.\n")
	}

	lenDecSepRunes := len(decimalSeparatorRunes)

	if lenDecSepRunes == 0 {
		return errors.New("numStrFracDtoUtil040.setDecimalSeparatorRunes()\n" +
			"Input parameter 'decimalSeparatorRunes' is an empty")
	}

	if lenDecSepRunes > 5 {
		return fmt.Errorf("numStrFracDtoUtil040.setDecimalSeparatorRunes()\n"+
			"Input parameter 'decimalSeparatorRunes' exceeds maximum length.\n"+
			"Rune length of 'decimalSeparatorRunes' is %d.\n"+
			"Maximum rune length is '5'", lenDecSepRunes)
	}

	nsFracDto.decimalSeparatorRunes = make([]rune, lenDecSepRunes)

	for i := range lenDecSepRunes {
		nsFracDto.decimalSeparatorRunes[i] = decimalSeparatorRunes[i]
	}

	return nil
}
