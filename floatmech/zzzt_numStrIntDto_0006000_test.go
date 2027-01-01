package floatmech

import (
	"strings"
	"testing"
)

// TestNumStrIntDto_SetPureIntDigits_00010 exercises
// SetPureIntDigits() across 75 pureIntDigitsStr scenarios
// using the table-driven test pattern.
//
// The scenario set covers:
//   - Very large digit strings (150-300 digits); 'numIntegerDigits'
//     must report the number of digits actually parsed (i.e. the rune
//     count), verified via IsValid() plus GetIntNumStrAbsValueStr().
//   - Strings with spaces, alphabetic and special characters
//     interspersed with valid numeric digits.
//   - Strings containing a decimal point.
//   - Empty pureIntDigitsStr (error expected).
//   - Leading parenthesis, trailing parenthesis and both.
//   - Leading plus sign, leading minus sign, and the combinations
//     '(-' and '(-' style double-sign sequences.
//   - Leading-zero strings such as '0005' (expected digits '5')
//     and zero strings such as '0' (expected valueIsZero = true).
//   - '-0' (expected numericSign = positive, valueIsZero = true).
//   - '1' and '-1' plus-one / minus-one flag scenarios.
//   - Different thousands separator characters: the USA comma (','),
//     the European period ('.'), the European space (' '), and
//     multi-character separators.
//
// Every scenario validates the final NumStrIntDto object by calling
// IsValidNoError() and IsValidOnError().
func TestNumStrIntDto_SetPureIntDigits_00010(t *testing.T) {

	type setPureIntDigitsScenario struct {
		name                         string
		pureIntDigitsStr             string
		decimalSeparatorStr          string
		thousandsSeparatorStr        string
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

	tests := []setPureIntDigitsScenario{

		// ----------------------------------------------------------------
		// 1. Very large pureIntDigitsStr strings (150-300 digits).
		//    numIntegerDigits must correctly reflect the number of runes.
		// ----------------------------------------------------------------
		{
			name:                    "Large_150_digits_USA",
			pureIntDigitsStr:        digits150,
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       digits150,
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Large_200_digits_Europe_Period",
			pureIntDigitsStr:        digits200,
			thousandsSeparatorStr:   ".",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       digits200,
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Large_300_digits_Europe_Space",
			pureIntDigitsStr:        digits300,
			thousandsSeparatorStr:   " ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       digits300,
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                        "Large_150_digits_minus_sign",
			pureIntDigitsStr:            "-" + digits150,
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           digits150,
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                       "Large_300_digits_plus_sign",
			pureIntDigitsStr:           "+" + digits300,
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          digits300,
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     false,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                         "Large_200_digits_parens",
			pureIntDigitsStr:             "(" + digits200 + ")",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            digits200,
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                    "Large_150_digits_all_zeros",
			pureIntDigitsStr:        repeatDigitStr("0", 150),
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Large_300_digits_alternating_zero",
			pureIntDigitsStr:        repeatDigitStr("90", 150),
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       repeatDigitStr("90", 150),
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Large_151_digits_with_leading_zeros",
			pureIntDigitsStr:        repeatDigitStr("0", 150) + "1",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  true,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 2. Spaces, alphabetic and special characters interspersed with
		//    valid numeric digits.
		// ----------------------------------------------------------------
		{
			name:                    "Embedded_spaces_and_alpha",
			pureIntDigitsStr:        "1 2a3 4b5 6c7",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_special_chars",
			pureIntDigitsStr:        "1@2#3$4%5^6&7",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                  "Alphabetic_only",
			pureIntDigitsStr:      "abcXYZ",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Spaces_only",
			pureIntDigitsStr:      "   ",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                    "Embedded_commas_in_digits_USA",
			pureIntDigitsStr:        "1,234,567",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_periods_in_digits_Europe",
			pureIntDigitsStr:        "1.234.567",
			thousandsSeparatorStr:   ".",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_spaces_in_digits_Europe",
			pureIntDigitsStr:        "1 234 567",
			thousandsSeparatorStr:   " ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Unicode_arabic_indic_digits",
			pureIntDigitsStr:        "123٤٥٦789",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "123789",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_fullwidth_digits",
			pureIntDigitsStr:        "12345",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Tab_and_newline_chars",
			pureIntDigitsStr:        "1\t2\n3\r\n4",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_hyphen_minus_sign_mid_string",
			pureIntDigitsStr:        "12-34-56",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "123456",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_plus_sign_mid_string",
			pureIntDigitsStr:        "12+34+56",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "123456",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Embedded_paren_chars_mid_string",
			pureIntDigitsStr:        "1(2)3(4)5",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 3. pureIntDigitsStr that includes a decimal point.
		// ----------------------------------------------------------------
		{
			name:                    "Decimal_point_mid_string",
			pureIntDigitsStr:        "123.456",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "123456",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Decimal_point_as_thousands_separator_Europe",
			pureIntDigitsStr:        "1.234.567",
			thousandsSeparatorStr:   ".",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Decimal_point_at_start",
			pureIntDigitsStr:        ".12345",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Decimal_point_at_end",
			pureIntDigitsStr:        "12345.",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                  "Decimal_point_only",
			pureIntDigitsStr:      ".",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                    "Multiple_decimal_points",
			pureIntDigitsStr:        "1.2.3.4.5",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Decimal_point_with_comma_separator",
			pureIntDigitsStr:        "1,234.567",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Decimal_point_with_space_separator",
			pureIntDigitsStr:        "1 234.567",
			thousandsSeparatorStr:   " ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 4. Empty pureIntDigitsStr.
		// ----------------------------------------------------------------
		{
			name:                  "Empty_string",
			pureIntDigitsStr:      "",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Empty_string_with_empty_separator",
			pureIntDigitsStr:      "12345",
			thousandsSeparatorStr: "",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Empty_separator_with_valid_digits",
			pureIntDigitsStr:      "",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},

		// ----------------------------------------------------------------
		// 5. Leading parenthesis.
		// ----------------------------------------------------------------
		{
			name:                        "Leading_paren_only",
			pureIntDigitsStr:            "(12345",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingParenSign: false,
		},
		{
			name:                        "Leading_paren_with_zero",
			pureIntDigitsStr:            "(0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingParenSign: false,
		},
		{
			name:                  "Leading_paren_with_no_digits",
			pureIntDigitsStr:      "(",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                        "Leading_paren_with_sign_chars",
			pureIntDigitsStr:            "(-12345",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingParenSign: false,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 6. Trailing parenthesis.
		// ----------------------------------------------------------------
		{
			name:                         "Trailing_paren_only",
			pureIntDigitsStr:             "12345)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            PositiveSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasTrailingParenSign: false,
		},
		{
			name:                         "Trailing_paren_with_zero",
			pureIntDigitsStr:             "0)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "0",
			expectedSignState:            PositiveSign,
			expectedValueIsZero:          true,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasTrailingParenSign: false,
		},
		{
			name:                  "Trailing_paren_only_char",
			pureIntDigitsStr:      ")",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                        "Trailing_paren_after_minus",
			pureIntDigitsStr:            "-12345)",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 7. Leading and trailing parenthesis.
		// ----------------------------------------------------------------
		{
			name:                         "Leading_and_trailing_parens",
			pureIntDigitsStr:             "(12345)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Leading_and_trailing_parens_zero",
			pureIntDigitsStr:             "(0)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "0",
			expectedSignState:            PositiveSign,
			expectedValueIsZero:          true,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingParenSign:  false,
			expectedHasTrailingParenSign: false,
		},
		{
			name:                  "Leading_and_trailing_parens_only",
			pureIntDigitsStr:      "()",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                         "Nested_parens",
			pureIntDigitsStr:             "((12345))",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},

		// ----------------------------------------------------------------
		// 8. Leading plus sign.
		// ----------------------------------------------------------------
		{
			name:                       "Leading_plus_sign",
			pureIntDigitsStr:           "+12345",
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          "12345",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     false,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                       "Leading_plus_sign_zero",
			pureIntDigitsStr:           "+0",
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          "0",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        true,
			expectedValueIsPlusOne:     false,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: false,
		},
		{
			name:                  "Leading_plus_sign_only",
			pureIntDigitsStr:      "+",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                       "Leading_plus_sign_one",
			pureIntDigitsStr:           "+1",
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          "1",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     true,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: true,
		},

		// ----------------------------------------------------------------
		// 9. Leading minus sign.
		// ----------------------------------------------------------------
		{
			name:                        "Leading_minus_sign",
			pureIntDigitsStr:            "-12345",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Leading_minus_sign_zero",
			pureIntDigitsStr:            "-0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
		},
		{
			name:                  "Leading_minus_sign_only",
			pureIntDigitsStr:      "-",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                        "Leading_minus_sign_one",
			pureIntDigitsStr:            "-1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// 10. Leading minus sign AND leading plus sign.
		// ----------------------------------------------------------------
		{
			name:                        "Minus_then_plus",
			pureIntDigitsStr:            "-+12345",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
			expectedHasLeadingPlusSign:  true,
		},
		{
			name:                        "Minus_plus_zero",
			pureIntDigitsStr:            "-+0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
			expectedHasLeadingPlusSign:  false,
		},
		{
			name:                        "Minus_plus_one",
			pureIntDigitsStr:            "-+1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      true,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
			expectedHasLeadingPlusSign:  true,
		},

		// ----------------------------------------------------------------
		// 11. Leading plus sign AND leading minus sign (reverse order).
		// ----------------------------------------------------------------
		{
			name:                        "Plus_then_minus",
			pureIntDigitsStr:            "+-12345",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "12345",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingPlusSign:  false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Plus_minus_zero",
			pureIntDigitsStr:            "+-0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingPlusSign:  false,
			expectedHasLeadingMinusSign: false,
		},
		{
			name:                        "Plus_minus_one",
			pureIntDigitsStr:            "+-1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingPlusSign:  false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Parens_Plus_345",
			pureIntDigitsStr:            "(+345)",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "345",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingPlusSign:  true,
			expectedHasLeadingMinusSign: false,
		},

		// ----------------------------------------------------------------
		// 12. pureIntDigitsStr = 0005 expected value 5.
		// ----------------------------------------------------------------
		{
			name:                    "Leading_zeros_0005",
			pureIntDigitsStr:        "0005",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "5",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                        "Leading_zeros_0005_minus",
			pureIntDigitsStr:            "-0005",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "5",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                       "Leading_zeros_0005_plus",
			pureIntDigitsStr:           "+0005",
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          "5",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     false,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                         "Leading_zeros_0005_parens",
			pureIntDigitsStr:             "(0005)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "5",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},

		// ----------------------------------------------------------------
		// 13. pureIntDigitsStr = 0 expected valueIsZero = true.
		// ----------------------------------------------------------------
		{
			name:                    "Zero_single",
			pureIntDigitsStr:        "0",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Zero_double",
			pureIntDigitsStr:        "00",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Zero_triple",
			pureIntDigitsStr:        "000",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Zero_with_thousands_separator",
			pureIntDigitsStr:        "0,000",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 14. pureIntDigitsStr = "-0" expected numericSign = positive.
		// ----------------------------------------------------------------
		{
			name:                        "Minus_zero",
			pureIntDigitsStr:            "-0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
		},
		{
			name:                        "Minus_zero00",
			pureIntDigitsStr:            "-00",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
		},
		{
			name:                        "Minus_zero000",
			pureIntDigitsStr:            "-000",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingMinusSign: false,
		},

		// ----------------------------------------------------------------
		// 15. pureIntDigitsStr = "1" expected valueIsPlusOne = true,
		//     valueIsMinusOne = false.
		// ----------------------------------------------------------------
		{
			name:                    "Plus_one_no_sign",
			pureIntDigitsStr:        "1",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  true,
			expectedValueIsMinusOne: false,
		},
		{
			name:                       "Plus_one_with_plus_sign",
			pureIntDigitsStr:           "+1",
			thousandsSeparatorStr:      ",",
			decimalSeparatorStr:        "",
			expectErr:                  false,
			expectedAbsValStr:          "1",
			expectedSignState:          PositiveSign,
			expectedValueIsZero:        false,
			expectedValueIsPlusOne:     true,
			expectedValueIsMinusOne:    false,
			expectedHasLeadingPlusSign: true,
		},
		{
			name:                    "Plus_one_leading_zeros",
			pureIntDigitsStr:        "001",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  true,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Plus_one_with_period_separator",
			pureIntDigitsStr:        "1",
			thousandsSeparatorStr:   ".",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  true,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Plus_one_with_space_separator",
			pureIntDigitsStr:        "1",
			thousandsSeparatorStr:   " ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  true,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 16. pureIntDigitsStr = "-1" expected valueIsPlusOne = false,
		//     valueIsMinusOne = true.
		// ----------------------------------------------------------------
		{
			name:                        "Minus_one",
			pureIntDigitsStr:            "-1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Minus_one_leading_zeros",
			pureIntDigitsStr:            "-001",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Minus_one_with_period_separator",
			pureIntDigitsStr:            "-1",
			thousandsSeparatorStr:       ".",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                        "Minus_one_with_space_separator",
			pureIntDigitsStr:            "-1",
			thousandsSeparatorStr:       " ",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingMinusSign: true,
		},

		// ----------------------------------------------------------------
		// Additional edge cases: mixed sign/paren/zero combos.
		// ----------------------------------------------------------------
		{
			name:                        "Paren_open_minus_zero",
			pureIntDigitsStr:            "(-0",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "0",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         true,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingParenSign: false,
			expectedHasLeadingMinusSign: false,
		},
		{
			name:                        "Paren_open_plus_one",
			pureIntDigitsStr:            "(+1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           PositiveSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      true,
			expectedValueIsMinusOne:     false,
			expectedHasLeadingParenSign: false,
			expectedHasLeadingPlusSign:  true,
		},
		{
			name:                        "Paren_open_minus_one",
			pureIntDigitsStr:            "(-1",
			thousandsSeparatorStr:       ",",
			decimalSeparatorStr:         "",
			expectErr:                   false,
			expectedAbsValStr:           "1",
			expectedSignState:           NegativeSign,
			expectedValueIsZero:         false,
			expectedValueIsPlusOne:      false,
			expectedValueIsMinusOne:     true,
			expectedHasLeadingParenSign: false,
			expectedHasLeadingMinusSign: true,
		},
		{
			name:                         "All_signs_combined",
			pureIntDigitsStr:             "-+(12345)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingMinusSign:  false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Signs_then_digits_then_parens",
			pureIntDigitsStr:             "+-(12345)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          "",
			expectErr:                    false,
			expectedAbsValStr:            "12345",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingMinusSign:  false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},

		// ----------------------------------------------------------------
		// Additional thousands separator variations.
		// ----------------------------------------------------------------
		{
			name:                    "Separator_multi_char_USA",
			pureIntDigitsStr:        "1,234,567",
			thousandsSeparatorStr:   ", ; ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Separator_multi_char_Europe",
			pureIntDigitsStr:        "1.234.567",
			thousandsSeparatorStr:   ". ",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1234567",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                  "Separator_too_long",
			pureIntDigitsStr:      "12345",
			thousandsSeparatorStr: "123456",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                    "Separator_max_length",
			pureIntDigitsStr:        "12345",
			thousandsSeparatorStr:   "12345",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "12345",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// Additional numeric edge cases.
		// ----------------------------------------------------------------
		{
			name:                    "Single_digit_2",
			pureIntDigitsStr:        "2",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "2",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Single_digit_9",
			pureIntDigitsStr:        "9",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "9",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "All_same_digit_1",
			pureIntDigitsStr:        "1111111",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "1111111",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "All_same_digit_9",
			pureIntDigitsStr:        "9999999",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "9999999",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Digits_and_signs_no_digits_after",
			pureIntDigitsStr:        "123-+-()",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     "",
			expectErr:               false,
			expectedAbsValStr:       "123",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                  "Only_signs_and_parens",
			pureIntDigitsStr:      "-+()",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Only_parens",
			pureIntDigitsStr:      "()",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Only_commas",
			pureIntDigitsStr:      ",,,",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Only_periods",
			pureIntDigitsStr:      "...",
			thousandsSeparatorStr: ".",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		{
			name:                  "Only_spaces",
			pureIntDigitsStr:      "   ",
			thousandsSeparatorStr: " ",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
		// ----------------------------------------------------------------
		// Floating Point Number Processing.
		// ----------------------------------------------------------------
		{
			name:                    "Parse_Floating_Point_Number",
			pureIntDigitsStr:        "759621.456",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     ".",
			expectErr:               false,
			expectedAbsValStr:       "759621",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                    "Parse_Floating_Point_No_Float_Digits",
			pureIntDigitsStr:        "759621.",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     ".",
			expectErr:               false,
			expectedAbsValStr:       "759621",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     false,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		// Remember this is being processed as an integer -
		// NOT as floating point number.
		{
			name:                    "Parse_Floating_Point_Zero_Integer",
			pureIntDigitsStr:        "0.69456",
			thousandsSeparatorStr:   ",",
			decimalSeparatorStr:     ".",
			expectErr:               false,
			expectedAbsValStr:       "0",
			expectedSignState:       PositiveSign,
			expectedValueIsZero:     true,
			expectedValueIsPlusOne:  false,
			expectedValueIsMinusOne: false,
		},
		{
			name:                         "Floating_Point_Wrong_Dec_Sep",
			pureIntDigitsStr:             "-475.69456",
			thousandsSeparatorStr:        " ",
			decimalSeparatorStr:          ",",
			expectErr:                    false,
			expectedAbsValStr:            "47569456",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingMinusSign:  true,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  false,
			expectedHasTrailingParenSign: false,
		},
		{
			name:                         "Floating_Point_Good_Parentheses-1",
			pureIntDigitsStr:             "(475.69456)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "475",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingMinusSign:  false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Floating_Point_Good_Parentheses-2",
			pureIntDigitsStr:             "(475.0)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "475",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingMinusSign:  false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		{
			name:                         "Floating_Point_Bad_Float_Parentheses",
			pureIntDigitsStr:             "(475.x!z)",
			thousandsSeparatorStr:        ",",
			decimalSeparatorStr:          ".",
			expectErr:                    false,
			expectedAbsValStr:            "475",
			expectedSignState:            NegativeSign,
			expectedValueIsZero:          false,
			expectedValueIsPlusOne:       false,
			expectedValueIsMinusOne:      false,
			expectedHasLeadingMinusSign:  false,
			expectedHasLeadingPlusSign:   false,
			expectedHasLeadingParenSign:  true,
			expectedHasTrailingParenSign: true,
		},
		// ----------------------------------------------------------------
		// Nil receiver scenario (method must not panic).
		// ----------------------------------------------------------------
		{
			name:                  "Nil_receiver",
			pureIntDigitsStr:      "12345",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectErr:             true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsIntDto *NumStrIntDto

			if tt.name == "Nil_receiver" {
				nsIntDto = nil
			} else {
				nsIntDto = new(NumStrIntDto).NewNumStrIntDto()
			}

			err := nsIntDto.SetPureIntDigits(tt.pureIntDigitsStr, tt.decimalSeparatorStr, tt.thousandsSeparatorStr)

			if tt.expectErr {

				if err == nil {
					t.Errorf("%s: SetPureIntDigits() expected error, got nil", tt.name)
					return
				}

				return
			}

			if err != nil {
				t.Errorf("%s: SetPureIntDigits() unexpected error: %v", tt.name, err)
				return
			}

			isValidNoError := nsIntDto.IsValidNoError()

			if !isValidNoError {
				t.Errorf("%s: expected IsValidNoError() = true, got false", tt.name)
				return
			}

			isValidOnError, errIsValid := nsIntDto.IsValidOnError()

			if errIsValid != nil {
				t.Errorf("%s: IsValidOnError() returned unexpected error: %v", tt.name, errIsValid)
				return
			}

			if !isValidOnError {
				t.Errorf("%s: expected IsValidOnError() = true, got false", tt.name)
				return
			}

			actualAbsValStr, err := nsIntDto.GetIntNumStrAbsValueStr()

			if err != nil {
				t.Errorf("%s: GetIntNumStrAbsValueStr() returned error: %v", tt.name, err)
				return
			}

			if actualAbsValStr != tt.expectedAbsValStr {
				t.Errorf("%s: abs value mismatch\nexpected = %s\nactual = %s",
					tt.name, tt.expectedAbsValStr, actualAbsValStr)
				return
			}

			numSignType, err := nsIntDto.GetNumericSignType()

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

			actualValueIsZero, err := nsIntDto.GetValueIsZero()

			if err != nil {
				t.Errorf("%s: GetValueIsZero() returned error: %v", tt.name, err)
				return
			}

			if actualValueIsZero != tt.expectedValueIsZero {
				t.Errorf("%s: valueIsZero mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedValueIsZero, actualValueIsZero)
				return
			}

			actualValueIsPlusOne, err := nsIntDto.GetValueIsPlusOne()

			if err != nil {
				t.Errorf("%s: GetValueIsPlusOne() returned error: %v", tt.name, err)
				return
			}

			if actualValueIsPlusOne != tt.expectedValueIsPlusOne {
				t.Errorf("%s: valueIsPlusOne mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedValueIsPlusOne, actualValueIsPlusOne)
				return
			}

			actualValueIsMinusOne, err := nsIntDto.GetValueIsMinusOne()

			if err != nil {
				t.Errorf("%s: GetValueIsMinusOne() returned error: %v", tt.name, err)
				return
			}

			if actualValueIsMinusOne != tt.expectedValueIsMinusOne {
				t.Errorf("%s: valueIsMinusOne mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedValueIsMinusOne, actualValueIsMinusOne)
				return
			}

			actualHasLeadingMinusSign, err := nsIntDto.GetHasLeadingMinusSign()

			if err != nil {
				t.Errorf("%s: GetHasLeadingMinusSign() returned error: %v", tt.name, err)
				return
			}

			if actualHasLeadingMinusSign != tt.expectedHasLeadingMinusSign {
				t.Errorf("%s: hasLeadingMinusSign mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedHasLeadingMinusSign, actualHasLeadingMinusSign)
				return
			}

			actualHasLeadingPlusSign, err := nsIntDto.GetHasLeadingPlusSign()

			if err != nil {
				t.Errorf("%s: GetHasLeadingPlusSign() returned error: %v", tt.name, err)
				return
			}

			if actualHasLeadingPlusSign != tt.expectedHasLeadingPlusSign {
				t.Errorf("%s: hasLeadingPlusSign mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedHasLeadingPlusSign, actualHasLeadingPlusSign)
				return
			}

			actualHasLeadingParenSign, err := nsIntDto.GetHasLeadingParenSign()

			if err != nil {
				t.Errorf("%s: GetHasLeadingParenSign() returned error: %v", tt.name, err)
				return
			}

			if actualHasLeadingParenSign != tt.expectedHasLeadingParenSign {
				t.Errorf("%s: hasLeadingParenSign mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedHasLeadingParenSign, actualHasLeadingParenSign)
				return
			}

			actualHasTrailingParenSign, err := nsIntDto.GetHasTrailingParenSign()

			if err != nil {
				t.Errorf("%s: GetHasTrailingParenSign() returned error: %v", tt.name, err)
				return
			}

			if actualHasTrailingParenSign != tt.expectedHasTrailingParenSign {
				t.Errorf("%s: hasTrailingParenSign mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedHasTrailingParenSign, actualHasTrailingParenSign)
				return
			}
		})
	}

	return
}

// TestNumStrIntDto_SetPureIntDigits_LargeDigitCount_00010 verifies
// that for large pureIntDigitsStr strings (150-300 digits) the
// 'numIntegerDigits' member correctly shows the number of runes
// parsed.  Because there is no public getter for 'numIntegerDigits',
// the rune count is verified via GetIntNumRunesAbsValue() and
// GetIntNumStrAbsValueStr().
func TestNumStrIntDto_SetPureIntDigits_LargeDigitCount_00010(t *testing.T) {

	repeatDigitStr := func(base string, repeat int) string {
		var builder strings.Builder

		for range repeat {
			builder.WriteString(base)
		}

		return builder.String()
	}

	tests := []struct {
		name                  string
		pureIntDigitsStr      string
		thousandsSeparatorStr string
		decimalSeparatorStr   string
		expectedRuneCount     int
		expectedAbsValStr     string
	}{
		{
			name:                  "150_digits",
			pureIntDigitsStr:      repeatDigitStr("1234567890", 15),
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectedRuneCount:     150,
			expectedAbsValStr:     repeatDigitStr("1234567890", 15),
		},
		{
			name:                  "200_digits",
			pureIntDigitsStr:      repeatDigitStr("9876543210", 20),
			thousandsSeparatorStr: ".",
			decimalSeparatorStr:   "",
			expectedRuneCount:     200,
			expectedAbsValStr:     repeatDigitStr("9876543210", 20),
		},
		{
			name:                  "300_digits",
			pureIntDigitsStr:      repeatDigitStr("1010101010", 30),
			thousandsSeparatorStr: " ",
			decimalSeparatorStr:   "",
			expectedRuneCount:     300,
			expectedAbsValStr:     repeatDigitStr("1010101010", 30),
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

			err := nsIntDto.SetPureIntDigits(tt.pureIntDigitsStr, tt.decimalSeparatorStr, tt.thousandsSeparatorStr)

			if err != nil {
				t.Errorf("%s: SetPureIntDigits() unexpected error: %v", tt.name, err)
				return
			}

			if !nsIntDto.IsValidNoError() {
				t.Errorf("%s: expected IsValidNoError() = true", tt.name)
				return
			}

			actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

			if err != nil {
				t.Errorf("%s: GetIntNumRunesAbsValue() returned error: %v", tt.name, err)
				return
			}

			if len(actualRunes) != tt.expectedRuneCount {
				t.Errorf("%s: rune count mismatch\nexpected = %d\nactual = %d",
					tt.name, tt.expectedRuneCount, len(actualRunes))
				return
			}

			actualAbsValStr, err := nsIntDto.GetIntNumStrAbsValueStr()

			if err != nil {
				t.Errorf("%s: GetIntNumStrAbsValueStr() returned error: %v", tt.name, err)
				return
			}

			if actualAbsValStr != tt.expectedAbsValStr {
				t.Errorf("%s: abs value string mismatch\nexpected len = %d\nactual len = %d",
					tt.name, len(tt.expectedAbsValStr), len(actualAbsValStr))
				return
			}
		})
	}

	return
}

// TestNumStrIntDto_SetPureIntDigits_ThousandsSeparator_00010
// verifies that SetPureIntDigits() correctly stores and returns the
// requested thousands separator character(s) for USA comma, European
// period and European space separators, and that the separator is
// preserved after parsing.
func TestNumStrIntDto_SetPureIntDigits_ThousandsSeparator_00010(t *testing.T) {

	tests := []struct {
		name                  string
		pureIntDigitsStr      string
		thousandsSeparatorStr string
		decimalSeparatorStr   string
		expectedSeparatorStr  string
	}{
		{
			name:                  "USA_comma",
			pureIntDigitsStr:      "1234567",
			thousandsSeparatorStr: ",",
			decimalSeparatorStr:   "",
			expectedSeparatorStr:  ",",
		},
		{
			name:                  "Europe_period",
			pureIntDigitsStr:      "1234567",
			thousandsSeparatorStr: ".",
			decimalSeparatorStr:   "",
			expectedSeparatorStr:  ".",
		},
		{
			name:                  "Europe_space",
			pureIntDigitsStr:      "1234567",
			thousandsSeparatorStr: " ",
			decimalSeparatorStr:   "",
			expectedSeparatorStr:  " ",
		},
		{
			name:                  "USA_comma_multi",
			pureIntDigitsStr:      "1234567",
			thousandsSeparatorStr: ", ; ",
			decimalSeparatorStr:   "",
			expectedSeparatorStr:  ", ; ",
		},
		{
			name:                  "Europe_period_multi",
			pureIntDigitsStr:      "1234567",
			thousandsSeparatorStr: ". ",
			decimalSeparatorStr:   "",
			expectedSeparatorStr:  ". ",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

			err := nsIntDto.SetPureIntDigits(tt.pureIntDigitsStr, tt.decimalSeparatorStr, tt.thousandsSeparatorStr)

			if err != nil {
				t.Errorf("%s: SetPureIntDigits() unexpected error: %v", tt.name, err)
				return
			}

			if !nsIntDto.IsValidNoError() {
				t.Errorf("%s: expected IsValidNoError() = true", tt.name)
				return
			}

			actualSeparatorStr, err := nsIntDto.GetThousandsSeparatorStr()

			if err != nil {
				t.Errorf("%s: GetThousandsSeparatorStr() returned error: %v", tt.name, err)
				return
			}

			if actualSeparatorStr != tt.expectedSeparatorStr {
				t.Errorf("%s: thousands separator mismatch\nexpected = %q\nactual = %q",
					tt.name, tt.expectedSeparatorStr, actualSeparatorStr)
				return
			}

			actualSeparatorRunes, err := nsIntDto.GetThousandsSeparatorRunes()

			if err != nil {
				t.Errorf("%s: GetThousandsSeparatorRunes() returned error: %v", tt.name, err)
				return
			}

			expectedSeparatorRunes := []rune(tt.expectedSeparatorStr)

			if len(actualSeparatorRunes) != len(expectedSeparatorRunes) {
				t.Errorf("%s: separator rune length mismatch\nexpected = %d\nactual = %d",
					tt.name, len(expectedSeparatorRunes), len(actualSeparatorRunes))
				return
			}

			for i, expectedRune := range expectedSeparatorRunes {
				if actualSeparatorRunes[i] != expectedRune {
					t.Errorf("%s: separator rune mismatch at index %d\nexpected = %c\nactual = %c",
						tt.name, i, expectedRune, actualSeparatorRunes[i])
					return
				}
			}
		})
	}

	return
}
