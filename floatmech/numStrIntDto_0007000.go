package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type numStrIntDtoUtil070 struct{}

func (nsiDtoUtil070 *numStrIntDtoUtil070) lockPairNumStrIntDtoTypes(
	a *NumStrIntDto, b *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0007000.go",
		"numStrIntDtoUtil070",
		"lockPairNumStrIntDtoTypes()")

	if nsiDtoUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil070' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrIntDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrIntDto) is a nil pointer")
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

func (nsiDtoUtil070 *numStrIntDtoUtil070) unlockPairNumStrIntDtoTypes(
	a *NumStrIntDto, b *NumStrIntDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0007000.go",
		"numStrIntDtoUtil070",
		"unlockPairNumStrIntDtoTypes()")

	if nsiDtoUtil070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsiDtoUtil070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsiDtoUtil070' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumStrIntDto) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumStrIntDto) is a nil pointer")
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
