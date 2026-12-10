package floatmech

import (
	"testing"
)

// TestNumStrIntDto_GetSignedNumStr_00010 verifies that
// GetSignedNumStr() on a nil receiver returns an error and an empty
// string.
func TestNumStrIntDto_GetSignedNumStr_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err == nil {
		t.Errorf("GetSignedNumStr() on nil receiver should\n" +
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

// TestNumStrIntDto_GetSignedNumStr_00020 verifies that
// GetSignedNumStr() returns the unsigned digit string for a positive
// integer value.
func TestNumStrIntDto_GetSignedNumStr_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("12345")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "12345"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00030 verifies that
// GetSignedNumStr() returns a leading minus sign prepended to the
// digit string for a negative integer value.
func TestNumStrIntDto_GetSignedNumStr_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("-9876")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "-9876"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00040 verifies that
// GetSignedNumStr() returns "0" for a zero value.
func TestNumStrIntDto_GetSignedNumStr_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("0")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "0"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00050 verifies that
// GetSignedNumStr() returns "0" for a negative zero value.  A negative
// zero numeric sign is normalized to positive by the parser, so no
// minus sign is prepended.
func TestNumStrIntDto_GetSignedNumStr_00050(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("-0")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "0"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00060 verifies that
// GetSignedNumStr() returns "1" for a plus-one value.
func TestNumStrIntDto_GetSignedNumStr_00060(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("+1")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "1"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00070 verifies that
// GetSignedNumStr() returns "-1" for a minus-one value.
func TestNumStrIntDto_GetSignedNumStr_00070(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("-1")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "-1"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetSignedNumStr_00080 verifies that
// GetSignedNumStr() returns a leading minus sign prepended to a
// large multi-digit negative integer value.
func TestNumStrIntDto_GetSignedNumStr_00080(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetPureIntDigits("-12345678901234567890")

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetSignedNumStr()

	if err != nil {
		t.Errorf("GetSignedNumStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "-12345678901234567890"

	if actualValue != expectedValue {
		t.Errorf("signed num str mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}
