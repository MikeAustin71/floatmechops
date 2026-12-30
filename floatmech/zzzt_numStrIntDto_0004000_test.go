package floatmech

import (
	"testing"
)

// TestNumStrIntDto_GetIntNumStrAbsValue_00010 verifies that
// GetIntNumStrAbsValue() on a nil receiver returns an error.
func TestNumStrIntDto_GetIntNumStrAbsValue_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err == nil {
		t.Errorf("GetIntNumStrAbsValue() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	if actualValue != "" {
		t.Errorf("expected actualValue = \"\"\n"+
			"got actualValue = %q", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumStrAbsValue_00020 verifies that
// GetIntNumStrAbsValue() returns the correct absolute value string
// for a positive integer.
func TestNumStrIntDto_GetIntNumStrAbsValue_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "12345"

	if actualValue != expectedValue {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumStrAbsValue_00030 verifies that
// GetIntNumStrAbsValue() returns the correct absolute value string
// for a negative integer (sign character is stripped).
func TestNumStrIntDto_GetIntNumStrAbsValue_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-9876", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "9876"

	if actualValue != expectedValue {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumStrAbsValue_00040 verifies that
// GetIntNumStrAbsValue() returns "0" for a zero value.
func TestNumStrIntDto_GetIntNumStrAbsValue_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "0"

	if actualValue != expectedValue {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumStrAbsValue_00050 verifies that
// GetIntNumStrAbsValue() returns "1" for a plus-one value.
func TestNumStrIntDto_GetIntNumStrAbsValue_00050(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("+1", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "1"

	if actualValue != expectedValue {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumStrAbsValue_00060 verifies that
// GetIntNumStrAbsValue() returns the correct absolute value string
// for a negative minus-one value.
func TestNumStrIntDto_GetIntNumStrAbsValue_00060(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-1", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "1"

	if actualValue != expectedValue {
		t.Errorf("abs value mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00010 verifies that
// GetIntNumRunesAbsValue() on a nil receiver returns an error and
// an empty rune slice.
func TestNumStrIntDto_GetIntNumRunesAbsValue_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err == nil {
		t.Errorf("GetIntNumRunesAbsValue() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	if len(actualRunes) != 0 {
		t.Errorf("expected empty rune slice\n"+
			"got len = %d", len(actualRunes))
		return
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00020 verifies that
// GetIntNumRunesAbsValue() returns the correct rune slice for a
// positive integer.
func TestNumStrIntDto_GetIntNumRunesAbsValue_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetIntNumRunesAbsValue() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("12345")

	if len(actualRunes) != len(expectedRunes) {
		t.Errorf("rune slice length mismatch\nexpected len = %d\nactual len = %d",
			len(expectedRunes), len(actualRunes))
		return
	}

	for i, expected := range expectedRunes {
		if actualRunes[i] != expected {
			t.Errorf("rune mismatch at index %d\nexpected = %c\nactual = %c",
				i, expected, actualRunes[i])
			return
		}
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00030 verifies that
// GetIntNumRunesAbsValue() returns the correct rune slice for a
// negative integer (sign character is stripped).
func TestNumStrIntDto_GetIntNumRunesAbsValue_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-9876", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetIntNumRunesAbsValue() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("9876")

	if len(actualRunes) != len(expectedRunes) {
		t.Errorf("rune slice length mismatch\nexpected len = %d\nactual len = %d",
			len(expectedRunes), len(actualRunes))
		return
	}

	for i, expected := range expectedRunes {
		if actualRunes[i] != expected {
			t.Errorf("rune mismatch at index %d\nexpected = %c\nactual = %c",
				i, expected, actualRunes[i])
			return
		}
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00040 verifies that
// GetIntNumRunesAbsValue() returns the correct rune slice for a
// zero value.
func TestNumStrIntDto_GetIntNumRunesAbsValue_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetIntNumRunesAbsValue() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("0")

	if len(actualRunes) != len(expectedRunes) {
		t.Errorf("rune slice length mismatch\nexpected len = %d\nactual len = %d",
			len(expectedRunes), len(actualRunes))
		return
	}

	for i, expected := range expectedRunes {
		if actualRunes[i] != expected {
			t.Errorf("rune mismatch at index %d\nexpected = %c\nactual = %c",
				i, expected, actualRunes[i])
			return
		}
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00050 verifies that
// GetIntNumRunesAbsValue() returns the correct rune slice for a
// plus-one value.
func TestNumStrIntDto_GetIntNumRunesAbsValue_00050(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("+1", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetIntNumRunesAbsValue() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("1")

	if len(actualRunes) != len(expectedRunes) {
		t.Errorf("rune slice length mismatch\nexpected len = %d\nactual len = %d",
			len(expectedRunes), len(actualRunes))
		return
	}

	for i, expected := range expectedRunes {
		if actualRunes[i] != expected {
			t.Errorf("rune mismatch at index %d\nexpected = %c\nactual = %c",
				i, expected, actualRunes[i])
			return
		}
	}

	return
}

// TestNumStrIntDto_GetIntNumRunesAbsValue_00060 verifies that the
// returned rune slice is a deep copy - mutating it does not affect
// the host object.
func TestNumStrIntDto_GetIntNumRunesAbsValue_00060(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetIntNumRunesAbsValue()

	if err != nil {
		t.Errorf("GetIntNumRunesAbsValue() returned error\nError = %v", err)
		return
	}

	for i := range actualRunes {
		actualRunes[i] = '0'
	}

	hostValue, err := nsIntDto.GetIntNumStrAbsValueStr()

	if err != nil {
		t.Errorf("GetIntNumStrAbsValue() returned error\nError = %v", err)
		return
	}

	expectedValue := "12345"

	if hostValue != expectedValue {
		t.Errorf("host value changed after mutating returned rune slice\n"+
			"expected = %s\nactual = %s", expectedValue, hostValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsNegativeValue_00010 verifies that
// GetIsNegativeValue() on a nil receiver returns an error.
func TestNumStrIntDto_GetIsNegativeValue_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetIsNegativeValue()

	if err == nil {
		t.Errorf("GetIsNegativeValue() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	if actualValue != false {
		t.Errorf("expected actualValue = false\n"+
			"got actualValue = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsNegativeValue_00020 verifies that
// GetIsNegativeValue() returns 'false' for a positive integer.
func TestNumStrIntDto_GetIsNegativeValue_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected isNegative = false for positive value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsNegativeValue_00030 verifies that
// GetIsNegativeValue() returns 'true' for a negative integer.
func TestNumStrIntDto_GetIsNegativeValue_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected isNegative = true for negative value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsNegativeValue_00040 verifies that
// GetIsNegativeValue() returns 'false' for a zero value (zero is
// treated as positive by the validator).
func TestNumStrIntDto_GetIsNegativeValue_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsNegativeValue()

	if err != nil {
		t.Errorf("GetIsNegativeValue() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected isNegative = false for zero value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsPositiveValue_00010 verifies that
// GetIsPositiveValue() on a nil receiver returns an error.
func TestNumStrIntDto_GetIsPositiveValue_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetIsPositiveValue()

	if err == nil {
		t.Errorf("GetIsPositiveValue() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	if actualValue != false {
		t.Errorf("expected actualValue = false\n"+
			"got actualValue = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsPositiveValue_00020 verifies that
// GetIsPositiveValue() returns 'true' for a positive integer.
func TestNumStrIntDto_GetIsPositiveValue_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsPositiveValue()

	if err != nil {
		t.Errorf("GetIsPositiveValue() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected isPositive = true for positive value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsPositiveValue_00030 verifies that
// GetIsPositiveValue() returns 'false' for a negative integer.
func TestNumStrIntDto_GetIsPositiveValue_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsPositiveValue()

	if err != nil {
		t.Errorf("GetIsPositiveValue() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected isPositive = false for negative value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetIsPositiveValue_00040 verifies that
// GetIsPositiveValue() returns 'true' for a zero value (zero is
// treated as positive by the validator).
func TestNumStrIntDto_GetIsPositiveValue_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetIsPositiveValue()

	if err != nil {
		t.Errorf("GetIsPositiveValue() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected isPositive = true for zero value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetNumericSignType_00010 verifies that
// GetNumericSignType() on a nil receiver returns an error and a
// newly created invalid NumericSignType object.
func TestNumStrIntDto_GetNumericSignType_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualNumSignType, err := nsIntDto.GetNumericSignType()

	if err == nil {
		t.Errorf("GetNumericSignType() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	if actualNumSignType == nil {
		t.Errorf("expected non-nil NumericSignType pointer\n" +
			"got nil pointer")
		return
	}

	if actualNumSignType.IsValidNoError() {
		t.Errorf("expected returned NumericSignType to be invalid\n" +
			"got valid NumericSignType")
		return
	}

	return
}

// TestNumStrIntDto_GetNumericSignType_00020 verifies that
// GetNumericSignType() returns a positive numeric sign for a
// positive integer value.
func TestNumStrIntDto_GetNumericSignType_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualNumSignType, err := nsIntDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() returned error\nError = %v", err)
		return
	}

	if actualNumSignType == nil {
		t.Errorf("expected non-nil NumericSignType pointer\n" +
			"got nil pointer")
		return
	}

	if actualNumSignType.IsPositive() != true {
		t.Errorf("expected positive numeric sign for positive value\n"+
			"got IsPositive() = %v", actualNumSignType.IsPositive())
		return
	}

	if actualNumSignType.IsNegative() != false {
		t.Errorf("expected IsNegative() = false for positive value\n"+
			"got IsNegative() = %v", actualNumSignType.IsNegative())
		return
	}

	return
}

// TestNumStrIntDto_GetNumericSignType_00030 verifies that
// GetNumericSignType() returns a negative numeric sign for a
// negative integer value.
func TestNumStrIntDto_GetNumericSignType_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualNumSignType, err := nsIntDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() returned error\nError = %v", err)
		return
	}

	if actualNumSignType == nil {
		t.Errorf("expected non-nil NumericSignType pointer\n" +
			"got nil pointer")
		return
	}

	if actualNumSignType.IsNegative() != true {
		t.Errorf("expected negative numeric sign for negative value\n"+
			"got IsNegative() = %v", actualNumSignType.IsNegative())
		return
	}

	if actualNumSignType.IsPositive() != false {
		t.Errorf("expected IsPositive() = false for negative value\n"+
			"got IsPositive() = %v", actualNumSignType.IsPositive())
		return
	}

	return
}

// TestNumStrIntDto_GetNumericSignType_00040 verifies that
// GetNumericSignType() returns a positive numeric sign for a zero
// value (zero is treated as positive by the parser).
func TestNumStrIntDto_GetNumericSignType_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualNumSignType, err := nsIntDto.GetNumericSignType()

	if err != nil {
		t.Errorf("GetNumericSignType() returned error\nError = %v", err)
		return
	}

	if actualNumSignType == nil {
		t.Errorf("expected non-nil NumericSignType pointer\n" +
			"got nil pointer")
		return
	}

	if actualNumSignType.IsPositive() != true {
		t.Errorf("expected positive numeric sign for zero value\n"+
			"got IsPositive() = %v", actualNumSignType.IsPositive())
		return
	}

	if actualNumSignType.IsNegative() != false {
		t.Errorf("expected IsNegative() = false for zero value\n"+
			"got IsNegative() = %v", actualNumSignType.IsNegative())
		return
	}

	return
}
