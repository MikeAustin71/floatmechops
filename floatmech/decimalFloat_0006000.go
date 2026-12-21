package floatmech

import (
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil060 struct{}

// cloneInto deep-copies the validated member variable values of
// the source DecimalFloat object into the destination DecimalFloat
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
// source *DecimalFloat
// Pointer to the DecimalFloat object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid
// DecimalFloat object.
//
// dest *DecimalFloat
// Pointer to the destination DecimalFloat object receiving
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
func (decFloatU060 *decimalFloatUtil060) cloneInto(source *DecimalFloat, dest *DecimalFloat) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimal_0006000.go",
		"decimalFloatUtil060",
		"isValidDecimalFloat()")

	if decFloatU060 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decFloatU060 == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'decFloatU060' is a nil pointer")

	}

	if source == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source *DecimalFloat",
			"",
			"",
			"",
			"'source' is nil",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"dest *DecimalFloat",
			"",
			"",
			"",
			"'dest' is nil",
			"Error: Input parameter 'dest' is a nil pointer")
	}

	// cloneInto() ALWAYS validates the source object
	isValid, err := new(decimalFloatUtil100).isValidOnErrorDecimalFloat(source)

	if !isValid || err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil070",
			"isValidOnErrorDecimalFloat(source)",
			"Input parameter 'source' *DecimalFloat failed validation tests",
			"'source' is invalid",
			err)
	}

	dest.val = new(big.Float).SetPrec(source.val.Prec()).SetMode(source.val.Mode()).Set(source.val)

	dest.targetFractionalDigits = source.targetFractionalDigits

	dest.prec = source.prec

	dest.mode = source.mode

	dest.isValid = source.isValid

	return nil
}
