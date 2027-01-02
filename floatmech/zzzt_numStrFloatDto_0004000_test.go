package floatmech

import "testing"

// cloneScenario describes one shared table scenario used by both the
// CloneNoError() and CloneOnError() table-driven tests.
type cloneScenario struct {
	name                string
	receiverNil         bool
	numStrFloat         string
	decimalSeparatorStr string
	thousandsSeparator  string
	// expectValidClone marks scenarios where the clone object is
	// expected to evaluate as valid via IsValidNoError().
	expectValidClone bool
}

// buildCloneScenarios returns the 20 scenarios shared by the
// CloneNoError() and CloneOnError() table-driven tests.
func buildCloneScenarios() []cloneScenario {

	return []cloneScenario{

		{
			name:             "nil_receiver",
			receiverNil:      true,
			expectValidClone: false,
		},
		{
			name:                "zero_valued_host",
			receiverNil:         false,
			numStrFloat:         "0.0",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "valid_zero_float_host",
			receiverNil:         false,
			numStrFloat:         "0.0",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "plus_one_host",
			receiverNil:         false,
			numStrFloat:         "1.0",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "minus_one_host",
			receiverNil:         false,
			numStrFloat:         "-1.0",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "simple_positive_float",
			receiverNil:         false,
			numStrFloat:         "123.456",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "simple_negative_float",
			receiverNil:         false,
			numStrFloat:         "-987.654",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "leading_zeros_int_part",
			receiverNil:         false,
			numStrFloat:         "000123.45",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "trailing_zeros_frac_part",
			receiverNil:         false,
			numStrFloat:         "123.450000",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "high_precision_float",
			receiverNil:         false,
			numStrFloat:         "3.14159265358979323846",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "comma_decimal_comma_thousands",
			receiverNil:         false,
			numStrFloat:         "1234,56",
			decimalSeparatorStr: ",",
			thousandsSeparator:  ".",
			expectValidClone:    true,
		},
		{
			name:                "space_decimal_separator",
			receiverNil:         false,
			numStrFloat:         "123 456",
			decimalSeparatorStr: " ",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "very_large_integer_part",
			receiverNil:         false,
			numStrFloat:         "99999999999999999999.01",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "empty_string_host",
			receiverNil:         false,
			numStrFloat:         "",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    false,
		},
		{
			name:                "no_decimal_separator",
			receiverNil:         false,
			numStrFloat:         "12345",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    false,
		},
		{
			name:                "empty_decimal_separator_string",
			receiverNil:         false,
			numStrFloat:         "123.45",
			decimalSeparatorStr: "",
			thousandsSeparator:  ",",
			expectValidClone:    false,
		},
		{
			name:                "empty_thousands_separator_string",
			receiverNil:         false,
			numStrFloat:         "123.45",
			decimalSeparatorStr: ".",
			thousandsSeparator:  "",
			expectValidClone:    false,
		},
		{
			name:                "single_int_digit_float",
			receiverNil:         false,
			numStrFloat:         "5.1",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "long_frac_digits_only_host",
			receiverNil:         false,
			numStrFloat:         "0.0000000001",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
		{
			name:                "negative_high_precision_host",
			receiverNil:         false,
			numStrFloat:         "-0.0000123456789",
			decimalSeparatorStr: ".",
			thousandsSeparator:  ",",
			expectValidClone:    true,
		},
	}
}

// populateCloneHost builds the host object for a scenario.
func populateCloneHost(t *testing.T, tt cloneScenario) (nsFloatDto *NumStrFloatDto) {

	if tt.receiverNil {
		return nil
	}

	nsFloatDto = new(NumStrFloatDto).NewNumStrFloatDto()

	err := nsFloatDto.SetNumStrFloat(
		tt.numStrFloat,
		tt.decimalSeparatorStr,
		tt.thousandsSeparator)

	if err != nil {

		if tt.expectValidClone {
			t.Errorf("%s: SetNumStrFloat() returned unexpected error: %v",
				tt.name, err)
			return nil
		}

		return nsFloatDto
	}

	return nsFloatDto
}

// verifyCloneResult checks whether the returned clone object matches
// the scenario's expectation of a valid or invalid clone.
func verifyCloneResult(t *testing.T, tt cloneScenario, clone *NumStrFloatDto) {

	if clone == nil {
		t.Errorf("%s: Clone method returned a nil object", tt.name)
		return
	}

	if tt.expectValidClone {

		if !clone.IsValidNoError() {
			t.Errorf("%s: expected a valid clone, clone is invalid", tt.name)
			return
		}

		actualStr, err := clone.GetAbsValFloatNumStr()

		if err != nil {
			t.Errorf("%s: clone.GetAbsValFloatNumStr() returned "+
				"unexpected error: %v", tt.name, err)
			return
		}

		expectedStr := absValueOfClone(t, tt)

		if actualStr != expectedStr {
			t.Errorf("%s: clone value mismatch: expected %q, got %q",
				tt.name, expectedStr, actualStr)
			return
		}
	} else {

		if clone.IsValidNoError() {
			t.Errorf("%s: expected an invalid clone, clone is valid", tt.name)
			return
		}
	}

	return
}

// absValueOfClone returns the number string that the clone of the
// scenario's host is expected to report through
// GetAbsValFloatNumStr().
func absValueOfClone(t *testing.T, tt cloneScenario) string {

	switch tt.name {

	case "leading_zeros_int_part":
		return "123.45"

	case "comma_decimal_comma_thousands":
		return "1234,56"

	case "minus_one_host":
		return "1.0"

	case "simple_negative_float":
		return "987.654"

	case "negative_high_precision_host":
		return "0.0000123456789"

	default:
		return tt.numStrFloat
	}
}

// TestNumStrFloatDto_CloneNoError_00010 exercises CloneNoError()
// across 20 table-driven scenarios: nil receiver, zero-valued host,
// zero, plus one and minus one values, positive and negative floats,
// leading zeros, trailing zeros, high precision, European number
// formats, invalid inputs, and boundary magnitudes.
func TestNumStrFloatDto_CloneNoError_00010(t *testing.T) {

	tests := buildCloneScenarios()

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			host := populateCloneHost(t, tt)

			if host == nil && !tt.receiverNil {
				return
			}

			clone := host.CloneNoError()

			verifyCloneResult(t, tt, clone)

			return
		})
	}

	return
}

// TestNumStrFloatDto_CloneOnError_00010 exercises CloneOnError()
// across the same 20 table-driven scenarios used by
// TestNumStrFloatDto_CloneNoError_00010.
func TestNumStrFloatDto_CloneOnError_00010(t *testing.T) {

	tests := buildCloneScenarios()

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			host := populateCloneHost(t, tt)

			if host == nil && !tt.receiverNil {
				return
			}

			clone, err := host.CloneOnError()

			if tt.expectValidClone {

				if err != nil {
					t.Errorf("%s: CloneOnError() returned unexpected "+
						"error: %v", tt.name, err)
					return
				}

				verifyCloneResult(t, tt, clone)

				return
			}

			if err == nil {
				t.Errorf("%s: CloneOnError() expected error, got nil",
					tt.name)
				return
			}

			return
		})
	}

	return
}
