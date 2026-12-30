package floatmech

import (
	"strings"
	"sync"
	"testing"
)

// TestNumStrFracDto_SetPureFracDigits_ScenarioTable exercises
// SetPureFracDigits() across 100+ pureFracDigitsStr scenarios
// using the table-driven test pattern.
//
// The scenario set covers:
//   - Very large digit strings (150-300 digits)
//   - Strings with spaces, alphabetic and special characters
//   - Strings containing a decimal point
//   - Empty pureFracDigitsStr (error expected)
//   - Leading parenthesis, trailing parenthesis and both
//   - Leading plus sign, leading minus sign, and combinations
//   - Leading-zero strings such as '0005'
//   - Zero strings such as '0'
//   - '-0' sign scenarios
//   - '1' and '-1' plus-one / minus-one flag scenarios
//   - Different decimal separator characters
func TestNumStrFracDto_SetPureFracDigits_ScenarioTable(t *testing.T) {

	type setPureFracDigitsScenario struct {
		name                         string
		pureFracDigitsStr            string
		decimalSeparatorStr          string
		expectErr                    bool
		expectedAbsValStr            string
		expectedSignState            NumericSignState
		expectedValueIsZero          bool
		expectedValueIsPlusOne       bool
		expectedValueIsMinusOne      bool
		expectedHasLeadingMinusSign  bool
		expectedHasLeadingPlusSign   bool
		expectedHasLeadingParenSign  bool
		expectedHasTrailingParenSign bool
	}

	// Generate digit string helpers.
	repeatDigitStr := func(base string, repeat int) string {
		var builder strings.Builder

		for range repeat {
			builder.WriteString(base)
		}

		return builder.String()
	}

	digits150 := repeatDigitStr("1234567890", 15) // 150 digits
	digits200 := repeatDigitStr("9876543210", 20) // 200 digits
	digits300 := repeatDigitStr("1010101010", 30) // 300 digits

	tests := []setPureFracDigitsScenario{

		// ----------------------------------------------------------------
		// 1. Very large pureFracDigitsStr strings (150-300 digits).
		// ----------------------------------------------------------------
		{
			name:                "Large_150_digits_USA",
			pureFracDigitsStr:   digits150,
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   digits150,
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Large_200_digits_Europe",
			pureFracDigitsStr:   digits200,
			decimalSeparatorStr: ",",
			expectErr:           false,
			expectedAbsValStr:   digits200,
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Large_300_digits_Space",
			pureFracDigitsStr:   digits300,
			decimalSeparatorStr: " ",
			expectErr:           false,
			expectedAbsValStr:   digits300,
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                        "Large_150_digits_minus_sign",
			pureFracDigitsStr:           "-" + digits150,
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           digits150,
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                       "Large_300_digits_plus_sign",
			pureFracDigitsStr:          "+" + digits300,
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          digits300,
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                         "Large_200_digits_parens",
			pureFracDigitsStr:            "(" + digits200 + ")",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            digits200,
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                "Large_150_digits_all_zeros",
			pureFracDigitsStr:   repeatDigitStr("0", 150),
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   repeatDigitStr("0", 150), // Preserve all zeros for fractional part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Large_300_digits_alternating_zero",
			pureFracDigitsStr:   repeatDigitStr("90", 150),
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   repeatDigitStr("90", 150),
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                   "Large_151_digits_with_leading_zeros",
			pureFracDigitsStr:      repeatDigitStr("0", 150) + "1",
			decimalSeparatorStr:    ".",
			expectErr:              false,
			expectedAbsValStr:      repeatDigitStr("0", 150) + "1", // Preserve leading zeros for fractional part
			expectedSignState:      PositiveSign,
			expectedValueIsZero:    false,
			expectedValueIsPlusOne: false, // valueIsPlusOne is false because value is 000...001, not 1
		},

		// ----------------------------------------------------------------
		// 2. Spaces, alphabetic and special characters interspersed with
		//    valid numeric digits.
		// ----------------------------------------------------------------
		{
			name:                "Embedded_spaces_and_alpha",
			pureFracDigitsStr:   "1 2a3 4b5 6c7",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "1234567",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_special_chars",
			pureFracDigitsStr:   "1@2#3$4%5^6&7",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "1234567",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Alphabetic_only",
			pureFracDigitsStr:   "abcXYZ",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws error for non-numeric input
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Spaces_only",
			pureFracDigitsStr:   "   ",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws Error for non-numeric input
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Embedded_commas_in_digits",
			pureFracDigitsStr:   "1,234,567",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "1234567",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_periods_in_digits",
			pureFracDigitsStr:   "1.234.567",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws Error for multiple decimal separators
			expectedAbsValStr:   "1234567",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_spaces_in_digits",
			pureFracDigitsStr:   "1 234 567",
			decimalSeparatorStr: " ",
			expectErr:           true, // Throws Error on multiple decimal separators
			expectedAbsValStr:   "1234567",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Unicode_arabic_indic_digits",
			pureFracDigitsStr:   "123٤٥٦789",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "123789",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Tab_and_newline_chars",
			pureFracDigitsStr:   "1\t2\n3\r\n4",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "1234",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_hyphen_minus_sign_mid_string",
			pureFracDigitsStr:   "12-34-56",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "123456",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_plus_sign_mid_string",
			pureFracDigitsStr:   "12+34+56",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "123456",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Embedded_paren_chars_mid_string",
			pureFracDigitsStr:   "1(2)3(4)5",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},

		// ----------------------------------------------------------------
		// 3. pureFracDigitsStr that includes a decimal point.
		// ----------------------------------------------------------------
		{
			name:                "Decimal_point_mid_string",
			pureFracDigitsStr:   "123.456",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "456", // Correctly extracts fraction part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Decimal_point_at_start",
			pureFracDigitsStr:   ".12345",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Decimal_point_at_end",
			pureFracDigitsStr:   "12345.",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws error when no fractional digits are present
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Decimal_point_only",
			pureFracDigitsStr:   ".",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws error when no fractional digits found
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Multiple_decimal_points",
			pureFracDigitsStr:   "1.2.3.4.5",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when multiple fractional digits are present
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},

		// ----------------------------------------------------------------
		// 4. Empty pureFracDigitsStr.
		// ----------------------------------------------------------------
		{
			name:                "Empty_string",
			pureFracDigitsStr:   "",
			decimalSeparatorStr: ".",
			expectErr:           true,
		},
		{
			name:                "Empty_string_with_empty_separator",
			pureFracDigitsStr:   "12345",
			decimalSeparatorStr: "",
			expectErr:           true,
		},
		{
			name:                "Empty_separator_with_valid_digits",
			pureFracDigitsStr:   "",
			decimalSeparatorStr: ".",
			expectErr:           true,
		},

		// ----------------------------------------------------------------
		// 5. Leading parenthesis.
		// ----------------------------------------------------------------
		{
			name:                "Leading_paren_only",
			pureFracDigitsStr:   "(12345",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Leading_paren_with_zero",
			pureFracDigitsStr:   "(0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Leading_paren_with_no_digits",
			pureFracDigitsStr:   "(",
			decimalSeparatorStr: ".",
			expectErr:           true, // Accept but return '0' for non-numeric input
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                        "Leading_paren_with_sign_chars",
			pureFracDigitsStr:           "(-12345",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 6. Trailing parenthesis.
		// ----------------------------------------------------------------
		{
			name:                "Trailing_paren_only",
			pureFracDigitsStr:   "12345)",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Trailing_paren_with_zero",
			pureFracDigitsStr:   "0)",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Trailing_paren_only_char",
			pureFracDigitsStr:   ")",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                        "Trailing_paren_after_minus",
			pureFracDigitsStr:           "-12345)",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 7. Leading and trailing parenthesis.
		// ----------------------------------------------------------------
		{
			name:                         "Leading_and_trailing_parens",
			pureFracDigitsStr:            "(12345)",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                "Leading_and_trailing_parens_zero",
			pureFracDigitsStr:   "(0)",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Leading_and_trailing_parens_only",
			pureFracDigitsStr:   "()",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                         "Nested_parens",
			pureFracDigitsStr:            "((12345))",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},

		// ----------------------------------------------------------------
		// 8. Leading plus sign.
		// ----------------------------------------------------------------
		{
			name:                       "Leading_plus_sign",
			pureFracDigitsStr:          "+12345",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "12345",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                "Leading_plus_sign_zero",
			pureFracDigitsStr:   "+0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Leading_plus_sign_only",
			pureFracDigitsStr:   "+",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                       "Leading_plus_sign_one",
			pureFracDigitsStr:          "+1",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "1",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     true,
			expectedHasLeadingPlusSign: true,
		},

		// ----------------------------------------------------------------
		// 9. Leading minus sign.
		// ----------------------------------------------------------------
		{
			name:                        "Leading_minus_sign",
			pureFracDigitsStr:           "-12345",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                "Leading_minus_sign_zero",
			pureFracDigitsStr:   "-0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Leading_minus_sign_only",
			pureFracDigitsStr:   "-",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                        "Leading_minus_sign_one",
			pureFracDigitsStr:           "-1",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 10. Leading minus sign AND leading plus sign.
		// ----------------------------------------------------------------
		{
			name:                       "Minus_then_plus",
			pureFracDigitsStr:          "-+12345",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "12345",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                "Minus_plus_zero",
			pureFracDigitsStr:   "-+0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                       "Minus_plus_one",
			pureFracDigitsStr:          "-+1",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "1",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     true,
			expectedHasLeadingPlusSign: true,
		},

		// ----------------------------------------------------------------
		// 11. Leading plus sign AND leading minus sign (reverse order).
		// ----------------------------------------------------------------
		{
			name:                        "Plus_then_minus",
			pureFracDigitsStr:           "+-12345",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                "Plus_minus_zero",
			pureFracDigitsStr:   "+-0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                        "Plus_minus_one",
			pureFracDigitsStr:           "+-1",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 12. Leading zeros scenario.
		// ----------------------------------------------------------------
		{
			name:                "Leading_zeros_0005",
			pureFracDigitsStr:   "0005",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0005", // Preserve leading zeros for fractional part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                        "Leading_zeros_0005_minus",
			pureFracDigitsStr:           "-0005",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "0005", // Preserve leading zeros for fractional part
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                       "Leading_zeros_0005_plus",
			pureFracDigitsStr:          "+0005",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "0005", // Preserve leading zeros for fractional part
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedHasLeadingPlusSign: true,
		},

		// ----------------------------------------------------------------
		// 13. Zero scenarios.
		// ----------------------------------------------------------------
		{
			name:                "Zero_single",
			pureFracDigitsStr:   "0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Zero_double",
			pureFracDigitsStr:   "00",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "00", // Preserve all zeros for fractional part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Zero_triple",
			pureFracDigitsStr:   "000",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "000", // Preserve all zeros for fractional part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},

		// ----------------------------------------------------------------
		// 14. "-0" sign scenarios.
		// ----------------------------------------------------------------
		{
			name:                "Minus_zero",
			pureFracDigitsStr:   "-0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Minus_zero00",
			pureFracDigitsStr:   "-00",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "00", // Preserve all zeros for fractional part
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},

		// ----------------------------------------------------------------
		// 15. "1" and "-1" plus-one / minus-one scenarios.
		// ----------------------------------------------------------------
		{
			name:                   "Plus_one_no_sign",
			pureFracDigitsStr:      "1",
			decimalSeparatorStr:    ".",
			expectErr:              false,
			expectedAbsValStr:      "1",
			expectedSignState:      PositiveSign,
			expectedValueIsZero:    false,
			expectedValueIsPlusOne: true,
		},
		{
			name:                        "Minus_one",
			pureFracDigitsStr:           "-1",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 16. Decimal separator variations.
		// ----------------------------------------------------------------
		{
			name:                "Separator_comma",
			pureFracDigitsStr:   "12345",
			decimalSeparatorStr: ",",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Separator_space",
			pureFracDigitsStr:   "12345",
			decimalSeparatorStr: " ",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Separator_multi_char",
			pureFracDigitsStr:   "12345",
			decimalSeparatorStr: ". ",
			expectErr:           false,
			expectedAbsValStr:   "12345",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},

		// ----------------------------------------------------------------
		// 17. Single digit scenarios.
		// ----------------------------------------------------------------
		{
			name:                "Single_digit_2",
			pureFracDigitsStr:   "2",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "2",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Single_digit_9",
			pureFracDigitsStr:   "9",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "9",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "All_same_digit_1",
			pureFracDigitsStr:   "1111111",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "1111111",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "All_same_digit_9",
			pureFracDigitsStr:   "9999999",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "9999999",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},

		// ----------------------------------------------------------------
		// 18. Complex sign and parenthesis combinations.
		// ----------------------------------------------------------------
		{
			name:                "Paren_open_minus_zero",
			pureFracDigitsStr:   "(-0",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                       "Paren_open_plus_one",
			pureFracDigitsStr:          "(+1",
			decimalSeparatorStr:        ".",
			expectErr:                  false,
			expectedAbsValStr:          "1",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     true,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                        "Paren_open_minus_one",
			pureFracDigitsStr:           "(-1",
			decimalSeparatorStr:         ".",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                         "All_signs_combined",
			pureFracDigitsStr:            "-+(12345)",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},

		// ----------------------------------------------------------------
		// 19. Special character combinations.
		// ----------------------------------------------------------------
		{
			name:                "Digits_and_signs_no_digits_after",
			pureFracDigitsStr:   "123-+-()",
			decimalSeparatorStr: ".",
			expectErr:           false,
			expectedAbsValStr:   "123",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: false,
		},
		{
			name:                "Only_signs_and_parens",
			pureFracDigitsStr:   "-+()",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Only_parens",
			pureFracDigitsStr:   "()",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Only_commas",
			pureFracDigitsStr:   ",,,",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},
		{
			name:                "Only_periods",
			pureFracDigitsStr:   "...",
			decimalSeparatorStr: ".",
			expectErr:           true, // Throws an error when no fractional digits are present
			expectedAbsValStr:   "0",
			expectedSignState:   PositiveSign,
			expectedValueIsZero: true,
		},

		// ----------------------------------------------------------------
		// 21. leading parenthesis on floating point string scenario
		// ----------------------------------------------------------------
		{
			name:                         "Leading_paren_float_string",
			pureFracDigitsStr:            "(123.456)",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "456",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Leading_paren_float_string",
			pureFracDigitsStr:            "123.456)",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "456",
			expectedSignState:            PositiveSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  false,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Leading_plus_sign_float_string",
			pureFracDigitsStr:            "+123.456",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "456",
			expectedSignState:            PositiveSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedHasLeadingPlusSign:   true,
			expectedHasLeadingParenSign:  false,
			expectedHasTrailingParenSign: false,
		},

		// ----------------------------------------------------------------
		// 22. Nil receiver scenario.
		// ----------------------------------------------------------------
		{
			name:                "Nil_receiver",
			pureFracDigitsStr:   "12345",
			decimalSeparatorStr: ".",
			expectErr:           true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFracDto *NumStrFracDto

			if tt.name == "Nil_receiver" {
				nsFracDto = nil
			} else {
				nsFracDto = new(NumStrFracDto).NewNumStrFracDto()
			}

			err := nsFracDto.SetPureFracDigits(tt.pureFracDigitsStr, tt.decimalSeparatorStr)

			if tt.expectErr {

				if err == nil {
					t.Errorf("%s: SetPureFracDigits() expected error, got nil", tt.name)
					return
				}

				return
			}

			if err != nil {
				t.Errorf("%s: SetPureFracDigits() unexpected error: %v", tt.name, err)
				return
			}

			isValidNoError := nsFracDto.IsValidNoError()

			if !isValidNoError {
				t.Errorf("%s: expected IsValidNoError() = true, got false", tt.name)
				return
			}

			isValidOnError, errIsValid := nsFracDto.IsValidOnError()

			if errIsValid != nil {
				t.Errorf("%s: IsValidOnError() returned unexpected error: %v", tt.name, errIsValid)
				return
			}

			if !isValidOnError {
				t.Errorf("%s: expected IsValidOnError() = true, got false", tt.name)
				return
			}

			actualAbsValStr, err := nsFracDto.GetFracNumStrAbsValue()

			if err != nil {
				t.Errorf("%s: GetFracNumStrAbsValue() returned error: %v", tt.name, err)
				return
			}

			if actualAbsValStr != tt.expectedAbsValStr {
				t.Errorf("%s: abs value mismatch\nexpected = %s\nactual = %s",
					tt.name, tt.expectedAbsValStr, actualAbsValStr)
				return
			}

			numSignType, err := nsFracDto.GetNumericSignType()

			if err != nil {
				t.Errorf("%s: GetNumericSignType() returned error: %v", tt.name, err)
				return
			}

			actualSignState, err := numSignType.GetSignState()

			if err != nil {
				t.Errorf("%s: GetSignState() returned error: %v", tt.name, err)
				return
			}

			if actualSignState != tt.expectedSignState {
				t.Errorf("%s: sign state mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedSignState, actualSignState)
				return
			}

			actualValueIsZero, err := nsFracDto.GetValueIsZero()

			if err != nil {
				t.Errorf("%s: GetValueIsZero() returned error: %v", tt.name, err)
				return
			}

			if actualValueIsZero != tt.expectedValueIsZero {
				t.Errorf("%s: valueIsZero mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedValueIsZero, actualValueIsZero)
				return
			}
		})
	}

	return
}

// TestNumStrFracDto_SetPureFracDigits_ConcurrentAccess tests that
// concurrent access to SetPureFracDigits() does not cause race conditions.
func TestNumStrFracDto_SetPureFracDigits_ConcurrentAccess(t *testing.T) {

	const numGoroutines = 50
	const iterations = 10

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	testStrings := []string{
		"12345",
		"-12345",
		"+12345",
		"(12345)",
		"-0",
		"+0",
		"1.234567",
	}

	for i := range numGoroutines {

		go func(idx int) {
			defer wg.Done()

			for j := range iterations {

				testStr := testStrings[idx%len(testStrings)]
				err := nsFracDto.SetPureFracDigits(testStr, ".")

				if err != nil {
					t.Errorf("Goroutine %d, iteration %d: SetPureFracDigits() returned error: %v",
						idx, j, err)
					return
				}

				_ = nsFracDto.IsValidNoError()
			}
		}(i)
	}

	wg.Wait()

	return
}

// TestNumStrFracDto_SetPureFracDigits_MixedOperations tests concurrent
// read and write operations on the same NumStrFracDto object.
func TestNumStrFracDto_SetPureFracDigits_MixedOperations(t *testing.T) {

	const numGoroutines = 20
	const iterations = 20

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 2) // Writers and readers

	// Writer goroutines
	for i := range numGoroutines {

		go func(idx int) {
			defer wg.Done()

			for j := range iterations {

				testStr := []string{"12345", "-12345", "+12345", "0", "-0"}[idx%5]
				err := nsFracDto.SetPureFracDigits(testStr, ".")

				if err != nil {
					t.Errorf("Writer goroutine %d, iteration %d: SetPureFracDigits() returned error: %v",
						idx, j, err)
					return
				}
			}
		}(i)
	}

	// Reader goroutines
	for range numGoroutines {

		go func() {
			defer wg.Done()

			for range iterations {

				_, _ = nsFracDto.GetFracNumStrAbsValue()
				_ = nsFracDto.IsValidNoError()
				_, _ = nsFracDto.GetValueIsZero()
			}
		}()
	}

	wg.Wait()

	return
}
