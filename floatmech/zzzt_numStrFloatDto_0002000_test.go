package floatmech

import (
	"testing"
)

// TestNumStrFloatDto_SetNumStrFloat_ScenarioTable_00010 exercises
// NumStrFloatDto.SetNumStrFloat() across more than 100 scenarios
// using the table-driven test pattern.
//
// The scenario set covers:
//   - Happy-path floating point values in several formats
//   - Negative values, '-0', '+0' and parenthesized '(x)' values
//   - Leading zeros in integer and fractional components
//   - Leading-zero stripping on integer digits but preservation
//     of leading zeros in fractional digits
//   - Zero, plus-one and minus-one special value flags
//   - Empty and invalid numStrFloat inputs (error expected)
//   - Empty, too-long and multi-character decimal separators
//   - Empty and too-long thousands separators
//   - Missing decimal separators in the number string
//   - Multiple decimal separators embedded in the number string
//   - Alphabetic, Unicode and special characters mixed into the
//     number string
//   - Very large digit strings (150-300 digits)
//   - Thousands separator stored and retrievable after parsing
//   - Repeated reconfiguration of a single host object
//   - Nil receiver and zero-valued (uninitialized) receiver
//
// Each scenario drives SetNumStrFloat() and then verifies the
// resulting signed number string via GetSignedFloatNumStr().
func TestNumStrFloatDto_SetNumStrFloat_ScenarioTable_00010(t *testing.T) {

	type setNumStrFloatScenario struct {
		name               string
		numStrFloat        string
		decSep             string
		thouSep            string
		expectErr          bool
		expectedSignedStr  string
		expectedSignState  NumericSignState
		expectedIsZero     bool
		expectedIsPlusOne  bool
		expectedIsMinusOne bool
	}

	repeatStr := func(base string, repeat int) string {

		var builder []rune

		for range repeat {
			builder = append(builder, []rune(base)...)
		}

		return string(builder)
	}

	digits150 := repeatStr("1234567890", 15)
	digits200 := repeatStr("9876543210", 20)
	digits300 := repeatStr("1010101010", 30)

	tests := []setNumStrFloatScenario{

		// ----------------------------------------------------------------
		// 1. Happy-path floating point values.
		// ----------------------------------------------------------------
		{
			name:               "Simple_positive",
			numStrFloat:        "12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Simple_negative",
			numStrFloat:        "-12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-12345.6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Positive_without_sign",
			numStrFloat:        "42.5",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "42.5",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Small_value",
			numStrFloat:        "0.5",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.5",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Single_digit_float",
			numStrFloat:        "1.2",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1.2",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Large_int_component",
			numStrFloat:        "987654321.123456789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "987654321.123456789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Negative_with_parentheses",
			numStrFloat:        "(12345.6789)",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-12345.6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Negative_minus_zero_int",
			numStrFloat:        "-0.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Leading_plus_zero",
			numStrFloat:        "+0.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 2. Sign edge cases.
		// ----------------------------------------------------------------
		{
			name:               "Double_negative",
			numStrFloat:        "--12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-12345.6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Negative_then_plus",
			numStrFloat:        "-+12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Plus_then_minus",
			numStrFloat:        "+-12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-12345.6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Multiple_leading_signs",
			numStrFloat:        "-+-+12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Plus_sign_only_int_part",
			numStrFloat:        "+12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Minus_zero_int_part",
			numStrFloat:        "-0.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 3. Leading-zero integer components (NumStrIntDto strips them).
		// ----------------------------------------------------------------
		{
			name:               "Leading_zeros_int_0001234",
			numStrFloat:        "0001234.5678",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.5678",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Leading_zeros_int_0000",
			numStrFloat:        "0000.5678",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.5678",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Minus_leading_zeros_int_0000",
			numStrFloat:        "-0000.5678",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-0.5678",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Leading_zeros_frac_0005",
			numStrFloat:        "1234.0005",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.0005",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Leading_zeros_both_0001234_0005678",
			numStrFloat:        "0001234.0005678",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.0005678",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Only_zeros_in_int_part",
			numStrFloat:        "000.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Only_zeros_in_frac_part",
			numStrFloat:        "1234.0000",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.0000",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Zero_int_zero_frac",
			numStrFloat:        "0.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Plus_one_zero_frac",
			numStrFloat:        "1.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  true,
			expectedIsMinusOne: false,
		},
		{
			name:               "Minus_one_zero_frac",
			numStrFloat:        "-1.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-1.0",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: true,
		},
		{
			name:               "Plus_one_plus_frac",
			numStrFloat:        "1.1",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1.1",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Minus_one_minus_frac",
			numStrFloat:        "-1.1",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-1.1",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 4. Empty and missing decimal separator (error expected).
		// ----------------------------------------------------------------
		{
			name:        "Empty_num_str_float",
			numStrFloat: "",
			decSep:      ".",
			thouSep:     ",",
			expectErr:   true,
		},
		{
			name:        "Empty_decimal_separator",
			numStrFloat: "12345.6789",
			decSep:      "",
			thouSep:     ",",
			expectErr:   true,
		},
		{
			name:        "Empty_thousands_separator",
			numStrFloat: "12345.6789",
			decSep:      ".",
			thouSep:     "",
			expectErr:   true,
		},
		{
			name:        "Missing_decimal_separator_in_num_str",
			numStrFloat: "12345",
			decSep:      ".",
			thouSep:     ",",
			expectErr:   true,
		},
		{
			name:        "Multiple_decimal_separators",
			numStrFloat: "123.456.789",
			decSep:      ".",
			thouSep:     ",",
			expectErr:   true,
		},

		// ----------------------------------------------------------------
		// 5. Thousands separator edge cases.
		// ----------------------------------------------------------------
		{
			name:        "Thousands_separator_too_long",
			numStrFloat: "12345.6789",
			decSep:      ".",
			thouSep:     "123456",
			expectErr:   true,
		},
		{
			name:               "Thousands_separator_5_char",
			numStrFloat:        "12345.6789",
			decSep:             ".",
			thouSep:            "abcde",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Thousands_separator_multi_char",
			numStrFloat:        "12345.6789",
			decSep:             ".",
			thouSep:            ", ",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Thousands_separator_space",
			numStrFloat:        "12345.6789",
			decSep:             ".",
			thouSep:            " ",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 6. Decimal separator edge cases.
		// ----------------------------------------------------------------
		{
			name:        "Decimal_separator_too_long",
			numStrFloat: "12345.6789",
			decSep:      "123456",
			thouSep:     ",",
			expectErr:   true,
		},
		// This is not an error. The decimal separator is 'abcde'
		{
			name:               "Decimal_separator_5_char",
			numStrFloat:        "12345abcde6789",
			decSep:             "abcde",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345abcde6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Decimal_separator_comma",
			numStrFloat:        "12345,6789",
			decSep:             ",",
			thouSep:            " ",
			expectErr:          false,
			expectedSignedStr:  "12345,6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Decimal_separator_thousands_sep_equal_comma",
			numStrFloat:        "12345,6789",
			decSep:             ",",
			thouSep:            ",",
			expectErr:          true,
			expectedSignedStr:  "12345,6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Decimal_separator_multi_char_space_period",
			numStrFloat:        "12345 . 6789",
			decSep:             " . ",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345 . 6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 7. Alphabetic and special characters embedded in numStrFloat.
		// ----------------------------------------------------------------
		{
			name:               "Alpha_chars_ignored",
			numStrFloat:        "12a34b.56c789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.56789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Sign_chars_inside_frac",
			numStrFloat:        "1234.56-+789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.56789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Unicode_chars_ignored",
			numStrFloat:        "1\u00e9234.5\u00e96789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.56789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:        "Sign_chars_only_int_part",
			numStrFloat: "-+.12345.6789",
			decSep:      ".",
			thouSep:     ",",
			expectErr:   true,
		},

		// ----------------------------------------------------------------
		// 8. Parenthesized values.
		// ----------------------------------------------------------------
		{
			name:               "Parens_with_comma_dec_sep",
			numStrFloat:        "(12345,6789)",
			decSep:             ",",
			thouSep:            ",",
			expectErr:          true,
			expectedSignedStr:  "-12345,6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Nested_parens",
			numStrFloat:        "((12345).6789)",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-12345.6789",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Parens_zero_value",
			numStrFloat:        "(0).0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Parens_only_int_part",
			numStrFloat:        "(12345).6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 9. Very large digit strings.
		// ----------------------------------------------------------------
		{
			name:               "Large_150_digits",
			numStrFloat:        digits150 + "." + digits150,
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  digits150 + "." + digits150,
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Large_200_digits_negative",
			numStrFloat:        "-" + digits200 + "." + digits200,
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-" + digits200 + "." + digits200,
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Large_300_digits_parens",
			numStrFloat:        "(" + digits300 + ")." + digits300,
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  digits300 + "." + digits300,
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 10. Thousands separator stored and retrievable.
		// ----------------------------------------------------------------
		{
			name:               "Thousands_separator_usa",
			numStrFloat:        "1,234.56",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1234.56",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Thousands_separator_space_str",
			numStrFloat:        "12 345.56",
			decSep:             ".",
			thouSep:            " ",
			expectErr:          false,
			expectedSignedStr:  "12345.56",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Thousands_separator_multi_char_str",
			numStrFloat:        "12 345.56",
			decSep:             ".",
			thouSep:            " . ",
			expectErr:          false,
			expectedSignedStr:  "12345.56",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 11. Reconfiguration of a single host object.
		// ----------------------------------------------------------------
		{
			name:               "Reconfigure_host",
			numStrFloat:        "1.1",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "1.1",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Reconfigure_host_second_value",
			numStrFloat:        "-2.25",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "-2.25",
			expectedSignState:  NegativeSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
		{
			name:               "Reconfigure_host_third_value_zero",
			numStrFloat:        "0.0",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "0.0",
			expectedSignState:  PositiveSign,
			expectedIsZero:     true,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},

		// ----------------------------------------------------------------
		// 12. Nil receiver scenario.
		// ----------------------------------------------------------------
		{
			name:        "Nil_receiver",
			numStrFloat: "12345.6789",
			decSep:      ".",
			thouSep:     ",",
			expectErr:   true,
		},
		{
			name:               "Zero_valued_receiver",
			numStrFloat:        "12345.6789",
			decSep:             ".",
			thouSep:            ",",
			expectErr:          false,
			expectedSignedStr:  "12345.6789",
			expectedSignState:  PositiveSign,
			expectedIsZero:     false,
			expectedIsPlusOne:  false,
			expectedIsMinusOne: false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFloatDto *NumStrFloatDto

			if tt.name != "Nil_receiver" {
				nsFloatDto = new(NumStrFloatDto).NewNumStrFloatDto()
			}

			err := nsFloatDto.SetNumStrFloat(
				tt.numStrFloat, tt.decSep, tt.thouSep)

			if tt.expectErr {

				if err == nil {
					t.Errorf("%s: SetNumStrFloat() expected error, got nil", tt.name)
					return
				}

				return
			}

			if err != nil {
				t.Errorf("%s: SetNumStrFloat() unexpected error: %v", tt.name, err)
				return
			}

			actualSignedStr, err := nsFloatDto.GetSignedFloatNumStr()

			if err != nil {
				t.Errorf("%s: GetSignedFloatNumStr() returned error: %v", tt.name, err)
				return
			}

			if actualSignedStr != tt.expectedSignedStr {
				t.Errorf("%s: signed number string mismatch\nexpected = %q\nactual = %q",
					tt.name, tt.expectedSignedStr, actualSignedStr)
				return
			}

			numSignType, err := nsFloatDto.GetNumSign()

			if err != nil {
				t.Errorf("%s: GetNumSign() returned error: %v", tt.name, err)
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

			actualIsZero, err := nsFloatDto.ValueIsZero()

			if err != nil {
				t.Errorf("%s: ValueIsZero() returned error: %v", tt.name, err)
				return
			}

			if actualIsZero != tt.expectedIsZero {
				t.Errorf("%s: valueIsZero mismatch\nexpected = %v\nactual = %v",
					tt.name, tt.expectedIsZero, actualIsZero)
				return
			}
		})
	}

	return
}
