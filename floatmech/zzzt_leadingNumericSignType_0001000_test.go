package floatmech

import (
	"testing"
)

// TestLeadingNumericSignType_NewLeadingNumericSignType verifies
// that the constructor returns a valid object with the default
// LeadingMinusSign sign state.
func TestLeadingNumericSignType_NewLeadingNumericSignType(t *testing.T) {

	lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	if lnst == nil {
		t.Errorf("NewLeadingNumericSignType() returned nil")
		return
	}

	if lnst.IsValidNoError() == false {
		t.Errorf("NewLeadingNumericSignType() object reports invalid")
		return
	}

	if lnst.IsLeadingMinus() == false {
		t.Errorf("default sign state expected LeadingMinusSign")
		return
	}

	if lnst.String() != "LeadingMinus" {
		t.Errorf("String() = %q, want %q", lnst.String(), "LeadingMinus")
		return
	}

	return
}

// TestLeadingNumericSignType_SettersAndPredicates exercises the
// five public Set* methods and the five public Is* predicate
// methods across every enumerated sign state, plus the nil
// receiver behavior.
func TestLeadingNumericSignType_SettersAndPredicates(t *testing.T) {

	tests := []struct {
		name            string
		applyState      func(*LeadingNumericSignType)
		expectMinus     bool
		expectPlus      bool
		expectImplied   bool
		expectParen     bool
		expectValid     bool
		expectInvalid   bool
		expectStringVal string
	}{
		{
			name:            "minus_sign_state",
			applyState:      func(lnst *LeadingNumericSignType) { lnst.SetLeadingMinusSign() },
			expectMinus:     true,
			expectValid:     true,
			expectInvalid:   false,
			expectStringVal: "LeadingMinus",
		},
		{
			name:            "plus_sign_state",
			applyState:      func(lnst *LeadingNumericSignType) { lnst.SetLeadingPlusSign() },
			expectPlus:      true,
			expectValid:     true,
			expectInvalid:   false,
			expectStringVal: "LeadingPlus",
		},
		{
			name:            "implied_plus_sign_state",
			applyState:      func(lnst *LeadingNumericSignType) { lnst.SetImpliedPlusSign() },
			expectImplied:   true,
			expectValid:     true,
			expectInvalid:   false,
			expectStringVal: "ImpliedPlus",
		},
		{
			name:            "leading_trailing_paren_sign_state",
			applyState:      func(lnst *LeadingNumericSignType) { lnst.SetLeadingTrailingParenSigns() },
			expectParen:     true,
			expectValid:     true,
			expectInvalid:   false,
			expectStringVal: "LeadingTrailingParen",
		},
		{
			name:            "invalid_sign_state",
			applyState:      func(lnst *LeadingNumericSignType) { lnst.SetInvalidLeadingSign() },
			expectValid:     false,
			expectInvalid:   true,
			expectStringVal: "InvalidLeadingSign",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			lnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

			tt.applyState(lnst)

			if lnst.IsLeadingMinus() != tt.expectMinus {
				t.Errorf("IsLeadingMinus() = %v, want %v",
					lnst.IsLeadingMinus(), tt.expectMinus)
				return
			}

			if lnst.IsLeadingPlus() != tt.expectPlus {
				t.Errorf("IsLeadingPlus() = %v, want %v",
					lnst.IsLeadingPlus(), tt.expectPlus)
				return
			}

			if lnst.IsImpliedPlusSign() != tt.expectImplied {
				t.Errorf("IsImpliedPlusSign() = %v, want %v",
					lnst.IsImpliedPlusSign(), tt.expectImplied)
				return
			}

			if lnst.IsLeadingTrailingParen() != tt.expectParen {
				t.Errorf("IsLeadingTrailingParen() = %v, want %v",
					lnst.IsLeadingTrailingParen(), tt.expectParen)
				return
			}

			if lnst.IsInvalidLeadingSign() != tt.expectInvalid {
				t.Errorf("IsInvalidLeadingSign() = %v, want %v",
					lnst.IsInvalidLeadingSign(), tt.expectInvalid)
				return
			}

			if lnst.String() != tt.expectStringVal {
				t.Errorf("String() = %q, want %q",
					lnst.String(), tt.expectStringVal)
				return
			}

			if lnst.IsValidNoError() != tt.expectValid {
				t.Errorf("IsValidNoError() = %v, want %v",
					lnst.IsValidNoError(), tt.expectValid)
				return
			}
		})
	}

	return
}

// TestLeadingNumericSignType_NilReceiver verifies that every
// public method tolerates a nil pointer receiver without
// panicking.
func TestLeadingNumericSignType_NilReceiver(t *testing.T) {

	var lnst *LeadingNumericSignType

	lnst.SetLeadingMinusSign()
	lnst.SetLeadingPlusSign()
	lnst.SetImpliedPlusSign()
	lnst.SetLeadingTrailingParenSigns()
	lnst.SetInvalidLeadingSign()

	if lnst.IsLeadingMinus() != false {
		t.Errorf("nil receiver IsLeadingMinus() = true, want false")
		return
	}

	if lnst.IsLeadingPlus() != false {
		t.Errorf("nil receiver IsLeadingPlus() = true, want false")
		return
	}

	if lnst.IsImpliedPlusSign() != false {
		t.Errorf("nil receiver IsImpliedPlusSign() = true, want false")
		return
	}

	if lnst.IsLeadingTrailingParen() != false {
		t.Errorf("nil receiver IsLeadingTrailingParen() = true, want false")
		return
	}

	if lnst.IsInvalidLeadingSign() != true {
		t.Errorf("nil receiver IsInvalidLeadingSign() = false, want true")
		return
	}

	if lnst.IsValidNoError() != false {
		t.Errorf("nil receiver IsValidNoError() = true, want false")
		return
	}

	if _, err := lnst.IsValidOnError(); err == nil {
		t.Errorf("nil receiver IsValidOnError() error = nil, want non-nil")
		return
	}

	if lnst.String() != "InvalidLeadingSign" {
		t.Errorf("nil receiver String() = %q, want %q",
			lnst.String(), "InvalidLeadingSign")
		return
	}

	if clone := lnst.CloneNoError(); clone == nil || clone.IsValidNoError() {
		t.Errorf("nil receiver CloneNoError() returned valid object, want invalid")
		return
	}

	if _, err := lnst.CloneOnError(); err == nil {
		t.Errorf("nil receiver CloneOnError() error = nil, want non-nil")
		return
	}

	if err := lnst.CopyIn(new(LeadingNumericSignType)); err == nil {
		t.Errorf("nil receiver CopyIn() error = nil, want non-nil")
		return
	}

	if err := lnst.CopyOut(new(LeadingNumericSignType)); err == nil {
		t.Errorf("nil receiver CopyOut() error = nil, want non-nil")
		return
	}

	return
}

// TestLeadingNumericSignType_IsValidOnError verifies that the
// IsValidOnError() method reports 'false' plus a non-nil error
// for an invalid object and 'true' plus a nil error for a valid
// object.
func TestLeadingNumericSignType_IsValidOnError(t *testing.T) {

	validLnst := new(LeadingNumericSignType).NewLeadingNumericSignType()

	isValid, err := validLnst.IsValidOnError()

	if isValid != true || err != nil {
		t.Errorf("valid object IsValidOnError() = (%v, %v), want (true, nil)",
			isValid, err)
		return
	}

	invalidLnst := new(LeadingNumericSignType)

	isValid, err = invalidLnst.IsValidOnError()

	if isValid != false {
		t.Errorf("invalid object IsValidOnError() validity = %v, want false",
			isValid)
		return
	}

	if err == nil {
		t.Errorf("invalid object IsValidOnError() error = nil, want non-nil")
		return
	}

	return
}

// TestLeadingNumericSignType_CloneNoError verifies that
// CloneNoError() produces a distinct object carrying the same
// sign state and validity flag.
func TestLeadingNumericSignType_CloneNoError(t *testing.T) {

	source := new(LeadingNumericSignType).NewLeadingNumericSignType()

	source.SetImpliedPlusSign()

	clone := source.CloneNoError()

	if clone == nil {
		t.Errorf("CloneNoError() returned nil")
		return
	}

	if clone == source {
		t.Errorf("CloneNoError() returned the host object itself")
		return
	}

	if clone.IsValidNoError() == false {
		t.Errorf("clone object reports invalid")
		return
	}

	if clone.IsImpliedPlusSign() == false {
		t.Errorf("clone lost ImpliedPlusSign state")
		return
	}

	if clone.String() != source.String() {
		t.Errorf("clone String() = %q, want %q",
			clone.String(), source.String())
		return
	}

	return
}

// TestLeadingNumericSignType_CloneOnError verifies that
// CloneOnError() reports success for a valid object and returns
// a non-nil error for a nil receiver.
func TestLeadingNumericSignType_CloneOnError(t *testing.T) {

	source := new(LeadingNumericSignType).NewLeadingNumericSignType()

	source.SetLeadingPlusSign()

	clone, err := source.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	if clone == nil {
		t.Errorf("CloneOnError() returned nil clone")
		return
	}

	if clone.IsLeadingPlus() == false {
		t.Errorf("clone lost LeadingPlusSign state")
		return
	}

	var nilLnst *LeadingNumericSignType

	if _, err := nilLnst.CloneOnError(); err == nil {
		t.Errorf("nil receiver CloneOnError() error = nil, want non-nil")
		return
	}

	return
}

// TestLeadingNumericSignType_CopyIn verifies that CopyIn()
// transfers member variable values from a source object into the
// host object and rejects nil input.
func TestLeadingNumericSignType_CopyIn(t *testing.T) {

	source := new(LeadingNumericSignType).NewLeadingNumericSignType()

	source.SetLeadingTrailingParenSigns()

	dest := new(LeadingNumericSignType)

	err := dest.CopyIn(source)

	if err != nil {
		t.Errorf("CopyIn() returned unexpected error: %v", err)
		return
	}

	if dest.IsLeadingTrailingParen() == false {
		t.Errorf("host failed to receive LeadingTrailingParenSigns state")
		return
	}

	if dest.IsValidNoError() == false {
		t.Errorf("host reports invalid after CopyIn()")
		return
	}

	if err := dest.CopyIn(nil); err == nil {
		t.Errorf("CopyIn(nil) error = nil, want non-nil")
		return
	}

	var nilLnst *LeadingNumericSignType

	if err := nilLnst.CopyIn(source); err == nil {
		t.Errorf("nil receiver CopyIn() error = nil, want non-nil")
		return
	}

	return
}

// TestLeadingNumericSignType_CopyOut verifies that CopyOut()
// transfers member variable values from the host object into an
// outgoing destination object and rejects nil destinations.
func TestLeadingNumericSignType_CopyOut(t *testing.T) {

	source := new(LeadingNumericSignType).NewLeadingNumericSignType()

	source.SetLeadingPlusSign()

	dest := new(LeadingNumericSignType)

	err := source.CopyOut(dest)

	if err != nil {
		t.Errorf("CopyOut() returned unexpected error: %v", err)
		return
	}

	if dest.IsLeadingPlus() == false {
		t.Errorf("destination failed to receive LeadingPlusSign state")
		return
	}

	if dest.IsValidNoError() == false {
		t.Errorf("destination reports invalid after CopyOut()")
		return
	}

	if err := source.CopyOut(nil); err == nil {
		t.Errorf("CopyOut(nil) error = nil, want non-nil")
		return
	}

	var nilLnst *LeadingNumericSignType

	if err := nilLnst.CopyOut(dest); err == nil {
		t.Errorf("nil receiver CopyOut() error = nil, want non-nil")
		return
	}

	return
}

// TestLeadingNumericSignType_SciNotationNumDtoIntegration
// verifies that the zero value of the LeadingNumericSignType
// struct field on SciNotationNumDto behaves as the invalid sign
// state.
func TestLeadingNumericSignType_SciNotationNumDtoIntegration(t *testing.T) {

	sciDto := new(SciNotationNumDto)

	if sciDto.exponentLeadingSign.IsValidNoError() != false {
		t.Errorf("zero-valued struct field reports valid, want invalid")
		return
	}

	if sciDto.exponentLeadingSign.String() != "InvalidLeadingSign" {
		t.Errorf("zero-valued struct field String() = %q, want %q",
			sciDto.exponentLeadingSign.String(), "InvalidLeadingSign")
		return
	}

	sciDto.exponentLeadingSign = *new(LeadingNumericSignType).NewLeadingNumericSignType()

	if sciDto.exponentLeadingSign.IsValidNoError() != true {
		t.Errorf("re-initialized struct field reports invalid, want valid")
		return
	}

	if sciDto.exponentLeadingSign.IsLeadingMinus() == false {
		t.Errorf("re-initialized struct field lost LeadingMinusSign state")
		return
	}

	return
}
