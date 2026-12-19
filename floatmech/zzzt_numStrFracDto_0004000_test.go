package floatmech

import (
	"strings"
	"testing"
)

func TestNumStrFracDto_IsValidNoError_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = true on valid object, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false on zero-valued object, got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	if nilNumStrFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false on nil receiver, got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false after SetInvalid(), got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = true on zero-valued frac digits, got false")
		return
	}

	valueIsZero, err := nsFracDto.GetValueIsZero()

	if err != nil {
		t.Errorf("GetValueIsZero() got error: %v", err)
		return
	}

	if !valueIsZero {
		t.Errorf("expected valueIsZero = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = true on negative frac digits, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00070(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(123)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = true on parenthesized frac digits, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = true on plus-signed frac digits, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00090(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected first IsValidNoError() = true, got false")
		return
	}

	if !nsFracDto.IsValidNoError() {
		t.Errorf("expected second IsValidNoError() = true, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidNoError_00100(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	if !cloneNumStrFracDto.IsValidNoError() {
		t.Errorf("expected clone IsValidNoError() = true, got false")
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected host IsValidNoError() = false after SetInvalid(), got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() got error: %v", err)
		return
	}

	if !isValid {
		t.Errorf("expected IsValidOnError() isValid = true on valid object, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00020(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	isValid, err := nsFracDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on zero-valued object returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("expected isValid = false on zero-valued object, got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00030(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	isValid, err := nilNumStrFracDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() with nil receiver returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("expected isValid = false on nil receiver, got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid {
		t.Errorf("expected IsValidOnError() valid state before SetInvalid(), got isValid=%v, err=%v", isValid, err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	isValid, err = nsFracDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("expected isValid = false after SetInvalid(), got true")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("0", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() got error: %v", err)
		return
	}

	if !isValid {
		t.Errorf("expected IsValidOnError() isValid = true on zero frac digits, got false")
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid {
		t.Errorf("expected IsValidOnError() valid state on '-1', got isValid=%v, err=%v", isValid, err)
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00070(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("(1)", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid {
		t.Errorf("expected IsValidOnError() valid state on '(1)', got isValid=%v, err=%v", isValid, err)
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00080(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("+1", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid {
		t.Errorf("expected IsValidOnError() valid state on '+1', got isValid=%v, err=%v", isValid, err)
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00090(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid1, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid1 {
		t.Errorf("expected first IsValidOnError() valid state, got isValid=%v, err=%v", isValid1, err)
		return
	}

	isValid2, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid2 {
		t.Errorf("expected second IsValidOnError() valid state, got isValid=%v, err=%v", isValid2, err)
		return
	}

	return
}

func TestNumStrFracDto_IsValidOnError_00100(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err != nil || !isValid {
		t.Errorf("expected IsValidOnError() valid state before CloneOnError(), got isValid=%v, err=%v", isValid, err)
		return
	}

	cloneNumStrFracDto, err := nsFracDto.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got error: %v", err)
		return
	}

	isValidClone, err := cloneNumStrFracDto.IsValidOnError()

	if err != nil || !isValidClone {
		t.Errorf("expected clone IsValidOnError() valid state, got isValid=%v, err=%v", isValidClone, err)
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetDecimalSeparatorStr(",")

	if err != nil {
		t.Errorf("SetDecimalSeparatorStr() got error: %v", err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != "," {
		t.Errorf("expected decimal separator = %q, got %q", ",", decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00020(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	err := nilNumStrFracDto.SetDecimalSeparatorStr(".")

	if err == nil {
		t.Errorf("SetDecimalSeparatorStr() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetDecimalSeparatorStr("")

	if err == nil {
		t.Errorf("SetDecimalSeparatorStr() with empty string returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	err := nsFracDto.SetDecimalSeparatorStr(".")

	if err == nil {
		t.Errorf("SetDecimalSeparatorStr() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	separatorStr := strings.Repeat("x", maxDecimalSeparatorRunes+1)

	err = nsFracDto.SetDecimalSeparatorStr(separatorStr)

	if err == nil {
		t.Errorf("SetDecimalSeparatorStr() with over-length separator (%d runes) returned nil error; want non-nil error",
			maxDecimalSeparatorRunes+1)
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorStr_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	separatorStr := strings.Repeat("x", maxDecimalSeparatorRunes)

	err = nsFracDto.SetDecimalSeparatorStr(separatorStr)

	if err != nil {
		t.Errorf("SetDecimalSeparatorStr() with max-length separator (%d runes) got error: %v",
			maxDecimalSeparatorRunes, err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != separatorStr {
		t.Errorf("expected decimal separator = %q, got %q", separatorStr, decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetDecimalSeparatorRunes([]rune{';'})

	if err != nil {
		t.Errorf("SetDecimalSeparatorRunes() got error: %v", err)
		return
	}

	decSepRunes, err := nsFracDto.GetFracDecimalSeparatorRunes()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorRunes() got error: %v", err)
		return
	}

	if len(decSepRunes) != 1 || decSepRunes[0] != ';' {
		t.Errorf("expected decimal separator runes = %q, got %q", ";", string(decSepRunes))
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00020(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	err := nilNumStrFracDto.SetDecimalSeparatorRunes([]rune{'.'})

	if err == nil {
		t.Errorf("SetDecimalSeparatorRunes() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetDecimalSeparatorRunes([]rune{})

	if err == nil {
		t.Errorf("SetDecimalSeparatorRunes() with empty rune slice returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto)

	err := nsFracDto.SetDecimalSeparatorRunes([]rune{'.'})

	if err == nil {
		t.Errorf("SetDecimalSeparatorRunes() with zero-valued (invalid) object returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	overLengthRunes := make([]rune, maxDecimalSeparatorRunes+1)

	for i := range overLengthRunes {
		overLengthRunes[i] = 'x'
	}

	err = nsFracDto.SetDecimalSeparatorRunes(overLengthRunes)

	if err == nil {
		t.Errorf("SetDecimalSeparatorRunes() with over-length rune slice (%d runes) returned nil error; want non-nil error",
			maxDecimalSeparatorRunes+1)
		return
	}

	return
}

func TestNumStrFracDto_SetDecimalSeparatorRunes_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	maxLengthRunes := make([]rune, maxDecimalSeparatorRunes)

	for i := range maxLengthRunes {
		maxLengthRunes[i] = 'x'
	}

	err = nsFracDto.SetDecimalSeparatorRunes(maxLengthRunes)

	if err != nil {
		t.Errorf("SetDecimalSeparatorRunes() with max-length rune slice (%d runes) got error: %v",
			maxDecimalSeparatorRunes, err)
		return
	}

	decSepStr, err := nsFracDto.GetFracDecimalSeparatorStr()

	if err != nil {
		t.Errorf("GetFracDecimalSeparatorStr() got error: %v", err)
		return
	}

	if decSepStr != string(maxLengthRunes) {
		t.Errorf("expected decimal separator = %q, got %q", string(maxLengthRunes), decSepStr)
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00010(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false after SetInvalid(), got true")
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00020(t *testing.T) {

	var nilNumStrFracDto *NumStrFracDto

	err := nilNumStrFracDto.SetInvalid()

	if err == nil {
		t.Errorf("SetInvalid() with nil receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00030(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() on zero-state object got error: %v", err)
		return
	}

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false after SetInvalid() on zero-state object, got true")
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00040(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("-123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	isValid, err := nsFracDto.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("expected isValid = false after SetInvalid(), got true")
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00050(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() second (idempotent) call got error: %v", err)
		return
	}

	if nsFracDto.IsValidNoError() {
		t.Errorf("expected IsValidNoError() = false after repeated SetInvalid() calls, got true")
		return
	}

	return
}

func TestNumStrFracDto_SetInvalid_00060(t *testing.T) {

	nsFracDto := new(NumStrFracDto).NewNumStrFracDto()

	err := nsFracDto.SetPureFracDigits("123", ".")

	if err != nil {
		t.Errorf("SetPureFracDigits() got error: %v", err)
		return
	}

	err = nsFracDto.SetInvalid()

	if err != nil {
		t.Errorf("SetInvalid() got error: %v", err)
		return
	}

	_, err = nsFracDto.GetFracDecimalSeparatorStr()

	if err == nil {
		t.Errorf("GetFracDecimalSeparatorStr() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	numFracDigits, err := nsFracDto.GetNumberOfFracDigits()

	if err == nil {
		t.Errorf("GetNumberOfFracDigits() after SetInvalid() returned nil error; want non-nil error")
		return
	}

	if numFracDigits != 0 {
		t.Errorf("expected numFracDigits = 0 after SetInvalid(), got %d", numFracDigits)
		return
	}

	return
}
