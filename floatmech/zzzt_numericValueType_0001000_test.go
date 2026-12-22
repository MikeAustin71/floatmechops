package floatmech

import (
	"testing"
)

// TestNumericValueType_EnumString_00010 exercises the String()
// method defined on the NumericValueTypeState enumerated type,
// including the out-of-range fallback behavior required by the
// enumeration architecture.
func TestNumericValueType_EnumString_00010(t *testing.T) {

	tests := []struct {
		name           string
		valueType      NumericValueTypeState
		expectedString string
	}{
		{
			name:           "invalid_value_type",
			valueType:      InvalidNumericValueTypeState,
			expectedString: "InvalidNumericValueType",
		},
		{
			name:           "integer_value_type",
			valueType:      IntegerValueState,
			expectedString: "IntegerValue",
		},
		{
			name:           "floating_point_value_type",
			valueType:      FloatingPointValueState,
			expectedString: "FloatingPointValue",
		},
		{
			name:           "fraction_part_value_type",
			valueType:      FractionPartValueState,
			expectedString: "FractionPartValue",
		},
		{
			name:           "scientific_notation_value_type",
			valueType:      ScientificNotationValueState,
			expectedString: "ScientificNotationValue",
		},
		{
			name:           "out_of_range_high",
			valueType:      NumericValueTypeState(99),
			expectedString: "InvalidNumericValueType",
		},
		{
			name:           "out_of_range_negative",
			valueType:      NumericValueTypeState(-1),
			expectedString: "InvalidNumericValueType",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			actualString := tt.valueType.String()

			if actualString != tt.expectedString {
				t.Errorf("%s: expected string %q, got %q",
					tt.name, tt.expectedString, actualString)
				return
			}
		})
	}

	return
}

// TestNumericValueType_AreEqual_00010 exercises AreEqual() against
// nil, distinct and identical (self) instances.  The self-instance
// scenario verifies the identical-pointer guard which prevents a
// self-deadlock on the non-reentrant mutex.
func TestNumericValueType_AreEqual_00010(t *testing.T) {

	nvtInteger := new(NumericValueType).NewNumericValueType()

	nvtInteger.SetInteger()

	nvtFloating, err := nvtInteger.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	nvtFloating.SetFloatingPoint()

	isEqual, err := nvtInteger.AreEqual(nvtInteger)

	if err != nil {
		t.Errorf("AreEqual(self) returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("AreEqual(self) returned false; want true")
		return
	}

	isEqual, err = nvtInteger.AreEqual(nvtFloating)

	if err != nil {
		t.Errorf("AreEqual(distinct) returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual(distinct) returned true; want false")
		return
	}

	nvtInvalidClone := nvtFloating.CloneNoError()

	nvtInvalidClone.SetInvalidNumericValueType()

	isEqual, err = nvtFloating.AreEqual(nvtInvalidClone)

	if err != nil {
		t.Errorf("AreEqual(invalid guest) returned unexpected error: %v", err)
		return
	}

	if isEqual {
		t.Errorf("AreEqual(invalid guest) returned true; want false")
		return
	}

	var nilNumericValueType *NumericValueType

	isEqual, err = nilNumericValueType.AreEqual(nvtInteger)

	if err == nil {
		t.Errorf("AreEqual() on nil receiver returned nil error; want non-nil error")
		return
	}

	if isEqual {
		t.Errorf("AreEqual() on nil receiver returned true; want false")
		return
	}

	isEqual, err = nvtInteger.AreEqual(nil)

	if err == nil {
		t.Errorf("AreEqual(nil guest) returned nil error; want non-nil error")
		return
	}

	if isEqual {
		t.Errorf("AreEqual(nil guest) returned true; want false")
		return
	}

	return
}

// TestNumericValueType_SelfCopy_00010 verifies that CopyIn() and
// CopyOut() invoked with identical host and peer pointers perform
// a no-op copy instead of self-deadlocking on the non-reentrant
// mutex.
func TestNumericValueType_SelfCopy_00010(t *testing.T) {

	nvtInteger := new(NumericValueType).NewNumericValueType()

	nvtInteger.SetInteger()

	err := nvtInteger.CopyIn(nvtInteger)

	if err != nil {
		t.Errorf("CopyIn(self) returned unexpected error: %v", err)
		return
	}

	if !nvtInteger.IsInteger() {
		t.Errorf("CopyIn(self) altered the host value type; want Integer")
		return
	}

	err = nvtInteger.CopyOut(nvtInteger)

	if err != nil {
		t.Errorf("CopyOut(self) returned unexpected error: %v", err)
		return
	}

	if !nvtInteger.IsInteger() {
		t.Errorf("CopyOut(self) altered the host value type; want Integer")
		return
	}

	return
}

// TestNumericValueType_StateAccessors_00010 exercises GetValueType()
// and SetValueType() on valid, invalid and nil receivers.  A
// default-constructed NumericValueType object is invalid, so the
// initial GetValueType() call is expected to return an error.
func TestNumericValueType_StateAccessors_00010(t *testing.T) {

	nvtInteger := new(NumericValueType).NewNumericValueType()

	valueType, err := nvtInteger.GetValueType()

	if err == nil {
		t.Errorf("GetValueType() on default invalid object returned nil error; want non-nil error")
		return
	}

	if valueType != InvalidNumericValueTypeState {
		t.Errorf("GetValueType() on default invalid object returned %s; want InvalidNumericValueType", valueType)
		return
	}

	nvtInteger.SetInteger()

	valueType, err = nvtInteger.GetValueType()

	if err != nil {
		t.Errorf("GetValueType() after SetInteger() returned unexpected error: %v", err)
		return
	}

	if valueType != IntegerValueState {
		t.Errorf("GetValueType() after SetInteger() returned %s; want IntegerValue", valueType)
		return
	}

	nvtInteger.SetValueType(FloatingPointValueState)

	valueType, err = nvtInteger.GetValueType()

	if err != nil {
		t.Errorf("GetValueType() after SetValueType() returned unexpected error: %v", err)
		return
	}

	if valueType != FloatingPointValueState {
		t.Errorf("GetValueType() after SetValueType() returned %s; want FloatingPointValue", valueType)
		return
	}

	nvtInteger.SetValueType(InvalidNumericValueTypeState)

	valueType, err = nvtInteger.GetValueType()

	if err == nil {
		t.Errorf("GetValueType() on invalid host returned nil error; want non-nil error")
		return
	}

	if valueType != InvalidNumericValueTypeState {
		t.Errorf("GetValueType() on invalid host returned %s; want InvalidNumericValueType", valueType)
		return
	}

	var nilNumericValueType *NumericValueType

	valueType, err = nilNumericValueType.GetValueType()

	if err == nil {
		t.Errorf("GetValueType() on nil receiver returned nil error; want non-nil error")
		return
	}

	if valueType != InvalidNumericValueTypeState {
		t.Errorf("GetValueType() on nil receiver returned %s; want InvalidNumericValueType", valueType)
		return
	}

	nilNumericValueType.SetValueType(IntegerValueState)

	return
}

// TestNumericValueType_NewNumericValueTypeFromState_00010 exercises
// the enumerated state factory method against valid, invalid and
// out-of-range state constants, plus a nil receiver.
func TestNumericValueType_NewNumericValueTypeFromState_00010(t *testing.T) {

	nvtHost := new(NumericValueType).NewNumericValueType()

	newObj, err := nvtHost.NewNumericValueTypeFromState(FloatingPointValueState)

	if err != nil {
		t.Errorf("NewNumericValueTypeFromState(FloatingPointValueState) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericValueTypeFromState(FloatingPointValueState) returned nil object")
		return
	}

	if !newObj.IsFloatingPoint() {
		t.Errorf("NewNumericValueTypeFromState(FloatingPointValueState) produced a non-floating-point object")
		return
	}

	if !newObj.IsValidNoError() {
		t.Errorf("NewNumericValueTypeFromState(FloatingPointValueState) produced an invalid object")
		return
	}

	newObj, err = nvtHost.NewNumericValueTypeFromState(InvalidNumericValueTypeState)

	if err != nil {
		t.Errorf("NewNumericValueTypeFromState(Invalid) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericValueTypeFromState(Invalid) returned nil object")
		return
	}

	if newObj.IsValidNoError() {
		t.Errorf("NewNumericValueTypeFromState(Invalid) produced a valid object; want invalid")
		return
	}

	newObj, err = nvtHost.NewNumericValueTypeFromState(NumericValueTypeState(42))

	if err != nil {
		t.Errorf("NewNumericValueTypeFromState(out-of-range) returned unexpected error: %v", err)
		return
	}

	if newObj == nil {
		t.Errorf("NewNumericValueTypeFromState(out-of-range) returned nil object")
		return
	}

	if newObj.String() != "InvalidNumericValueType" {
		t.Errorf("NewNumericValueTypeFromState(out-of-range) string = %s; want InvalidNumericValueType", newObj.String())
		return
	}

	var nilNumericValueType *NumericValueType

	newObj, err = nilNumericValueType.NewNumericValueTypeFromState(IntegerValueState)

	if err == nil {
		t.Errorf("NewNumericValueTypeFromState() on nil receiver returned nil error; want non-nil error")
		return
	}

	if newObj != nil {
		t.Errorf("NewNumericValueTypeFromState() on nil receiver returned non-nil object; want nil")
		return
	}

	return
}

// TestNumericValueType_ValidityAndString_00010 exercises
// IsValidNoError(), IsValidOnError() and String() across valid,
// invalid and nil receiver states.
func TestNumericValueType_ValidityAndString_00010(t *testing.T) {

	nvtInteger := new(NumericValueType).NewNumericValueType()

	if nvtInteger.IsValidNoError() {
		t.Errorf("IsValidNoError() on default invalid object returned true; want false")
		return
	}

	nvtInteger.SetInteger()

	if !nvtInteger.IsValidNoError() {
		t.Errorf("IsValidNoError() on valid object returned false; want true")
		return
	}

	isValid, err := nvtInteger.IsValidOnError()

	if err != nil {
		t.Errorf("IsValidOnError() on valid object returned unexpected error: %v", err)
		return
	}

	if !isValid {
		t.Errorf("IsValidOnError() on valid object returned false; want true")
		return
	}

	if nvtInteger.String() != "IntegerValue" {
		t.Errorf("String() on integer object = %s; want IntegerValue", nvtInteger.String())
		return
	}

	nvtInteger.SetScientificNotation()

	if nvtInteger.String() != "ScientificNotationValue" {
		t.Errorf("String() on scientific notation object = %s; want ScientificNotationValue", nvtInteger.String())
		return
	}

	nvtInteger.SetInvalidNumericValueType()

	if nvtInteger.IsValidNoError() {
		t.Errorf("IsValidNoError() on invalid object returned true; want false")
		return
	}

	isValid, err = nvtInteger.IsValidOnError()

	if err == nil {
		t.Errorf("IsValidOnError() on invalid object returned nil error; want non-nil error")
		return
	}

	if isValid {
		t.Errorf("IsValidOnError() on invalid object returned true; want false")
		return
	}

	if nvtInteger.String() != "InvalidNumericValueType" {
		t.Errorf("String() on invalid object = %s; want InvalidNumericValueType", nvtInteger.String())
		return
	}

	var nilNumericValueType *NumericValueType

	if nilNumericValueType.IsValidNoError() {
		t.Errorf("IsValidNoError() on nil receiver returned true; want false")
		return
	}

	if nilNumericValueType.String() != "InvalidNumericValueType" {
		t.Errorf("String() on nil receiver = %s; want InvalidNumericValueType", nilNumericValueType.String())
		return
	}

	return
}

// TestNumericValueType_CloneAndCopy_00010 exercises CloneNoError(),
// CloneOnError(), CopyIn() and CopyOut(), including nil input
// parameter handling.
func TestNumericValueType_CloneAndCopy_00010(t *testing.T) {

	nvtInteger := new(NumericValueType).NewNumericValueType()

	nvtInteger.SetInteger()

	clone, err := nvtInteger.CloneOnError()

	if err != nil {
		t.Errorf("CloneOnError() returned unexpected error: %v", err)
		return
	}

	if clone == nil {
		t.Errorf("CloneOnError() returned nil object")
		return
	}

	isEqual, err := clone.AreEqual(nvtInteger)

	if err != nil {
		t.Errorf("AreEqual() returned unexpected error: %v", err)
		return
	}

	if !isEqual {
		t.Errorf("clone value type does not equal host value type")
		return
	}

	clone.SetFloatingPoint()

	if !clone.IsFloatingPoint() {
		t.Errorf("clone mutation did not take effect; want FloatingPoint")
		return
	}

	if !nvtInteger.IsInteger() {
		t.Errorf("mutating the clone affected the host; want host to remain Integer")
		return
	}

	noErrorClone := nvtInteger.CloneNoError()

	if noErrorClone == nil {
		t.Errorf("CloneNoError() returned nil object")
		return
	}

	if !noErrorClone.IsInteger() {
		t.Errorf("CloneNoError() clone value type = %s; want IntegerValue", noErrorClone.String())
		return
	}

	dest := new(NumericValueType)

	err = nvtInteger.CopyOut(dest)

	if err != nil {
		t.Errorf("CopyOut() returned unexpected error: %v", err)
		return
	}

	if !dest.IsInteger() {
		t.Errorf("CopyOut() destination value type = %s; want IntegerValue", dest.String())
		return
	}

	err = dest.CopyIn(nvtInteger)

	if err != nil {
		t.Errorf("CopyIn() returned unexpected error: %v", err)
		return
	}

	if !nvtInteger.IsInteger() {
		t.Errorf("CopyIn() failed to update host value type")
		return
	}

	err = nvtInteger.CopyIn(nil)

	if err == nil {
		t.Errorf("CopyIn(nil) returned nil error; want non-nil error")
		return
	}

	err = nvtInteger.CopyOut(nil)

	if err == nil {
		t.Errorf("CopyOut(nil) returned nil error; want non-nil error")
		return
	}

	var nilNumericValueType *NumericValueType

	noErrorCloneFromNil := nilNumericValueType.CloneNoError()

	if noErrorCloneFromNil == nil {
		t.Errorf("CloneNoError() on nil receiver returned nil object")
		return
	}

	if noErrorCloneFromNil.IsValidNoError() {
		t.Errorf("CloneNoError() on nil receiver produced a valid object; want invalid")
		return
	}

	cloneFromNil, err := nilNumericValueType.CloneOnError()

	if err == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil error; want non-nil error")
		return
	}

	if cloneFromNil == nil {
		t.Errorf("CloneOnError() on nil receiver returned nil object")
		return
	}

	return
}
