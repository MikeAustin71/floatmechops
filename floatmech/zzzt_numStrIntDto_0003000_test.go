package floatmech

import (
	"testing"
)

// TestNumStrIntDto_GetHasLeadingMinusSign_00010 verifies that
// GetHasLeadingMinusSign() on a nil receiver returns an error.
func TestNumStrIntDto_GetHasLeadingMinusSign_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetHasLeadingMinusSign()

	if err == nil {
		t.Errorf("GetHasLeadingMinusSign() on nil receiver should\n" +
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

// TestNumStrIntDto_GetHasLeadingMinusSign_00020 verifies that
// GetHasLeadingMinusSign() returns 'false' for a positive integer.
func TestNumStrIntDto_GetHasLeadingMinusSign_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingMinusSign = false for positive value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingMinusSign_00030 verifies that
// GetHasLeadingMinusSign() returns 'true' for a negative integer
// parsed with a leading minus sign.
func TestNumStrIntDto_GetHasLeadingMinusSign_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected hasLeadingMinusSign = true for negative value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingMinusSign_00040 verifies that
// GetHasLeadingMinusSign() returns 'false' for a zero value parsed
// with a leading minus sign (zero is treated as positive).
func TestNumStrIntDto_GetHasLeadingMinusSign_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-0", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingMinusSign()

	if err != nil {
		t.Errorf("GetHasLeadingMinusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingMinusSign = false (the parser\n"+
			"converts -0 to 0 and classifies it as positive)\ngot = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingPlusSign_00010 verifies that
// GetHasLeadingPlusSign() on a nil receiver returns an error.
func TestNumStrIntDto_GetHasLeadingPlusSign_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetHasLeadingPlusSign()

	if err == nil {
		t.Errorf("GetHasLeadingPlusSign() on nil receiver should\n" +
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

// TestNumStrIntDto_GetHasLeadingPlusSign_00020 verifies that
// GetHasLeadingPlusSign() returns 'false' for an integer parsed
// without a leading plus sign.
func TestNumStrIntDto_GetHasLeadingPlusSign_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingPlusSign = false for value without plus sign\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingPlusSign_00030 verifies that
// GetHasLeadingPlusSign() returns 'true' for an integer parsed
// with a leading plus sign.
func TestNumStrIntDto_GetHasLeadingPlusSign_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("+12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected hasLeadingPlusSign = true for value with plus sign\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingPlusSign_00040 verifies that
// GetHasLeadingPlusSign() returns 'false' for a negative integer.
func TestNumStrIntDto_GetHasLeadingPlusSign_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingPlusSign()

	if err != nil {
		t.Errorf("GetHasLeadingPlusSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingPlusSign = false for negative value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingParenSign_00010 verifies that
// GetHasLeadingParenSign() on a nil receiver returns an error.
func TestNumStrIntDto_GetHasLeadingParenSign_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetHasLeadingParenSign()

	if err == nil {
		t.Errorf("GetHasLeadingParenSign() on nil receiver should\n" +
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

// TestNumStrIntDto_GetHasLeadingParenSign_00020 verifies that
// GetHasLeadingParenSign() returns 'false' for an integer parsed
// without a leading parenthesis.
func TestNumStrIntDto_GetHasLeadingParenSign_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("GetHasLeadingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingParenSign = false for value without paren\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingParenSign_00030 verifies that
// GetHasLeadingParenSign() returns 'true' for an integer parsed
// with a leading parenthesis.
func TestNumStrIntDto_GetHasLeadingParenSign_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("(12345)", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("GetHasLeadingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected hasLeadingParenSign = true for value with paren\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingParenSign_00040 verifies that
// GetHasLeadingParenSign() returns 'false' for a negative integer
// (the parser records a minus sign, not a paren sign).
func TestNumStrIntDto_GetHasLeadingParenSign_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("-12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingParenSign()

	if err != nil {
		t.Errorf("GetHasLeadingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingParenSign = false for minus-sign value\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00010 verifies
// that GetHasLeadingTrailingParenSigns() on a nil receiver returns
// an error.
func TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetHasLeadingTrailingParenSigns()

	if err == nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() on nil receiver should\n" +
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

// TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00020 verifies
// that GetHasLeadingTrailingParenSigns() returns 'false' when
// neither leading nor trailing paren signs are present.
func TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingTrailingParenSigns = false\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00030 verifies
// that GetHasLeadingTrailingParenSigns() returns 'false' when both
// leading and trailing parentheses are present but the parser does
// not set hasTrailingParenSign because a non-zero digit was seen
// before the trailing ')' character.
func TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("(12345)", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected hasLeadingTrailingParenSigns = true because\n"+
			"parser records leading and trailing parenthesis from '(12345)'. \ngot = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00040 verifies
// that GetHasLeadingTrailingParenSigns() returns 'false' when only
// a leading paren sign is present (no trailing paren).
func TestNumStrIntDto_GetHasLeadingTrailingParenSigns_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("(12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasLeadingTrailingParenSigns()

	if err != nil {
		t.Errorf("GetHasLeadingTrailingParenSigns() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasLeadingTrailingParenSigns = false when only\n"+
			"leading paren present\ngot = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasTrailingParenSign_00010 verifies that
// GetHasTrailingParenSign() on a nil receiver returns an error.
func TestNumStrIntDto_GetHasTrailingParenSign_00010(t *testing.T) {

	var nsIntDto *NumStrIntDto

	actualValue, err := nsIntDto.GetHasTrailingParenSign()

	if err == nil {
		t.Errorf("GetHasTrailingParenSign() on nil receiver should\n" +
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

// TestNumStrIntDto_GetHasTrailingParenSign_00020 verifies that
// GetHasTrailingParenSign() returns 'false' for an integer parsed
// without a trailing parenthesis.
func TestNumStrIntDto_GetHasTrailingParenSign_00020(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasTrailingParenSign()

	if err != nil {
		t.Errorf("GetHasTrailingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasTrailingParenSign = false\n"+
			"got = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasTrailingParenSign_00030 verifies that
// GetHasTrailingParenSign() returns 'false' for an integer parsed
// with a trailing parenthesis after non-zero digits have been seen.
// The parser only sets hasTrailingParenSign when numOfNonZeroDigits
// is 0 at the time the ')' is encountered.
func TestNumStrIntDto_GetHasTrailingParenSign_00030(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("12345)", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasTrailingParenSign()

	if err != nil {
		t.Errorf("GetHasTrailingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != false {
		t.Errorf("expected hasTrailingParenSign = false because parser\n"+
			"does not set it after non-zero digits\ngot = %v", actualValue)
		return
	}

	return
}

// TestNumStrIntDto_GetHasTrailingParenSign_00040 verifies that
// GetHasTrailingParenSign() returns 'false' for an integer parsed
// where the leading '(' sets hasLeadingParenSign but the parser
// does not set hasTrailingParenSign because a non-zero digit was
// seen before the trailing ')'.
func TestNumStrIntDto_GetHasTrailingParenSign_00040(t *testing.T) {

	nsIntDto := new(NumStrIntDto).NewNumStrIntDto()

	thousandsSeparatorStr := ","

	err := nsIntDto.SetPureIntDigits("(12345)", "", thousandsSeparatorStr)

	if err != nil {
		t.Errorf("SetPureIntDigits() returned error\nError = %v", err)
		return
	}

	actualValue, err := nsIntDto.GetHasTrailingParenSign()

	if err != nil {
		t.Errorf("GetHasTrailingParenSign() returned error\nError = %v", err)
		return
	}

	if actualValue != true {
		t.Errorf("expected hasTrailingParenSign = true because parser\n"+
			"records leading and trailing parenthesis for value '(12345)' \ngot = %v", actualValue)
		return
	}

	return
}
