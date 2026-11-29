package floatmech

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalFloatUtil030 struct {
}

// calcBits calculates the total number of precision bits required
// for a big.Float operation based on integer bits, fractional decimal
// digit count, and an exponent-derived guard margin.
//
// Input Parameters
// ----------------
//
// intBits uint
// The number of bits required for the integer portion of the value.
//
// reqFracDigits uint
// The number of decimal fractional digits required to the right of
// the decimal point.
//
// exp uint
// The exponent magnitude used to derive a guard-bit margin that
// accounts for rounding during big.Float arithmetic.
//
// Return Parameters
// -----------------
//
// uint
// Returns the total number of precision bits, which is the sum of
// intBits, the fractional-digit-to-bits conversion, and the guard
// bit margin.
func (df3 *decimalFloatUtil030) calcBits(
	intBits uint, reqFracDigits uint, exp uint) uint {

	fracBits := uint(math.Ceil(float64(reqFracDigits) * 3.32192809488736))

	guardBits := uint(166 + bits.Len(exp)*2)

	return intBits + fracBits + guardBits
}

// calcBitsSafe calculates the total number of precision bits required
// for a big.Float operation, and validates that the result does not
// exceed big.MaxPrec. Returns an error if the required precision
// exceeds the maximum supported by the math/big package.
//
// Input Parameters
// ----------------
//
// intBits uint64
// The number of bits required for the integer portion of the value.
//
// reqFracDigits uint
// The number of decimal fractional digits required to the right of
// the decimal point.
//
// exp uint
// The exponent magnitude used to derive a guard-bit margin that
// accounts for rounding during big.Float arithmetic.
//
// Return Parameters
// -----------------
//
// uint
// Returns the total number of precision bits, or zero if the
// precision exceeds big.MaxPrec.
//
// error
// Returns an error if the total precision bits exceed big.MaxPrec;
// otherwise returns nil.
func (df3 *decimalFloatUtil030) calcBitsSafe(
	intBits uint64, reqFracDigits uint, exp uint) (uint, error) {

	fracBits := uint64(math.Ceil(float64(reqFracDigits) * 3.32192809488736))

	guardBits := uint64(166 + bits.Len(exp)*2)

	total := intBits + fracBits + guardBits

	if total > uint64(big.MaxPrec) {
		return 0, fmt.Errorf("required precision (%d bits) exceeds big.MaxPrec", total)
	}

	return uint(total), nil
}

//		calcPrecisionSafe calculates the number of precision bits
//		required for a big.Float number to accurately represent
//	 the total number of digits specified by input parameters
//	 'intDigits', 'reqFracDigits' and 'safetyDigits'.
//
//		Input Parameters
//	 ----------------
//
//		intDigits uint
//		The number of integer digits in the floating point number.
//
//		reqFracDigits uint
//		The number of fractional digits to the right of the decimal
//		point in the floating point number.
//
//		safetyDigits	uint
//		The number of extra digit positions added for safety
//
//		Return Parameters
//		-----------------
//
//		uint
//		The total number of precision bits required to accurately
//		represent the subject floating point number.
//
//		error
func (df3 *decimalFloatUtil030) calcPrecisionSafe(
	intDigits uint, reqFracDigits uint, safetyDigits uint) (uint, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0003000.go", // sourceFile
		"decimalFloatUtil030",     // parentType (leave "" if none)
		"calcPrecisionSafe()")     // thisFunction

	totalProjectedDigits := uint64(intDigits + reqFracDigits + safetyDigits)

	totalBaseBits := uint64(math.Ceil(float64(totalProjectedDigits) * 3.32192809488736))

	totalFinalBits := totalBaseBits

	if totalFinalBits > uint64(big.MaxPrec) {

		return 0, errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("intDigits= '%d' reqFracDigits= '%d'", intDigits, reqFracDigits),
			"",
			"",
			"",
			fmt.Sprintf("Calculated Required Precision Bits= '%d'", totalFinalBits),
			fmt.Sprintf("Total Precision Bits '%d' exceeds Maximum Precision Bits '%d'",
				totalFinalBits, big.MaxPrec))
	}

	return uint(totalBaseBits), nil
}

// powFloat raises a big.Float base to an unsigned integer exponent
// using binary exponentiation (square-and-multiply), achieving O(log exp)
// multiplications. All intermediate values are computed at the specified
// precision.
//
// This method is typically called for TIER 1 exponentiation:
//
// TIER 1: Exact Rational Math for moderate exponents & fractional precision
// exponent <= 250 && Required Fractional Digits <= 1000
//
// Input Parameters
// ----------------
//
// base *big.Float
// The base value to be raised to the power of 'exp'.
//
// exp uint
// The non-negative integer exponent. A value of zero returns 1.
//
// prec uint
// The precision (in bits) applied to all intermediate big.Float
// operations and the final result.
//
// Return Parameters
// -----------------
//
// *big.Float
// Returns the result of base raised to the power of exp, computed
// at the specified precision.
func (df3 *decimalFloatUtil030) powFloat(base *big.Float, exp uint, prec uint) *big.Float {

	result := new(big.Float).SetPrec(prec).SetFloat64(1)

	b := new(big.Float).SetPrec(prec).Set(base)

	for exp > 0 {

		if exp&1 == 1 {

			result.Mul(result, b)
		}

		exp >>= 1

		if exp > 0 {

			b.Mul(b, b)
		}
	} // End of for loop

	return result
}

// powRat raises a big.Rat base to an unsigned integer exponent using
// binary exponentiation (square-and-multiply), achieving O(log exp)
// multiplications. Since big.Rat represents exact rational numbers,
// no precision parameter is required.
//
// Input Parameters
// ----------------
//
// base *big.Rat
// The exact rational base value to be raised to the power of 'exp'.
//
// exp uint
// The non-negative integer exponent. A value of zero returns 1/1.
//
// Return Parameters
// -----------------
//
// *big.Rat
// Returns the exact rational result of base raised to the power of exp.
func (df3 *decimalFloatUtil030) powRat(
	base *big.Rat, exp uint) *big.Rat {

	result := big.NewRat(1, 1)

	b := new(big.Rat).Set(base)

	for exp > 0 {

		if exp&1 == 1 {

			result.Mul(result, b)
		}

		exp >>= 1

		if exp > 0 {

			b.Mul(b, b)

		}

	}

	return result
}
