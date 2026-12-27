package floatmech

import (
	"math/big"
	"testing"
)

func TestRoundingType_EnumString_00010(t *testing.T) {
	tests := []struct {
		name  string
		value RoundingTypeState
		want  string
	}{
		{
			name:  "ToNearestEvenVal",
			value: ToNearestEvenVal,
			want:  "ToNearestEven",
		},
		{
			name:  "ToNearestAwayVal",
			value: ToNearestAwayVal,
			want:  "ToNearestAway",
		},
		{
			name:  "ToZeroVal",
			value: ToZeroVal,
			want:  "ToZero",
		},
		{
			name:  "AwayFromZeroVal",
			value: AwayFromZeroVal,
			want:  "AwayFromZero",
		},
		{
			name:  "ToNegativeInfVal",
			value: ToNegativeInfVal,
			want:  "ToNegativeInf",
		},
		{
			name:  "ToPositiveInfVal",
			value: ToPositiveInfVal,
			want:  "ToPositiveInf",
		},
		{
			name:  "invalid_sentinel",
			value: InvalidRoundingTypeState,
			want:  "NOT SET - INVALID",
		},
		{
			name:  "invalid_value_above_max",
			value: 6,
			want:  "NOT SET - INVALID",
		},
		{
			name:  "invalid_negative_value",
			value: -1,
			want:  "NOT SET - INVALID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.value.String()
			if got != tt.want {
				t.Errorf("RoundingTypeState.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRoundingType_Values_00010(t *testing.T) {
	if int(ToNearestEvenVal) != 0 {
		t.Errorf("ToNearestEvenVal = %d, want 0", int(ToNearestEvenVal))
	}

	if int(ToNearestAwayVal) != 1 {
		t.Errorf("ToNearestAwayVal = %d, want 1", int(ToNearestAwayVal))
	}

	if int(ToZeroVal) != 2 {
		t.Errorf("ToZeroVal = %d, want 2", int(ToZeroVal))
	}

	if int(AwayFromZeroVal) != 3 {
		t.Errorf("AwayFromZeroVal = %d, want 3", int(AwayFromZeroVal))
	}

	if int(ToNegativeInfVal) != 4 {
		t.Errorf("ToNegativeInfVal = %d, want 4", int(ToNegativeInfVal))
	}

	if int(ToPositiveInfVal) != 5 {
		t.Errorf("ToPositiveInfVal = %d, want 5", int(ToPositiveInfVal))
	}

	if int(InvalidRoundingTypeState) != 6 {
		t.Errorf("InvalidRoundingTypeState = %d, want 6",
			int(InvalidRoundingTypeState))
	}
}

func TestRoundingType_StateAccessors_00010(t *testing.T) {
	var nilRoundingType *RoundingType

	validStates := []RoundingTypeState{
		ToNearestEvenVal,
		ToNearestAwayVal,
		ToZeroVal,
		AwayFromZeroVal,
		ToNegativeInfVal,
		ToPositiveInfVal,
	}

	for _, state := range validStates {
		rt := new(RoundingType)

		rt.SetRoundingState(state)

		if !rt.IsValidNoError() {
			t.Errorf("IsValidNoError() = false for valid state %v", state)
		}

		gotState, err := rt.GetRoundingState()

		if err != nil {
			t.Fatalf("GetRoundingState() unexpected error: %v", err)
		}

		if gotState != state {
			t.Errorf("GetRoundingState() = %v, want %v", gotState, state)
		}

		if rt.String() == "NOT SET - INVALID" {
			t.Errorf("String() = %q for valid state %v", rt.String(), state)
		}
	}

	rt := new(RoundingType)

	rt.SetRoundingState(InvalidRoundingTypeState)

	if rt.IsValidNoError() {
		t.Errorf("IsValidNoError() = true for invalid sentinel")
	}

	if rt.String() != "NOT SET - INVALID" {
		t.Errorf("String() = %q, want %q",
			rt.String(), "NOT SET - INVALID")
	}

	if _, err := rt.GetRoundingState(); err == nil {
		t.Errorf("GetRoundingState() expected error for invalid state")
	}

	if nilRoundingType.IsValidNoError() {
		t.Errorf("IsValidNoError() = true for nil receiver")
	}

	if nilRoundingType.String() != "NOT SET - INVALID" {
		t.Errorf("String() = %q for nil receiver",
			nilRoundingType.String())
	}

	invalidState, err := nilRoundingType.IsValidOnError()

	if invalidState || err == nil {
		t.Errorf("IsValidOnError() = (%v, %v) for nil receiver",
			invalidState, err)
	}
}

func TestRoundingType_SettersAndPredicates_00010(t *testing.T) {
	rt := new(RoundingType)

	rt.SetToNearestEven()

	if !rt.IsNearestEven() {
		t.Errorf("IsNearestEven() = false after SetToNearestEven()")
	}

	rt.SetToNearestAway()

	if !rt.IsNearestAway() {
		t.Errorf("IsNearestAway() = false after SetToNearestAway()")
	}

	rt.SetToZero()

	if !rt.IsToZero() {
		t.Errorf("IsToZero() = false after SetToZero()")
	}

	rt.SetAwayFromZero()

	if !rt.IsAwayFromZero() {
		t.Errorf("IsAwayFromZero() = false after SetAwayFromZero()")
	}

	rt.SetToNegativeInf()

	if !rt.IsToNegativeInf() {
		t.Errorf("IsToNegativeInf() = false after SetToNegativeInf()")
	}

	rt.SetToPositiveInf()

	if !rt.IsToPositiveInf() {
		t.Errorf("IsToPositiveInf() = false after SetToPositiveInf()")
	}

	rt.SetInvalidRoundingType()

	if rt.IsValidNoError() {
		t.Errorf("IsValidNoError() = true after SetInvalidRoundingType()")
	}

	if rt.IsNearestEven() || rt.IsNearestAway() ||
		rt.IsToZero() || rt.IsAwayFromZero() ||
		rt.IsToNegativeInf() || rt.IsToPositiveInf() {
		t.Errorf("predicate returned true for invalid host")
	}

	var nilRoundingType *RoundingType

	nilRoundingType.SetToNearestEven()
	nilRoundingType.SetToNearestAway()
	nilRoundingType.SetToZero()
	nilRoundingType.SetAwayFromZero()
	nilRoundingType.SetToNegativeInf()
	nilRoundingType.SetToPositiveInf()
	nilRoundingType.SetInvalidRoundingType()
	nilRoundingType.SetRoundingState(ToZeroVal)
}

func TestRoundingType_NewConstructors_00010(t *testing.T) {
	rt := new(RoundingType)

	defaultObj := rt.NewRoundingType()

	if defaultObj == nil {
		t.Fatalf("NewRoundingType() returned nil")
	}

	if !defaultObj.IsValidNoError() {
		t.Errorf("NewRoundingType() object is invalid")
	}

	if !defaultObj.IsNearestEven() {
		t.Errorf("NewRoundingType() default state is not " +
			"ToNearestEvenVal")
	}

	validStates := []RoundingTypeState{
		ToNearestEvenVal,
		ToNearestAwayVal,
		ToZeroVal,
		AwayFromZeroVal,
		ToNegativeInfVal,
		ToPositiveInfVal,
	}

	for _, state := range validStates {
		obj, err := rt.NewRoundingTypeFromState(state)

		if err != nil {
			t.Fatalf("NewRoundingTypeFromState(%v) unexpected error: %v",
				state, err)
		}

		if !obj.IsValidNoError() {
			t.Errorf("NewRoundingTypeFromState(%v) object is invalid",
				state)
		}

		gotState, err := obj.GetRoundingState()

		if err != nil || gotState != state {
			t.Errorf("NewRoundingTypeFromState(%v) round-trip failed: "+
				"(%v, %v)", state, gotState, err)
		}
	}

	invalidObj, err := rt.NewRoundingTypeFromState(
		InvalidRoundingTypeState)

	if err != nil {
		t.Fatalf("NewRoundingTypeFromState(InvalidRoundingTypeState) "+
			"unexpected error: %v", err)
	}

	if invalidObj.IsValidNoError() {
		t.Errorf("NewRoundingTypeFromState(InvalidRoundingTypeState) " +
			"object is valid")
	}

	var nilRoundingType *RoundingType

	nilObj, err := nilRoundingType.NewRoundingTypeFromState(
		ToNearestEvenVal)

	if nilObj != nil || err == nil {
		t.Errorf("NewRoundingTypeFromState() on nil receiver returned "+
			"(%v, %v)", nilObj, err)
	}
}

func TestRoundingType_AreEqual_00010(t *testing.T) {
	rt1 := new(RoundingType)

	rt1.SetToNearestEven()

	rt2 := new(RoundingType)

	rt2.SetToNearestEven()

	rt3 := new(RoundingType)

	rt3.SetToNearestAway()

	rtInvalid := new(RoundingType)

	rtInvalid.SetInvalidRoundingType()

	var nilRoundingType *RoundingType

	areEqual, err := rt1.AreEqual(rt1)

	if err != nil || !areEqual {
		t.Errorf("self comparison returned (%v, %v), want (true, nil)",
			areEqual, err)
	}

	areEqual, err = rt1.AreEqual(rt2)

	if err != nil || !areEqual {
		t.Errorf("equal states returned (%v, %v), want (true, nil)",
			areEqual, err)
	}

	areEqual, err = rt1.AreEqual(rt3)

	if err != nil || areEqual {
		t.Errorf("differing states returned (%v, %v), want (false, nil)",
			areEqual, err)
	}

	areEqual, err = rt1.AreEqual(rtInvalid)

	if err != nil || areEqual {
		t.Errorf("invalid guest returned (%v, %v), want (false, nil)",
			areEqual, err)
	}

	areEqual, err = rtInvalid.AreEqual(rt1)

	if err != nil || areEqual {
		t.Errorf("invalid host returned (%v, %v), want (false, nil)",
			areEqual, err)
	}

	_, err = nilRoundingType.AreEqual(rt1)

	if err == nil {
		t.Errorf("nil receiver comparison returned nil error")
	}

	_, err = rt1.AreEqual(nil)

	if err == nil {
		t.Errorf("nil guest comparison returned nil error")
	}
}

func TestRoundingType_CloneAndCopy_00010(t *testing.T) {
	var nilRoundingType *RoundingType

	invalidClone := nilRoundingType.CloneNoError()

	if invalidClone == nil {
		t.Fatalf("CloneNoError() on nil receiver returned nil")
	}

	if invalidClone.IsValidNoError() {
		t.Errorf("CloneNoError() on nil receiver produced a valid clone")
	}

	source := new(RoundingType)

	source.SetToPositiveInf()

	clone := source.CloneNoError()

	if clone == nil || clone == source {
		t.Fatalf("CloneNoError() returned an unexpected object")
	}

	cloneState, err := clone.GetRoundingState()

	if err != nil || cloneState != ToPositiveInfVal {
		t.Errorf("CloneNoError() state round-trip failed: (%v, %v)",
			cloneState, err)
	}

	areEqual, err := source.AreEqual(clone)

	if err != nil || !areEqual {
		t.Errorf("clone comparison returned (%v, %v), want (true, nil)",
			areEqual, err)
	}

	cloned, err := source.CloneOnError()

	if err != nil {
		t.Fatalf("CloneOnError() unexpected error: %v", err)
	}

	if cloned == nil || cloned == source {
		t.Fatalf("CloneOnError() returned an unexpected object")
	}

	clonedState, err := cloned.GetRoundingState()

	if err != nil || clonedState != ToPositiveInfVal {
		t.Errorf("CloneOnError() state round-trip failed: (%v, %v)",
			clonedState, err)
	}

	dest := new(RoundingType)

	dest.SetRoundingState(ToNearestEvenVal)

	source.SetToPositiveInf()

	err = source.CopyIn(dest)

	if err != nil {
		t.Fatalf("CopyIn() unexpected error: %v", err)
	}

	sourceState, err := source.GetRoundingState()

	if err != nil || sourceState != ToNearestEvenVal {
		t.Errorf("CopyIn() state round-trip failed: (%v, %v)",
			sourceState, err)
	}

	source.SetToPositiveInf()

	sourceState2, err2 := source.GetRoundingState()

	if err2 != nil || sourceState2 != ToPositiveInfVal {
		t.Errorf("host unexpectedly changed by source mutation: (%v, %v)",
			sourceState2, err2)
	}

	sourceCopy := new(RoundingType)

	sourceCopy.SetRoundingState(ToNearestAwayVal)

	err = source.CopyOut(sourceCopy)

	if err != nil {
		t.Fatalf("CopyOut() unexpected error: %v", err)
	}

	sourceCopyState, err := sourceCopy.GetRoundingState()

	if err != nil || sourceCopyState != ToPositiveInfVal {
		t.Errorf("CopyOut() state round-trip failed: (%v, %v)",
			sourceCopyState, err)
	}

	_ = source.CopyIn(source)

	_ = source.CopyOut(source)

	_, err = nilRoundingType.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil error")
	}

	err = nilRoundingType.CopyIn(source)

	if err == nil {
		t.Errorf("CopyIn() on nil receiver returned nil error")
	}

	err = source.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn(nil) returned nil error")
	}

	err = source.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil) returned nil error")
	}

	invalidSource := new(RoundingType)

	invalidSource.SetInvalidRoundingType()

	err = source.CopyIn(invalidSource)

	if err == nil {
		t.Errorf("CopyIn() from invalid source returned nil error")
	}

	if !source.IsValidNoError() {
		t.Errorf("failed CopyIn() corrupted the host object")
	}
}

func TestRoundingType_GetBigMathRoundingMode_00010(t *testing.T) {
	tests := []struct {
		name      string
		state     RoundingTypeState
		want      big.RoundingMode
		wantError bool
	}{
		{
			name:  "ToNearestEvenVal",
			state: ToNearestEvenVal,
			want:  big.ToNearestEven,
		},
		{
			name:  "ToNearestAwayVal",
			state: ToNearestAwayVal,
			want:  big.ToNearestAway,
		},
		{
			name:  "ToZeroVal",
			state: ToZeroVal,
			want:  big.ToZero,
		},
		{
			name:  "AwayFromZeroVal",
			state: AwayFromZeroVal,
			want:  big.AwayFromZero,
		},
		{
			name:  "ToNegativeInfVal",
			state: ToNegativeInfVal,
			want:  big.ToNegativeInf,
		},
		{
			name:  "ToPositiveInfVal",
			state: ToPositiveInfVal,
			want:  big.ToPositiveInf,
		},
		{
			name:      "invalid_sentinel",
			state:     InvalidRoundingTypeState,
			wantError: true,
		},
		{
			name:      "out_of_range",
			state:     6,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := new(RoundingType)

			rt.SetRoundingState(tt.state)

			got, err := rt.GetBigMathRoundingMode()

			if tt.wantError {
				if err == nil {
					t.Errorf("GetBigMathRoundingMode() expected error, " +
						"got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("GetBigMathRoundingMode() unexpected error: %v",
					err)
			}

			if got != tt.want {
				t.Errorf("GetBigMathRoundingMode() = %v, want %v",
					got, tt.want)
			}
		})
	}

	var nilRoundingType *RoundingType

	_, err := nilRoundingType.GetBigMathRoundingMode()

	if err == nil {
		t.Errorf("GetBigMathRoundingMode() on nil receiver " +
			"returned nil error")
	}

	invalidRt := new(RoundingType)

	invalidRt.SetInvalidRoundingType()

	_, err = invalidRt.GetBigMathRoundingMode()

	if err == nil {
		t.Errorf("GetBigMathRoundingMode() on invalid object " +
			"returned nil error")
	}
}

func TestRoundingType_AllValidValuesRoundTrip_00010(t *testing.T) {
	rt := new(RoundingType)

	validStates := []RoundingTypeState{
		ToNearestEvenVal,
		ToNearestAwayVal,
		ToZeroVal,
		AwayFromZeroVal,
		ToNegativeInfVal,
		ToPositiveInfVal,
	}

	for _, state := range validStates {
		rt.SetRoundingState(state)

		if !rt.IsValidNoError() {
			t.Errorf("IsValidNoError() = false for valid state %v", state)
		}

		if rt.String() == "NOT SET - INVALID" {
			t.Errorf("String() = %q for valid state %v",
				rt.String(), state)
		}

		if _, err := rt.GetBigMathRoundingMode(); err != nil {
			t.Errorf("GetBigMathRoundingMode() unexpected error "+
				"for %v: %v", state, err)
		}
	}
}
