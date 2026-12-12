package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type decimalFloatUtil080 struct{}

func (decFloatU080 *decimalFloatUtil080) setInvalidDecFloat(decFloat *DecimalFloat) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimal_0008000.go",
		"decimalFloatUtil080",
		"setInvalidDecFloat()")

	if decFloatU080 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU080 == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decFloatU070' is a nil pointer")

	}

	if decFloat == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloat == nil",
			"",
			"",
			"",
			"'decFloat' is nil",
			"Error: Input parameter 'decFloat' is a nil pointer")
	}

	err := new(decimalFloatUtil090).setValidZeroDecFloat(decFloat)

	if err != nil {

		decFloat.isValid = false

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil090",
			"setValidZeroDecFloat(decFloat)",
			"",
			"",
			err)
	}

	decFloat.isValid = false

	return nil
}
