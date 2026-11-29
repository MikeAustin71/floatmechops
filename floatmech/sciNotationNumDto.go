package floatmech

// SciNotationNumDto encapsulates the elements necessary to
// generate a numeric value expressed in Scientific Notation.
//
// FYI: 'Dto' = Data Transfer Object
//
// Example Scientific Notation
//
//	2.652e+8
//
//	significand 		= '2.652'
//	significand integer digits = '2'
//	mantissa				= significand factional digits = '.652'
//	exponent    		= '8'  (10^8)
type SciNotationNumDto struct {
	significand NumStrFloatDto // The significand consists of the leading integer and
	//	fractional digits of the scientific notation.
	exponent            NumStrIntDto           // The exponent portion of the scientific notation string
	exponentChar        rune                   // 	defaults to 'e'. May be customized to 'E'
	exponentLeadingSign LeadingNumericSignType // If true, positive exponent values are
	// 	prefixed with a leading plus (+) sign.
	//  '2.652e+8'
}
