package floatmech

import (
	"fmt"
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil050 struct{}

// getDecFloatFromNumStrDto constructs a DecimalFloat value from a
// parsed NumStrFloatDto, using the target fractional digit count and
// a caller-specified rounding mode. It calculates the required
// precision bits (with 5 safety digits), parses the combined
// integer/fractional string into a big.Float, applies the sign,
// and performs round-trip string validation to confirm the value
// was parsed correctly.
//
// Input Parameters
// ----------------
//
// numStrFloatStatus NumStrFloatDto
// A pre-parsed numeric string DTO containing the integer runes,
// fractional runes, numeric sign, integer digit count, and
// fractional digit count. Must represent a floating point number.
//
// targetFractionalDigits uint
// The desired number of fractional digits in the resulting
// DecimalFloat. If greater than the DTO's existing fractional
// digit count, the precision calculation is raised to match.
//
// mode big.RoundingMode
// The rounding mode applied to the underlying big.Float value.
//
// Return Parameters
// -----------------
//
// *DecimalFloat
// Returns a DecimalFloat containing the big.Float value, target
// fractional digits, rounding mode, and actual precision bits.
//
// error
// Returns an error if the input is not a floating point number,
// precision exceeds big.MaxPrec, the big.Float parse fails, the
// rounding mode or precision is not preserved, or the round-trip
// string validation fails.
func (df5 *decimalFloatUtil050) getDecFloatFromNumStrDto(
	numStrFloatStatus *NumStrFloatDto,
	targetFractionalDigits uint,
	mode big.RoundingMode) (*DecimalFloat, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0005000.go",    // sourceFile
		"decimalFloatUtil050",        // parentType (leave "" if none)
		"getDecFloatFromNumStrDto()") // thisFunction

	if !numStrFloatStatus.numType.IsFloatingPoint() {

		return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
			"Input numStrFloatStatus.NumType.IsFloatingPoint() == false",
			"",
			"",
			"",
			"numStrFloatStatus is NOT a floating point number.",
			"Error: Input Parameter 'numStrFloatStatus' MUST BE a floating point number.")
	}

	newFracElementDto := numStrFloatStatus.GetFracElementFloatDto()

	numFractionalDigits, err := newFracElementDto.GetNumberOfFracDigits()

	if err != nil {

		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"FracStrElementFloatDto",
			"GetNumberOfFracDigits()",
			"numFractionalDigits, err := newFracElementDto.GetNumberOfFracDigits()",
			"",
			err)

	}

	numFractionalDigits = max(targetFractionalDigits,
		numFractionalDigits)

	numOfIntDigits, err := numStrFloatStatus.GetNumIntegerDigits()

	if err != nil {

		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFloatDto",
			"numStrFloatStatus.GetNumIntegerDigits()",
			"",
			"",
			err)

	}

	safetyDigits := uint(5)

	totalPrecisionBits, err := new(decimalFloatUtil030).calcPrecisionSafe(
		numOfIntDigits, numFractionalDigits, safetyDigits)

	if err != nil {
		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"decimalFloatUtil030",
			"calcPrecisionSafe",
			fmt.Sprintf("numOfIntDigits= %d numFractionalDigits= %d safetyDigits= %d", numOfIntDigits, numFractionalDigits, safetyDigits),
			"",
			err)
	}

	numFloatStr, err := numStrFloatStatus.GetAbsValFloatNumStr()

	if err != nil {
		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFloatDto",
			"GetAbsValFloatNumStr()",
			"",
			"",
			err)
	}

	decFloat := new(DecimalFloat)
	var ok bool

	decFloat.val, ok = new(big.Float).SetPrec(totalPrecisionBits).SetMode(mode).SetString(numFloatStr)

	if !ok {
		return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
			"bigDec, ok := new(big.Float).SetPrec(totalPrecisionBits).SetString(numFloatStr)",
			"",
			"",
			"",
			fmt.Sprintf("totalPrecisionBits= '%d' numFloatStr= '%s'", totalPrecisionBits, numFloatStr),
			"Error: ok=false; SetString() Failed!")
	}

	decFloat.targetFractionalDigits = targetFractionalDigits

	// Store the caller-requested rounding Mode
	decFloat.mode = mode

	if decFloat.mode != mode {
		bFloatHlpr := new(bigFloatHelper0020)

		decFloatMode := bFloatHlpr.getRoundingModeToStr(decFloat.mode)
		inputMode := bFloatHlpr.getRoundingModeToStr(mode)

		return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
			"if decFloat.mode != Input mode",
			"",
			"",
			"",
			fmt.Sprintf("decFloat.mode = '%s' Input mode = '%s'", decFloatMode, inputMode),
			"Error: Decimal Float rounding mode conversion failed!")
	}

	// Set negative if required
	if numStrFloatStatus.numericSign.IsNegative() {
		decFloat.val.Neg(decFloat.val)
		numFloatStr = "-" + numFloatStr
	}

	// Returns Big Float Mantissa Precision
	decFloat.prec = decFloat.val.Prec()

	if decFloat.prec != totalPrecisionBits {

		return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
			"if decFloat.prec != totalPrecisionBits",
			"",
			"",
			"",
			fmt.Sprintf("decFloat.prec = '%d' Calculated Precision Bits = '%d'", decFloat.prec, totalPrecisionBits),
			"Error: Decimal Float precision conversion failed!")
	}

	actualFloatStr := decFloat.val.Text('f', int(targetFractionalDigits))

	expectedFracRunes := make([]rune, targetFractionalDigits)
	copy(expectedFracRunes, numStrFloatStatus.fracElement.fracDigitsAbsValue)
	for i := range expectedFracRunes {
		if int(i) >= len(numStrFloatStatus.fracElement.fracDigitsAbsValue) {
			expectedFracRunes[i] = '0'
		}
	}

	signPrefix := ""
	if numStrFloatStatus.numericSign.IsNegative() {
		signPrefix = "-"
	}
	expectedFloatStr := signPrefix + string(numStrFloatStatus.intElement.intDigitsAbsValue) + "." +
		string(expectedFracRunes)

	if actualFloatStr != expectedFloatStr {

		return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
			"if actualFloatStr != expectedFloatStr",
			"",
			"",
			"",
			fmt.Sprintf("actualFloatStr = '%s' Expected FloatStr = '%s'", actualFloatStr, expectedFloatStr),
			"Error: Decimal Float value to string conversion failed!")

	}

	return decFloat, nil
}
