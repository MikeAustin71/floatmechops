package floatmech

import (
	"testing"
)

// TestNumStrIntDto_GetThousandsSeparatorStr_00010 verifies that
// GetThousandsSeparatorStr() on a nil receiver returns an error and
// an empty string.
func TestNumStrIntDto_GetThousandsSeparatorStr_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetThousandsSeparatorStr()

	if err == nil {
		t.Errorf("GetThousandsSeparatorStr() on nil receiver should\n" +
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

// TestNumStrIntDto_GetThousandsSeparatorStr_00020 verifies that
// GetThousandsSeparatorStr() returns the default comma ','
// thousands separator for a newly created zero-value object.
func TestNumStrIntDto_GetThousandsSeparatorStr_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	actualValue, err := nsIntDto.GetThousandsSeparatorStr()

	if err != nil {
		t.Errorf("GetThousandsSeparatorStr() returned error\nError = %v", err)
		return
	}

	expectedValue := ","

	if actualValue != expectedValue {
		t.Errorf("thousands separator mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetThousandsSeparatorStr_00030 verifies that
// GetThousandsSeparatorStr() returns the updated thousands separator
// after SetThousandsSeparatorStr() replaces the default separator.
func TestNumStrIntDto_GetThousandsSeparatorStr_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("1234567", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetThousandsSeparatorStr(".")

	if err != nil {
		t.Errorf("SetThousandsSeparatorStr() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetThousandsSeparatorStr()

	if err != nil {
		t.Errorf("GetThousandsSeparatorStr() returned error\nError = %v", err)
		return
	}

	expectedValue := "."

	if actualValue != expectedValue {
		t.Errorf("thousands separator mismatch\nexpected = %s\nactual = %s",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetThousandsSeparatorStr_00040 verifies that
// GetThousandsSeparatorStr() returns an error for a zero-valued
// (invalid) NumStrIntDto object.
func TestNumStrIntDto_GetThousandsSeparatorStr_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto)

	actualValue, err := nsIntDto.GetThousandsSeparatorStr()

	if err == nil {
		t.Errorf("GetThousandsSeparatorStr() on invalid object should\n" +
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

// TestNumStrIntDto_GetThousandsSeparatorRunes_00010 verifies that
// GetThousandsSeparatorRunes() on a nil receiver returns an error and
// an empty rune slice.
func TestNumStrIntDto_GetThousandsSeparatorRunes_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err == nil {
		t.Errorf("GetThousandsSeparatorRunes() on nil receiver should\n" +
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

// TestNumStrIntDto_GetThousandsSeparatorRunes_00020 verifies that
// GetThousandsSeparatorRunes() returns the default comma ',' rune
// slice for a newly created zero-value object.
func TestNumStrIntDto_GetThousandsSeparatorRunes_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	actualRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err != nil {
		t.Errorf("GetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune(",")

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

// TestNumStrIntDto_GetThousandsSeparatorRunes_00030 verifies that
// GetThousandsSeparatorRunes() returns the updated thousands separator
// rune slice after SetThousandsSeparatorRunes() replaces the default
// separator, and that the returned slice is a deep copy.
func TestNumStrIntDto_GetThousandsSeparatorRunes_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("1234567", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("..")

	err = nsIntDto.SetThousandsSeparatorRunes(expectedRunes)

	if err != nil {
		t.Errorf("SetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err != nil {
		t.Errorf("GetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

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

	for i := range actualRunes {
		actualRunes[i] = '0'
	}

	hostRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err != nil {
		t.Errorf("GetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

	if len(hostRunes) != len(expectedRunes) {
		t.Errorf("host rune slice length changed after mutating returned slice\n"+
			"expected len = %d\nactual len = %d",
			len(expectedRunes), len(hostRunes))
		return
	}

	for i, expected := range expectedRunes {
		if hostRunes[i] != expected {
			t.Errorf("host rune changed after mutating returned slice\n"+
				"expected = %c\nactual = %c", expected, hostRunes[i])
			return
		}
	}

	return
}

// TestNumStrIntDto_GetThousandsSeparatorRunes_00040 verifies that
// GetThousandsSeparatorRunes() returns an error for a zero-valued
// (invalid) NumStrIntDto object.
func TestNumStrIntDto_GetThousandsSeparatorRunes_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto)

	actualRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err == nil {
		t.Errorf("GetThousandsSeparatorRunes() on invalid object should\n" +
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

// TestNumStrIntDto_SetInvalid_00010 verifies that SetInvalid() on a
// nil receiver returns an error.
func TestNumStrIntDto_SetInvalid_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	err := nsIntDto.SetInvalid()

	if err == nil {
		t.Errorf("SetInvalid() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetInvalid_00020 verifies that SetInvalid() places
// a valid object into an invalid state, causing subsequent accessor
// methods to return errors.
func TestNumStrIntDto_SetInvalid_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() returned error\nError = %v", err)
		return
	}

	_, err = nsIntDto.GetHasLeadingMinusSign()

	if err == nil {
		t.Errorf("GetHasLeadingMinusSign() should return error\n" +
			"after SetInvalid(). Error = nil (unexpected)")
		return
	}

	_, err = nsIntDto.GetIntNumStrAbsValueStr()

	if err == nil {
		t.Errorf("GetIntNumStrAbsValueStr() should return error\n" +
			"after SetInvalid(). Error = nil (unexpected)")
		return
	}

	_, err = nsIntDto.GetThousandsSeparatorRunes()

	if err == nil {
		t.Errorf("GetThousandsSeparatorRunes() should return error\n" +
			"after SetInvalid(). Error = nil (unexpected)")
		return
	}

	isValid, err := nsIntDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() should return error after SetInvalid()\n" +
			"when the object is invalid. Error = nil (unexpected)")
		return
	}

	if isValid {
		t.Errorf("expected IsValidOnError() = false after SetInvalid()\ngot = %v", isValid)
		return
	}

	return
}

// TestNumStrIntDto_SetInvalid_00030 verifies that SetInvalid() can be
// called multiple times and that the object remains invalid.
func TestNumStrIntDto_SetInvalid_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() first call returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() second call returned error\nError = %v", err)
		return
	}

	isValid, err := nsIntDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() should return error after repeated SetInvalid()\n" +
			"when the object is invalid. Error = nil (unexpected)")
		return
	}

	if isValid {
		t.Errorf("expected IsValidOnError() = false after repeated SetInvalid()\ngot = %v", isValid)
		return
	}

	return
}

// TestNumStrIntDto_SetInvalid_00040 verifies that SetInvalid() on an
// already invalid (zero-valued) object succeeds and the object remains
// invalid.
func TestNumStrIntDto_SetInvalid_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto)

	err := nsIntDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() on invalid object returned error\nError = %v", err)
		return
	}

	isValid, err := nsIntDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() should return error after SetInvalid()\n" +
			"on already invalid object. Error = nil (unexpected)")
		return
	}

	if isValid {
		t.Errorf("expected IsValidOnError() = false after SetInvalid()\non already invalid object\ngot = %v", isValid)
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorStr_00010 verifies that
// SetThousandsSeparatorStr() on a nil receiver returns an error.
func TestNumStrIntDto_SetThousandsSeparatorStr_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	err := nsIntDto.SetThousandsSeparatorStr(",")

	if err == nil {
		t.Errorf("SetThousandsSeparatorStr() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorStr_00020 verifies that
// SetThousandsSeparatorStr() returns an error when the input string
// is empty.
func TestNumStrIntDto_SetThousandsSeparatorStr_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetThousandsSeparatorStr("")

	if err == nil {
		t.Errorf("SetThousandsSeparatorStr() with empty string should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorStr_00030 verifies that
// SetThousandsSeparatorStr() successfully stores a new separator and
// that GetThousandsSeparatorStr() returns the updated value.
func TestNumStrIntDto_SetThousandsSeparatorStr_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("1234567", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	err = nsIntDto.SetThousandsSeparatorStr(" ")

	if err != nil {
		t.Errorf("SetThousandsSeparatorStr() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetThousandsSeparatorStr()

	if err != nil {
		t.Errorf("GetThousandsSeparatorStr() returned error\nError = %v", err)
		return
	}

	expectedValue := " "

	if actualValue != expectedValue {
		t.Errorf("thousands separator mismatch\nexpected = %q\nactual = %q",
			expectedValue, actualValue)
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorStr_00040 verifies that
// SetThousandsSeparatorStr() returns an error when the input string
// exceeds the maximum length of five characters.
func TestNumStrIntDto_SetThousandsSeparatorStr_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetThousandsSeparatorStr("123456")

	if err == nil {
		t.Errorf("SetThousandsSeparatorStr() with over-length string should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorRunes_00010 verifies that
// SetThousandsSeparatorRunes() on a nil receiver returns an error.
func TestNumStrIntDto_SetThousandsSeparatorRunes_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	err := nsIntDto.SetThousandsSeparatorRunes([]rune{','})

	if err == nil {
		t.Errorf("SetThousandsSeparatorRunes() on nil receiver should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorRunes_00020 verifies that
// SetThousandsSeparatorRunes() returns an error when the input rune
// slice is empty.
func TestNumStrIntDto_SetThousandsSeparatorRunes_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetThousandsSeparatorRunes(make([]rune, 0))

	if err == nil {
		t.Errorf("SetThousandsSeparatorRunes() with empty rune slice should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}

// TestNumStrIntDto_SetThousandsSeparatorRunes_00030 verifies that
// SetThousandsSeparatorRunes() successfully stores a new separator and
// that GetThousandsSeparatorRunes() returns the updated value.
func TestNumStrIntDto_SetThousandsSeparatorRunes_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("1234567", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	expectedRunes := []rune("'")

	err = nsIntDto.SetThousandsSeparatorRunes(expectedRunes)

	if err != nil {
		t.Errorf("SetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

	actualRunes, err := nsIntDto.GetThousandsSeparatorRunes()

	if err != nil {
		t.Errorf("GetThousandsSeparatorRunes() returned error\nError = %v", err)
		return
	}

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

// TestNumStrIntDto_SetThousandsSeparatorRunes_00040 verifies that
// SetThousandsSeparatorRunes() returns an error when the input rune
// slice exceeds the maximum length of five characters.
func TestNumStrIntDto_SetThousandsSeparatorRunes_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err := nsIntDto.SetThousandsSeparatorRunes([]rune("123456"))

	if err == nil {
		t.Errorf("SetThousandsSeparatorRunes() with over-length rune slice should\n" +
			"have returned error. Error = nil (unexpected)")
		return
	}

	return
}
