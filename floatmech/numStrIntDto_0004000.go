package floatmech

import (
	"errors"
	"fmt"
)

type numStrIntDtoUtil040 struct{}

func (nsiUtil40 *numStrIntDtoUtil040) setThousandsSeparatorRunes(
	nsIntDto *NumStrIntDto, thousandsSeparatorRunes []rune) error {

	if nsiUtil40 == nil {
		return errors.New("numStrIntDtoUtil040.setThousandsSeparatorRunes()\n" +
			"setThousandsSeparatorRunes() pointer receiver is nil")
	}

	if nsIntDto == nil {
		return errors.New("numStrIntDto.setThousandsSeparatorRunes()\n" +
			"Input parameter 'nsIntDto *NumStrIntDto' is a nil pointer")
	}

	lenThousandsSepRunes := len(thousandsSeparatorRunes)

	if lenThousandsSepRunes == 0 {
		return errors.New("numStrIntDto.setThousandsSeparatorRunes()\n" +
			"Input parameter 'thousandsSeparatorRunes' is zero length")
	}

	if lenThousandsSepRunes > 5 {
		return fmt.Errorf("numStrIntDto.setThousandsSeparatorRunes()\n"+
			"Input parameter 'thousandsSeparatorRunes' is too long.\n"+
			"Maximum length is '5'\n"+
			"Length of 'thousandsSeparatorRunes' = %d ", lenThousandsSepRunes)
	}

	nsIntDto.thousandsSeparatorRunes = make([]rune, lenThousandsSepRunes)

	for i := range lenThousandsSepRunes {
		nsIntDto.thousandsSeparatorRunes[i] = thousandsSeparatorRunes[i]
	}

	return nil
}
