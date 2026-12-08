package floatmech

import (
	"errors"
)

type numStrFloatUtil040 struct{}

func (nsfU40 *numStrFloatUtil040) isValidNumStrFloatDto(nsFloat *NumStrFloatDto) (bool, error) {

	if nsfU40 == nil {
		return false, errors.New("nil numStrFloatUtil020")
	}

	if nsFloat == nil {
		return false, errors.New("numStrFloatUtil040.isValidNumStrFloatDto()\n" +
			"Input parameter 'nsFloat' is a nil pointer")
	}

	nsFloat.isValid = false

	if nsFloat.intElement == nil {
		nsFloat.intElement = new(NumStrIntDto).NewNumStrIntDto()
	}

	if nsFloat.fracElement == nil {
		nsFloat.fracElement = new(NumStrFracDto).NewNumStrFracDto()
	}

	nsFloat.isValid, _ = nsFloat.intElement.IsValid()

	if !nsFloat.isValid {
		return false, errors.New("numStrFloatUtil040.isValidNumStrFloatDto()\n" +
			"NumStrFloatDto integer object is invalid!")
	}

	nsFloat.isValid, _ = nsFloat.fracElement.IsValid()

	if !nsFloat.isValid {
		return false, errors.New("numStrFloatUtil040.isValidNumStrFloatDto()\n" +
			"NumStrFloatDto fraction part object is invalid!")
	}

	return nsFloat.isValid, nil
}
