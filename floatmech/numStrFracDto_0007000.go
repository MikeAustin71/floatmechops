package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type numStrFracDtoUtil070 struct{}

func (nsFracDtoUtil70 *numStrFracDtoUtil070) lockPairNumStrFracDtoTypes(
	a *NumStrFracDto, b *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0007000.go",
		"numStrFracDtoUtil070",
		"lockPairNumStrFracDtoTypes()")

	if nsFracDtoUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFracDtoUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrFracDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrFracDto) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"lockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}

func (nsFracDtoUtil70 *numStrFracDtoUtil070) unlockPairNumStrFracDtoTypes(
	a *NumStrFracDto, b *NumStrFracDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrFracDto_0007000.go",
		"numStrFracDtoUtil070",
		"unlockPairNumStrFracDtoTypes()")

	if nsFracDtoUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsFracDtoUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsFracDtoUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrFracDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrFracDto) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}
