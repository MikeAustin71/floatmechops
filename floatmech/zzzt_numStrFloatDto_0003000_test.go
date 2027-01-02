package floatmech

import (
	"testing"
)

// TestNumStrFloatDto_GetAbsValueFractionRunes_ScenarioTable exercises
// GetAbsValueFractionRunes() across multiple scenarios: nil receiver,
// valid object with standard decimal separator, negative value,
// invalid zero-valued object, zero fractional value, large fractional
// precision, empty fractional digits, and custom decimal separators.
func TestNumStrFloatDto_GetAbsValueFractionRunes_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                    string
		receiverNil             bool
		numStrFloat             string
		decimalSeparatorStr     string
		thousandsSeparatorStr   string
		expectErr               bool
		expectedFracRunes       []rune
		expectedDecimalSepRunes []rune
	}{
		{
			name:                    "nil_receiver",
			receiverNil:             true,
			expectErr:               true,
			expectedFracRunes:       []rune{},
			expectedDecimalSepRunes: []rune{},
		},
		{
			name:                    "standard_decimal_positive_value",
			receiverNil:             false,
			numStrFloat:             "123.456",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedFracRunes:       []rune("456"),
			expectedDecimalSepRunes: []rune("."),
		},
		{
			name:                    "standard_decimal_negative_value",
			receiverNil:             false,
			numStrFloat:             "-987.654",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedFracRunes:       []rune("654"),
			expectedDecimalSepRunes: []rune("."),
		},
		{
			name:                    "invalid_zero_valued_object",
			receiverNil:             false,
			expectErr:               true,
			expectedFracRunes:       []rune{},
			expectedDecimalSepRunes: []rune{},
		},
		{
			name:                    "zero_fractional_value",
			receiverNil:             false,
			numStrFloat:             "100.000",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedFracRunes:       []rune("000"),
			expectedDecimalSepRunes: []rune("."),
		},
		{
			name:                    "single_fractional_digit",
			receiverNil:             false,
			numStrFloat:             "42.7",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedFracRunes:       []rune("7"),
			expectedDecimalSepRunes: []rune("."),
		},
		{
			name:                    "high_precision_fractional_value",
			receiverNil:             false,
			numStrFloat:             "1.123456789",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedFracRunes:       []rune("123456789"),
			expectedDecimalSepRunes: []rune("."),
		},
		{
			name:                    "comma_decimal_separator",
			receiverNil:             false,
			numStrFloat:             "99,123",
			decimalSeparatorStr:     ",",
			thousandsSeparatorStr:   ".",
			expectErr:               false,
			expectedFracRunes:       []rune("123"),
			expectedDecimalSepRunes: []rune(","),
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFloatDto *NumStrFloatDto

			if tt.name == "invalid_zero_valued_object" {
				nsFloatDto = new(NumStrFloatDto)
			} else if !tt.receiverNil {
				var err error
				nsFloatDto, err = new(NumStrFloatDto).NewFromNumStr(
					tt.numStrFloat,
					tt.decimalSeparatorStr,
					tt.thousandsSeparatorStr)

				if err != nil {
					t.Errorf("%s: NewFromNumStr() returned unexpected error: %v", tt.name, err)
					return
				}
			}

			actualFracRunes, actualDecimalSepRunes, err := nsFloatDto.GetAbsValueFractionRunes()

			if tt.expectErr && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectErr {
				if len(actualFracRunes) != len(tt.expectedFracRunes) {
					t.Errorf("%s: fraction runes length mismatch: expected %d, got %d",
						tt.name, len(tt.expectedFracRunes), len(actualFracRunes))
					return
				}

				for i := range tt.expectedFracRunes {
					if actualFracRunes[i] != tt.expectedFracRunes[i] {
						t.Errorf("%s: fraction runes mismatch at index %d: expected %c, got %c",
							tt.name, i, tt.expectedFracRunes[i], actualFracRunes[i])
						return
					}
				}

				if len(actualDecimalSepRunes) != len(tt.expectedDecimalSepRunes) {
					t.Errorf("%s: decimal separator runes length mismatch: expected %d, got %d",
						tt.name, len(tt.expectedDecimalSepRunes), len(actualDecimalSepRunes))
					return
				}

				for i := range tt.expectedDecimalSepRunes {
					if actualDecimalSepRunes[i] != tt.expectedDecimalSepRunes[i] {
						t.Errorf("%s: decimal separator runes mismatch at index %d: expected %c, got %c",
							tt.name, i, tt.expectedDecimalSepRunes[i], actualDecimalSepRunes[i])
						return
					}
				}
			}
		})
	}

	return
}

// TestNumStrFloatDto_GetAbsValueFractionString_ScenarioTable exercises
// GetAbsValueFractionString() across multiple scenarios: nil receiver,
// valid object with standard decimal separator, negative value,
// invalid zero-valued object, zero fractional value, large fractional
// precision, empty fractional digits, and custom decimal separators.
func TestNumStrFloatDto_GetAbsValueFractionString_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                  string
		receiverNil           bool
		numStrFloat           string
		decimalSeparatorStr   string
		thousandsSeparatorStr string
		expectErr             bool
		expectedFracStr       string
		expectedDecimalSepStr string
	}{
		{
			name:                  "nil_receiver",
			receiverNil:           true,
			expectErr:             true,
			expectedFracStr:       "",
			expectedDecimalSepStr: "",
		},
		{
			name:                  "standard_decimal_positive_value",
			receiverNil:           false,
			numStrFloat:           "123.456",
			decimalSeparatorStr:   ".",
			thousandsSeparatorStr: ",",
			expectErr:             false,
			expectedFracStr:       "456",
			expectedDecimalSepStr: ".",
		},
		{
			name:                  "standard_decimal_negative_value",
			receiverNil:           false,
			numStrFloat:           "-987.654",
			decimalSeparatorStr:   ".",
			thousandsSeparatorStr: ",",
			expectErr:             false,
			expectedFracStr:       "654",
			expectedDecimalSepStr: ".",
		},
		{
			name:                  "invalid_zero_valued_object",
			receiverNil:           false,
			expectErr:             true,
			expectedFracStr:       "",
			expectedDecimalSepStr: "",
		},
		{
			name:                  "zero_fractional_value",
			receiverNil:           false,
			numStrFloat:           "100.000",
			decimalSeparatorStr:   ".",
			thousandsSeparatorStr: ",",
			expectErr:             false,
			expectedFracStr:       "000",
			expectedDecimalSepStr: ".",
		},
		{
			name:                  "single_fractional_digit",
			receiverNil:           false,
			numStrFloat:           "42.7",
			decimalSeparatorStr:   ".",
			thousandsSeparatorStr: ",",
			expectErr:             false,
			expectedFracStr:       "7",
			expectedDecimalSepStr: ".",
		},
		{
			name:                  "high_precision_fractional_value",
			receiverNil:           false,
			numStrFloat:           "1.123456789",
			decimalSeparatorStr:   ".",
			thousandsSeparatorStr: ",",
			expectErr:             false,
			expectedFracStr:       "123456789",
			expectedDecimalSepStr: ".",
		},
		{
			name:                  "comma_decimal_separator",
			receiverNil:           false,
			numStrFloat:           "99,123",
			decimalSeparatorStr:   ",",
			thousandsSeparatorStr: ".",
			expectErr:             false,
			expectedFracStr:       "123",
			expectedDecimalSepStr: ",",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFloatDto *NumStrFloatDto

			if tt.name == "invalid_zero_valued_object" {
				nsFloatDto = new(NumStrFloatDto)
			} else if !tt.receiverNil {
				var err error
				nsFloatDto, err = new(NumStrFloatDto).NewFromNumStr(
					tt.numStrFloat,
					tt.decimalSeparatorStr,
					tt.thousandsSeparatorStr)

				if err != nil {
					t.Errorf("%s: NewFromNumStr() returned unexpected error: %v", tt.name, err)
					return
				}
			}

			actualFracStr, actualDecimalSepStr, err := nsFloatDto.GetAbsValueFractionString()

			if tt.expectErr && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectErr {
				if actualFracStr != tt.expectedFracStr {
					t.Errorf("%s: fraction string mismatch: expected %q, got %q",
						tt.name, tt.expectedFracStr, actualFracStr)
					return
				}

				if actualDecimalSepStr != tt.expectedDecimalSepStr {
					t.Errorf("%s: decimal separator string mismatch: expected %q, got %q",
						tt.name, tt.expectedDecimalSepStr, actualDecimalSepStr)
					return
				}
			}
		})
	}

	return
}

// TestNumStrFloatDto_GetAbsValueIntegerStr_ScenarioTable exercises
// GetAbsValueIntegerStr() across multiple scenarios: nil receiver,
// valid object with standard thousands separator, negative value,
// invalid zero-valued object, zero integer value, large integer value,
// integer without thousands separator, and custom thousands separators.
func TestNumStrFloatDto_GetAbsValueIntegerStr_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                    string
		receiverNil             bool
		numStrFloat             string
		decimalSeparatorStr     string
		thousandsSeparatorStr   string
		expectErr               bool
		expectedIntStr          string
		expectedThousandsSepStr string
	}{
		{
			name:                    "nil_receiver",
			receiverNil:             true,
			expectErr:               true,
			expectedIntStr:          "",
			expectedThousandsSepStr: "",
		},
		{
			name:                    "standard_thousands_positive_value",
			receiverNil:             false,
			numStrFloat:             "1234567.89",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedIntStr:          "1234567",
			expectedThousandsSepStr: ",",
		},
		{
			name:                    "standard_thousands_negative_value",
			receiverNil:             false,
			numStrFloat:             "-9876543.21",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedIntStr:          "9876543",
			expectedThousandsSepStr: ",",
		},
		{
			name:                    "invalid_zero_valued_object",
			receiverNil:             false,
			expectErr:               true,
			expectedIntStr:          "",
			expectedThousandsSepStr: "",
		},
		{
			name:                    "zero_integer_value",
			receiverNil:             false,
			numStrFloat:             "0.123",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedIntStr:          "0",
			expectedThousandsSepStr: ",",
		},
		{
			name:                    "single_integer_digit",
			receiverNil:             false,
			numStrFloat:             "5.67",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedIntStr:          "5",
			expectedThousandsSepStr: ",",
		},
		{
			name:                    "large_integer_value",
			receiverNil:             false,
			numStrFloat:             "999999999999.123",
			decimalSeparatorStr:     ".",
			thousandsSeparatorStr:   ",",
			expectErr:               false,
			expectedIntStr:          "999999999999",
			expectedThousandsSepStr: ",",
		},
		{
			name:                    "dot_thousands_separator",
			receiverNil:             false,
			numStrFloat:             "1.234.567,89",
			decimalSeparatorStr:     ",",
			thousandsSeparatorStr:   ".",
			expectErr:               false,
			expectedIntStr:          "1234567",
			expectedThousandsSepStr: ".",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFloatDto *NumStrFloatDto

			if tt.name == "invalid_zero_valued_object" {
				nsFloatDto = new(NumStrFloatDto)
			} else if !tt.receiverNil {
				var err error
				nsFloatDto, err = new(NumStrFloatDto).NewFromNumStr(
					tt.numStrFloat,
					tt.decimalSeparatorStr,
					tt.thousandsSeparatorStr)

				if err != nil {
					t.Errorf("%s: NewFromNumStr() returned unexpected error: %v", tt.name, err)
					return
				}
			}

			actualIntStr, actualThousandsSepStr, err := nsFloatDto.GetAbsValueIntegerStr()

			if tt.expectErr && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectErr {
				if actualIntStr != tt.expectedIntStr {
					t.Errorf("%s: integer string mismatch: expected %q, got %q",
						tt.name, tt.expectedIntStr, actualIntStr)
					return
				}

				if actualThousandsSepStr != tt.expectedThousandsSepStr {
					t.Errorf("%s: thousands separator string mismatch: expected %q, got %q",
						tt.name, tt.expectedThousandsSepStr, actualThousandsSepStr)
					return
				}
			}
		})
	}

	return
}

// TestNumStrFloatDto_GetAbsValueIntegerRunes_ScenarioTable exercises
// GetAbsValueIntegerRunes() across multiple scenarios: nil receiver,
// valid object with standard thousands separator, negative value,
// invalid zero-valued object, zero integer value, large integer value,
// integer without thousands separator, and custom thousands separators.
func TestNumStrFloatDto_GetAbsValueIntegerRunes_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                      string
		receiverNil               bool
		numStrFloat               string
		decimalSeparatorStr       string
		thousandsSeparatorStr     string
		expectErr                 bool
		expectedIntRunes          []rune
		expectedThousandsSepRunes []rune
	}{
		{
			name:                      "nil_receiver",
			receiverNil:               true,
			expectErr:                 true,
			expectedIntRunes:          []rune{},
			expectedThousandsSepRunes: []rune{},
		},
		{
			name:                      "standard_thousands_positive_value",
			receiverNil:               false,
			numStrFloat:               "1234567.89",
			decimalSeparatorStr:       ".",
			thousandsSeparatorStr:     ",",
			expectErr:                 false,
			expectedIntRunes:          []rune("1234567"),
			expectedThousandsSepRunes: []rune(","),
		},
		{
			name:                      "standard_thousands_negative_value",
			receiverNil:               false,
			numStrFloat:               "-9876543.21",
			decimalSeparatorStr:       ".",
			thousandsSeparatorStr:     ",",
			expectErr:                 false,
			expectedIntRunes:          []rune("9876543"),
			expectedThousandsSepRunes: []rune(","),
		},
		{
			name:                      "invalid_zero_valued_object",
			receiverNil:               false,
			expectErr:                 true,
			expectedIntRunes:          []rune{},
			expectedThousandsSepRunes: []rune{},
		},
		{
			name:                      "zero_integer_value",
			receiverNil:               false,
			numStrFloat:               "0.123",
			decimalSeparatorStr:       ".",
			thousandsSeparatorStr:     ",",
			expectErr:                 false,
			expectedIntRunes:          []rune("0"),
			expectedThousandsSepRunes: []rune(","),
		},
		{
			name:                      "single_integer_digit",
			receiverNil:               false,
			numStrFloat:               "5.67",
			decimalSeparatorStr:       ".",
			thousandsSeparatorStr:     ",",
			expectErr:                 false,
			expectedIntRunes:          []rune("5"),
			expectedThousandsSepRunes: []rune(","),
		},
		{
			name:                      "large_integer_value",
			receiverNil:               false,
			numStrFloat:               "999999999999.123",
			decimalSeparatorStr:       ".",
			thousandsSeparatorStr:     ",",
			expectErr:                 false,
			expectedIntRunes:          []rune("999999999999"),
			expectedThousandsSepRunes: []rune(","),
		},
		{
			name:                      "dot_thousands_separator",
			receiverNil:               false,
			numStrFloat:               "1.234.567,89",
			decimalSeparatorStr:       ",",
			thousandsSeparatorStr:     ".",
			expectErr:                 false,
			expectedIntRunes:          []rune("1234567"),
			expectedThousandsSepRunes: []rune("."),
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsFloatDto *NumStrFloatDto

			if tt.name == "invalid_zero_valued_object" {
				nsFloatDto = new(NumStrFloatDto)
			} else if !tt.receiverNil {
				var err error
				nsFloatDto, err = new(NumStrFloatDto).NewFromNumStr(
					tt.numStrFloat,
					tt.decimalSeparatorStr,
					tt.thousandsSeparatorStr)

				if err != nil {
					t.Errorf("%s: NewFromNumStr() returned unexpected error: %v", tt.name, err)
					return
				}
			}

			actualIntRunes, actualThousandsSepRunes, err := nsFloatDto.GetAbsValueIntegerRunes()

			if tt.expectErr && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectErr {
				if len(actualIntRunes) != len(tt.expectedIntRunes) {
					t.Errorf("%s: integer runes length mismatch: expected %d, got %d",
						tt.name, len(tt.expectedIntRunes), len(actualIntRunes))
					return
				}

				for i := range tt.expectedIntRunes {
					if actualIntRunes[i] != tt.expectedIntRunes[i] {
						t.Errorf("%s: integer runes mismatch at index %d: expected %c, got %c",
							tt.name, i, tt.expectedIntRunes[i], actualIntRunes[i])
						return
					}
				}

				if len(actualThousandsSepRunes) != len(tt.expectedThousandsSepRunes) {
					t.Errorf("%s: thousands separator runes length mismatch: expected %d, got %d",
						tt.name, len(tt.expectedThousandsSepRunes), len(actualThousandsSepRunes))
					return
				}

				for i := range tt.expectedThousandsSepRunes {
					if actualThousandsSepRunes[i] != tt.expectedThousandsSepRunes[i] {
						t.Errorf("%s: thousands separator runes mismatch at index %d: expected %c, got %c",
							tt.name, i, tt.expectedThousandsSepRunes[i], actualThousandsSepRunes[i])
						return
					}
				}
			}
		})
	}

	return
}
