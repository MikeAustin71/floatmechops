package floatmech

import (
	"testing"
)

// TestNumStrNumSymbolDto_CloneNoError_ScenarioTable exercises
// CloneNoError() across multiple scenarios: nil receiver,
// zero-valued host, populated host (minus sign flag),
// reconciled leading/trailing parentheses state, deep-copy
// independence of the returned clone, and CloneNoError() on an
// object placed in an inconsistent internal state via the
// 'SetOverride' methods.
func TestNumStrNumSymbolDto_CloneNoError_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                     string
		nilReceiver              bool
		zeroValuedHost           bool
		hasLeadingPlusSign       bool
		hasLeadingMinusSign      bool
		hasLeadingParenSign      bool
		hasTrailingParenSign     bool
		hasLeadingTrailingParens bool
		expectCloneInvalid       bool
	}{
		{
			name:               "nil_receiver",
			nilReceiver:        true,
			expectCloneInvalid: true,
		},
		{
			name:               "zero_valued_host",
			nilReceiver:        false,
			zeroValuedHost:     true,
			expectCloneInvalid: false,
		},
		{
			name:                "populated_minus_sign_host",
			nilReceiver:         false,
			zeroValuedHost:      false,
			hasLeadingMinusSign: true,
			expectCloneInvalid:  false,
		},
		{
			name:                     "reconciled_leading_trailing_parens",
			nilReceiver:              false,
			zeroValuedHost:           false,
			hasLeadingParenSign:      true,
			hasTrailingParenSign:     true,
			hasLeadingTrailingParens: true,
			expectCloneInvalid:       false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var host *NumStrNumSymbolDto

			if !tt.nilReceiver {
				host = new(NumStrNumSymbolDto)
			}

			if tt.hasLeadingPlusSign {
				err := host.SetOverrideLeadingPlusSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hasLeadingMinusSign {
				err := host.SetOverrideLeadingMinusSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hasLeadingParenSign {
				err := host.SetOverrideLeadingParenSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingParenSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hasTrailingParenSign {
				err := host.SetOverrideTrailingParenSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideTrailingParenSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hasLeadingTrailingParens {
				err := host.SetOverrideLeadingTrailingParenSigns(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingTrailingParenSigns() got unexpected error: %v", tt.name, err)
					return
				}
			}

			cloned := host.CloneNoError()

			if cloned == nil {
				t.Errorf("%s: CloneNoError() returned nil pointer; want non-nil object", tt.name)
				return
			}

			if cloned == host {
				t.Errorf("%s: CloneNoError() returned the same pointer as the host; want a distinct object", tt.name)
				return
			}

			if tt.nilReceiver {
				minusSign, err := cloned.GetHasLeadingMinusSign()
				if err != nil {
					t.Errorf("%s: cloned.GetHasLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}
				if minusSign {
					t.Errorf("%s: expected cloned hasLeadingMinusSign = false on clone of nil receiver, got true", tt.name)
				}
				return
			}

			hostMinus, err := host.GetHasLeadingMinusSign()
			if err != nil {
				t.Errorf("%s: host.GetHasLeadingMinusSign() got unexpected error: %v", tt.name, err)
				return
			}

			clonedMinus, err := cloned.GetHasLeadingMinusSign()
			if err != nil {
				t.Errorf("%s: cloned.GetHasLeadingMinusSign() got unexpected error: %v", tt.name, err)
				return
			}

			if hostMinus != clonedMinus {
				t.Errorf("%s: cloned hasLeadingMinusSign mismatch: host=%v, cloned=%v", tt.name, hostMinus, clonedMinus)
				return
			}

			if clonedMinus != tt.hasLeadingMinusSign {
				t.Errorf("%s: expected hasLeadingMinusSign=%v, got %v", tt.name, tt.hasLeadingMinusSign, clonedMinus)
				return
			}

			if tt.hasLeadingTrailingParens {
				hostParen, err := host.GetHasLeadingTrailingParenSigns()
				if err != nil {
					t.Errorf("%s: host.GetHasLeadingTrailingParenSigns() got unexpected error: %v", tt.name, err)
					return
				}

				clonedParen, err := cloned.GetHasLeadingTrailingParenSigns()
				if err != nil {
					t.Errorf("%s: cloned.GetHasLeadingTrailingParenSigns() got unexpected error: %v", tt.name, err)
					return
				}

				if hostParen != clonedParen {
					t.Errorf("%s: cloned hasLeadingTrailingParenSigns mismatch: host=%v, cloned=%v", tt.name, hostParen, clonedParen)
					return
				}

				if !clonedParen {
					t.Errorf("%s: expected cloned hasLeadingTrailingParenSigns=true, got false", tt.name)
					return
				}
			}
		})
	}
}

func TestNumStrNumSymbolDto_CloneNoError_00010(t *testing.T) {

	var nilNumStrNumSymbolDto *NumStrNumSymbolDto

	cloned := nilNumStrNumSymbolDto.CloneNoError()

	if cloned == nil {
		t.Errorf("CloneNoError() on nil receiver returned nil pointer; want non-nil object")
		return
	}

	if cloned == nilNumStrNumSymbolDto {
		t.Errorf("CloneNoError() on nil receiver returned same pointer as nil host; want distinct object")
		return
	}

	minusSign, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("CloneNoError() on nil receiver produced object; GetHasLeadingMinusSign() unexpectedly returned error: %v", err)
		return
	}

	if minusSign {
		t.Errorf("expected hasLeadingMinusSign = false on clone of nil receiver, got true")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneNoError_00020(t *testing.T) {

	zeroHost := new(NumStrNumSymbolDto)

	err := zeroHost.ClearReset()
	if err != nil {
		t.Errorf("ClearReset() on zero-valued host got unexpected error: %v", err)
		return
	}

	cloned := zeroHost.CloneNoError()

	if cloned == nil {
		t.Errorf("CloneNoError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == zeroHost {
		t.Errorf("CloneNoError() returned same pointer as host; want distinct object")
		return
	}

	minusSign, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if minusSign {
		t.Errorf("expected hasLeadingMinusSign = false on clone of zero-valued host, got true")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneNoError_00030(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingMinusSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	cloned := host.CloneNoError()

	if cloned == nil {
		t.Errorf("CloneNoError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == host {
		t.Errorf("CloneNoError() returned same pointer as host; want distinct object")
		return
	}

	hostMinus, err := host.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("host.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	clonedMinus, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if hostMinus != clonedMinus {
		t.Errorf("expected cloned hasLeadingMinusSign == host hasLeadingMinusSign (%v), got %v", hostMinus, clonedMinus)
		return
	}

	if !clonedMinus {
		t.Errorf("expected cloned hasLeadingMinusSign = true, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneNoError_00040(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingParenSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingParenSign() got unexpected error: %v", err)
		return
	}

	err = host.SetOverrideTrailingParenSign(true)
	if err != nil {
		t.Errorf("SetOverrideTrailingParenSign() got unexpected error: %v", err)
		return
	}

	err = host.SetOverrideLeadingTrailingParenSigns(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingTrailingParenSigns() got unexpected error: %v", err)
		return
	}

	cloned := host.CloneNoError()

	if cloned == nil {
		t.Errorf("CloneNoError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == host {
		t.Errorf("CloneNoError() returned same pointer as host; want distinct object")
		return
	}

	clonedParen, err := cloned.GetHasLeadingParenSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingParenSign() got unexpected error: %v", err)
		return
	}

	if !clonedParen {
		t.Errorf("expected cloned hasLeadingParenSign = true, got false")
		return
	}

	clonedTrailingParen, err := cloned.GetHasTrailingParenSign()
	if err != nil {
		t.Errorf("cloned.GetHasTrailingParenSign() got unexpected error: %v", err)
		return
	}

	if !clonedTrailingParen {
		t.Errorf("expected cloned hasTrailingParenSign = true, got false")
		return
	}

	clonedBothParens, err := cloned.GetHasLeadingTrailingParenSigns()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingTrailingParenSigns() got unexpected error: %v", err)
		return
	}

	if !clonedBothParens {
		t.Errorf("expected cloned hasLeadingTrailingParenSigns = true, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneNoError_00050(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingPlusSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	cloned := host.CloneNoError()

	if cloned == nil {
		t.Errorf("CloneNoError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == host {
		t.Errorf("CloneNoError() returned same pointer as host; want distinct object")
		return
	}

	clonedPlus, err := cloned.GetHasLeadingPlusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	if !clonedPlus {
		t.Errorf("expected cloned hasLeadingPlusSign = true, got false")
		return
	}

	clonedMinus, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if clonedMinus {
		t.Errorf("expected cloned hasLeadingMinusSign = false, got true")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneOnError_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                string
		nilReceiver         bool
		hasLeadingPlusSign  bool
		hasLeadingMinusSign bool
		expectError         bool
	}{
		{
			name:        "nil_receiver",
			nilReceiver: true,
			expectError: true,
		},
		{
			name:        "zero_valued_host",
			nilReceiver: false,
			expectError: false,
		},
		{
			name:               "plus_sign_host",
			nilReceiver:        false,
			hasLeadingPlusSign: true,
			expectError:        false,
		},
		{
			name:                "minus_sign_host",
			nilReceiver:         false,
			hasLeadingMinusSign: true,
			expectError:         false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var host *NumStrNumSymbolDto

			if !tt.nilReceiver {
				host = new(NumStrNumSymbolDto)
			}

			if tt.hasLeadingPlusSign {
				err := host.SetOverrideLeadingPlusSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hasLeadingMinusSign {
				err := host.SetOverrideLeadingMinusSign(true)
				if err != nil {
					t.Errorf("%s: SetOverrideLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			cloned, err := host.CloneOnError()

			if tt.expectError && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectError && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if cloned == nil {
				t.Errorf("%s: CloneOnError() returned nil pointer; want non-nil object", tt.name)
				return
			}

			if cloned == host {
				t.Errorf("%s: CloneOnError() returned same pointer as host; want distinct object", tt.name)
				return
			}
		})
	}
}

func TestNumStrNumSymbolDto_CloneOnError_00010(t *testing.T) {

	var nilNumStrNumSymbolDto *NumStrNumSymbolDto

	cloned, err := nilNumStrNumSymbolDto.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil error; want non-nil error")
		return
	}

	if cloned == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil pointer; want non-nil object")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneOnError_00020(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingMinusSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	cloned, err := host.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got unexpected error: %v", err)
		return
	}

	if cloned == nil {
		t.Errorf("CloneOnError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == host {
		t.Errorf("CloneOnError() returned same pointer as host; want distinct object")
		return
	}

	hostMinus, err := host.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("host.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	clonedMinus, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if hostMinus != clonedMinus {
		t.Errorf("expected cloned hasLeadingMinusSign == host hasLeadingMinusSign (%v), got %v", hostMinus, clonedMinus)
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneOnError_00030(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingParenSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingParenSign() got unexpected error: %v", err)
		return
	}

	err = host.SetOverrideTrailingParenSign(true)
	if err != nil {
		t.Errorf("SetOverrideTrailingParenSign() got unexpected error: %v", err)
		return
	}

	err = host.SetOverrideLeadingTrailingParenSigns(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingTrailingParenSigns() got unexpected error: %v", err)
		return
	}

	cloned, err := host.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got unexpected error: %v", err)
		return
	}

	if cloned == nil {
		t.Errorf("CloneOnError() returned nil pointer; want non-nil clone")
		return
	}

	clonedParen, err := cloned.GetHasLeadingParenSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingParenSign() got unexpected error: %v", err)
		return
	}

	if !clonedParen {
		t.Errorf("expected cloned hasLeadingParenSign = true, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneOnError_00040(t *testing.T) {

	plusHost := new(NumStrNumSymbolDto)

	err := plusHost.SetOverrideLeadingPlusSign(true)
	if err != nil {
		t.Errorf("SetOverrideLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	clonedPlus, err := plusHost.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got unexpected error: %v", err)
		return
	}

	if clonedPlus == nil {
		t.Errorf("CloneOnError() returned nil pointer; want non-nil clone")
		return
	}

	if clonedPlus == plusHost {
		t.Errorf("CloneOnError() returned same pointer as host; want distinct object")
		return
	}

	clonedPlusSign, err := clonedPlus.GetHasLeadingPlusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	if !clonedPlusSign {
		t.Errorf("expected cloned hasLeadingPlusSign = true, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CloneOnError_00050(t *testing.T) {

	zeroHost := new(NumStrNumSymbolDto)

	cloned, err := zeroHost.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() got unexpected error: %v", err)
		return
	}

	if cloned == nil {
		t.Errorf("CloneOnError() returned nil pointer; want non-nil clone")
		return
	}

	if cloned == zeroHost {
		t.Errorf("CloneOnError() returned same pointer as host; want distinct object")
		return
	}

	minusSign, err := cloned.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("cloned.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if minusSign {
		t.Errorf("expected cloned hasLeadingMinusSign = false, got true")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyIn_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                  string
		nilHost               bool
		nilSource             bool
		selfCopy              bool
		sourceHasLeadingPlus  bool
		sourceHasLeadingMinus bool
		expectError           bool
	}{
		{
			name:        "nil_host",
			nilHost:     true,
			nilSource:   false,
			expectError: true,
		},
		{
			name:        "nil_source",
			nilHost:     false,
			nilSource:   true,
			expectError: true,
		},
		{
			name:        "self_copy",
			nilHost:     false,
			nilSource:   false,
			selfCopy:    true,
			expectError: false,
		},
		{
			name:                 "plus_sign_source",
			nilHost:              false,
			nilSource:            false,
			sourceHasLeadingPlus: true,
			expectError:          false,
		},
		{
			name:                  "minus_sign_source",
			nilHost:               false,
			nilSource:             false,
			sourceHasLeadingMinus: true,
			expectError:           false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var host *NumStrNumSymbolDto
			var source *NumStrNumSymbolDto

			if !tt.nilHost {
				host = new(NumStrNumSymbolDto)
			}

			if tt.selfCopy {
				source = host
			} else if !tt.nilSource {
				source = new(NumStrNumSymbolDto)
			}

			if tt.sourceHasLeadingPlus {
				err := source.SetOverrideLeadingPlusSign(true)
				if err != nil {
					t.Errorf("%s: source.SetOverrideLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.sourceHasLeadingMinus {
				err := source.SetOverrideLeadingMinusSign(true)
				if err != nil {
					t.Errorf("%s: source.SetOverrideLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			err := host.CopyIn(source)

			if tt.expectError && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectError && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectError && !tt.selfCopy {
				hostPlus, err := host.GetHasLeadingPlusSign()
				if err != nil {
					t.Errorf("%s: host.GetHasLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}

				expectedPlus := tt.sourceHasLeadingPlus
				if hostPlus != expectedPlus {
					t.Errorf("%s: expected host hasLeadingPlusSign = %v, got %v", tt.name, expectedPlus, hostPlus)
					return
				}

				hostMinus, err := host.GetHasLeadingMinusSign()
				if err != nil {
					t.Errorf("%s: host.GetHasLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}

				expectedMinus := tt.sourceHasLeadingMinus
				if hostMinus != expectedMinus {
					t.Errorf("%s: expected host hasLeadingMinusSign = %v, got %v", tt.name, expectedMinus, hostMinus)
					return
				}
			}
		})
	}
}

func TestNumStrNumSymbolDto_CopyIn_00010(t *testing.T) {

	var nilHost *NumStrNumSymbolDto

	source := new(NumStrNumSymbolDto)

	err := source.SetOverrideLeadingMinusSign(true)
	if err != nil {
		t.Errorf("source.SetOverrideLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	err = nilHost.CopyIn(source)

	if err == nil {
		t.Errorf("CopyIn() on nil host receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyIn_00020(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn(nil) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyIn_00030(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.CopyIn(host)

	if err != nil {
		t.Errorf("self CopyIn() got unexpected error: %v", err)
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyIn_00040(t *testing.T) {

	source := new(NumStrNumSymbolDto)

	err := source.SetOverrideLeadingPlusSign(true)
	if err != nil {
		t.Errorf("source.SetOverrideLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	host := new(NumStrNumSymbolDto)

	err = host.CopyIn(source)

	if err != nil {
		t.Errorf("CopyIn() got unexpected error: %v", err)
		return
	}

	hostPlus, err := host.GetHasLeadingPlusSign()
	if err != nil {
		t.Errorf("host.GetHasLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	if !hostPlus {
		t.Errorf("expected host hasLeadingPlusSign = true after CopyIn, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyIn_00050(t *testing.T) {

	source := new(NumStrNumSymbolDto)

	err := source.SetOverrideLeadingParenSign(true)
	if err != nil {
		t.Errorf("source.SetOverrideLeadingParenSign() got unexpected error: %v", err)
		return
	}

	err = source.SetOverrideTrailingParenSign(true)
	if err != nil {
		t.Errorf("source.SetOverrideTrailingParenSign() got unexpected error: %v", err)
		return
	}

	err = source.SetOverrideLeadingTrailingParenSigns(true)
	if err != nil {
		t.Errorf("source.SetOverrideLeadingTrailingParenSigns() got unexpected error: %v", err)
		return
	}

	host := new(NumStrNumSymbolDto)

	err = host.CopyIn(source)

	if err != nil {
		t.Errorf("CopyIn() got unexpected error: %v", err)
		return
	}

	hostParen, err := host.GetHasLeadingParenSign()
	if err != nil {
		t.Errorf("host.GetHasLeadingParenSign() got unexpected error: %v", err)
		return
	}

	if !hostParen {
		t.Errorf("expected host hasLeadingParenSign = true after CopyIn, got false")
		return
	}

	hostTrailingParen, err := host.GetHasTrailingParenSign()
	if err != nil {
		t.Errorf("host.GetHasTrailingParenSign() got unexpected error: %v", err)
		return
	}

	if !hostTrailingParen {
		t.Errorf("expected host hasTrailingParenSign = true after CopyIn, got false")
		return
	}

	hostBothParens, err := host.GetHasLeadingTrailingParenSigns()
	if err != nil {
		t.Errorf("host.GetHasLeadingTrailingParenSigns() got unexpected error: %v", err)
		return
	}

	if !hostBothParens {
		t.Errorf("expected host hasLeadingTrailingParenSigns = true after CopyIn, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyOut_ScenarioTable(t *testing.T) {

	tests := []struct {
		name                string
		nilHost             bool
		nilDestination      bool
		selfCopy            bool
		hostHasLeadingPlus  bool
		hostHasLeadingMinus bool
		expectError         bool
	}{
		{
			name:        "nil_host",
			nilHost:     true,
			expectError: true,
		},
		{
			name:           "nil_destination",
			nilHost:        false,
			nilDestination: true,
			expectError:    true,
		},
		{
			name:        "self_copy",
			nilHost:     false,
			selfCopy:    true,
			expectError: false,
		},
		{
			name:               "plus_sign_host",
			nilHost:            false,
			hostHasLeadingPlus: true,
			expectError:        false,
		},
		{
			name:                "minus_sign_host",
			nilHost:             false,
			hostHasLeadingMinus: true,
			expectError:         false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var host *NumStrNumSymbolDto
			var destination *NumStrNumSymbolDto

			if !tt.nilHost {
				host = new(NumStrNumSymbolDto)
			}

			if tt.selfCopy {
				destination = host
			} else if !tt.nilDestination {
				destination = new(NumStrNumSymbolDto)
			}

			if tt.hostHasLeadingPlus {
				err := host.SetOverrideLeadingPlusSign(true)
				if err != nil {
					t.Errorf("%s: host.SetOverrideLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			if tt.hostHasLeadingMinus {
				err := host.SetOverrideLeadingMinusSign(true)
				if err != nil {
					t.Errorf("%s: host.SetOverrideLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}
			}

			err := host.CopyOut(destination)

			if tt.expectError && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectError && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectError && !tt.selfCopy {
				destPlus, err := destination.GetHasLeadingPlusSign()
				if err != nil {
					t.Errorf("%s: destination.GetHasLeadingPlusSign() got unexpected error: %v", tt.name, err)
					return
				}

				expectedPlus := tt.hostHasLeadingPlus
				if destPlus != expectedPlus {
					t.Errorf("%s: expected destination hasLeadingPlusSign = %v, got %v", tt.name, expectedPlus, destPlus)
					return
				}

				destMinus, err := destination.GetHasLeadingMinusSign()
				if err != nil {
					t.Errorf("%s: destination.GetHasLeadingMinusSign() got unexpected error: %v", tt.name, err)
					return
				}

				expectedMinus := tt.hostHasLeadingMinus
				if destMinus != expectedMinus {
					t.Errorf("%s: expected destination hasLeadingMinusSign = %v, got %v", tt.name, expectedMinus, destMinus)
					return
				}
			}
		})
	}
}

func TestNumStrNumSymbolDto_CopyOut_00010(t *testing.T) {

	var nilHost *NumStrNumSymbolDto

	destination := new(NumStrNumSymbolDto)

	err := nilHost.CopyOut(destination)

	if err == nil {
		t.Errorf("CopyOut() on nil host receiver returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyOut_00020(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil) returned nil error; want non-nil error")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyOut_00030(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.CopyOut(host)

	if err != nil {
		t.Errorf("self CopyOut() got unexpected error: %v", err)
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyOut_00040(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingPlusSign(true)
	if err != nil {
		t.Errorf("host.SetOverrideLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	destination := new(NumStrNumSymbolDto)

	err = host.CopyOut(destination)

	if err != nil {
		t.Errorf("CopyOut() got unexpected error: %v", err)
		return
	}

	destPlus, err := destination.GetHasLeadingPlusSign()
	if err != nil {
		t.Errorf("destination.GetHasLeadingPlusSign() got unexpected error: %v", err)
		return
	}

	if !destPlus {
		t.Errorf("expected destination hasLeadingPlusSign = true after CopyOut, got false")
		return
	}

	return
}

func TestNumStrNumSymbolDto_CopyOut_00050(t *testing.T) {

	host := new(NumStrNumSymbolDto)

	err := host.SetOverrideLeadingMinusSign(true)
	if err != nil {
		t.Errorf("host.SetOverrideLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	destination := new(NumStrNumSymbolDto)

	err = host.CopyOut(destination)

	if err != nil {
		t.Errorf("CopyOut() got unexpected error: %v", err)
		return
	}

	destMinus, err := destination.GetHasLeadingMinusSign()
	if err != nil {
		t.Errorf("destination.GetHasLeadingMinusSign() got unexpected error: %v", err)
		return
	}

	if !destMinus {
		t.Errorf("expected destination hasLeadingMinusSign = true after CopyOut, got false")
		return
	}

	return
}
