package floatmech

import (
	"errors"
	"fmt"
)

type numStrFracDtoUtil040 struct{}

func (nsiUtil40 *numStrFracDtoUtil040) setThousandsSeparatorRunes(
	nsIntDto *NumStrIntDto, thousandsSeparatorRunes []rune) error {

	if nsiUtil40 == nil {
		return errors.New("numStrFracDtoUtil040.setThousandsSeparatorRunes() pointer receiver is 'nil'")
	}

	if nsIntDto == nil {
		return errors.New("numStrFracDtoUtil040.setThousandsSeparatorRunes()\n" +
			"Input paramter nsIntDto is a nil pointer")
	}

	lenThousandsSepRunes := len(thousandsSeparatorRunes)

	if lenThousandsSepRunes == 0 {
		return errors.New("NumStrIntDto.SetThousandsSeparatorRunes()\n" +
			"Input parameter 'thousandsSeparatorRunes' is an empty string")
	}

	if lenThousandsSepRunes > 5 {
		return fmt.Errorf("NumStrIntDto.SetThousandsSeparatorRunes()\n"+
			"Input parameter 'thousandsSeparatorRunes' exceeds maximum length\n"+
			"Rune length of 'thousandsSeparatorRunes' is %d.\n"+
			"Maximum rune length is '5'", lenThousandsSepRunes)
	}

	nsIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSepRunes)

	for i := range lenThousandsSepRunes {
		nsIntDto.thousandsSeparatorRunes[i] = thousandsSeparatorRunes[i]
	}

	return nil
}
