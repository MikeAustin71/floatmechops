package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumericValueType encapsulates the enumerated value type as a
// numeric value of Integer, Floating Point, Fraction Part or
// Scientific Notation.
//
// The object is guarded by an [orderedFloatMechMutex] so
// concurrent readers and writers never observe a partially-updated
// state.  The 'isValid' flag tracks whether the encapsulated value
// type currently evaluates as valid.  The encapsulated value type
// is stored in the private member variable 'valueType'.
type NumericValueType struct {
	mu        orderedFloatMechMutex
	isValid   bool
	valueType NumericValueTypeState
}

// NumericValueTypeState is the enumerated value type as a numeric
// value.  The zero value of this enumeration represents the invalid
// state.
type NumericValueTypeState int

// InvalidNumericValueTypeState, IntegerValueState,
// FloatingPointValueState, FractionPartValueState,
// ScientificNotationValueState
//
// Enumerated constants representing the possible value types of
// a numeric value.  The invalid state is the zero value of this
// enumeration.
const (
	InvalidNumericValueTypeState NumericValueTypeState = iota
	IntegerValueState
	FloatingPointValueState
	FractionPartValueState
	ScientificNotationValueState
)

// NumericValueTypeStateNames
//
// Maps numeric value type constants to their string
// representations.  Index 0 represents the invalid state.
var NumericValueTypeStateNames = [...]string{
	"InvalidNumericValueType",
	"IntegerValue",
	"FloatingPointValue",
	"FractionPartValue",
	"ScientificNotationValue",
}

// String returns the string representation of the host
// NumericValueTypeState enumerated value type constant.
//
// The method safely indexes into the
// [NumericValueTypeStateNames] array.  Out-of-range values return
// "InvalidNumericValueType".  A nil pointer receiver is not
// applicable because this method has a value receiver.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host value type
// constant, or "InvalidNumericValueType" for out-of-range values.
func (nvts NumericValueTypeState) String() string {

	intState := int(nvts)

	if intState < 0 || intState >= len(NumericValueTypeStateNames) {
		return "InvalidNumericValueType"
	}

	return NumericValueTypeStateNames[nvts]
}

// AreEqual reports whether the host [NumericValueType] object and
// the guest [NumericValueType] object hold the same value type.
//
// If the host and guest parameters reference the same object
// instance, the method returns 'true' without acquiring any
// locks, preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// When the host and guest are distinct objects, this method
// acquires both mutexes through the private
// [numericValueTypeUtil070.lockPairNumericValueTypes] helper,
// which enforces a global lock order based on each mutex's
// unique lockID().  This prevents deadlock when two concurrent
// callers swap the host and guest roles between the same pair
// of objects.
//
// Two objects are judged equal only when both pass validation
// and both hold identical value type values.
//
// # Input Parameters
//
// guestValue *NumericValueType
// The guest value whose value type is compared to that of the
// host value for equality.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// areEqual bool
// Returns true if both objects are valid and hold equal value
// type values; otherwise false.
//
// err error
// Returns nil on success.  Returns a non-nil error if the
// pointer receiver is nil or if the guest value is a nil
// pointer.
func (nvt *NumericValueType) AreEqual(guestValue *NumericValueType) (areEqual bool, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"AreEqual()")

	areEqual = false

	err = nil

	if nvt == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nvt' is 'nil'")

		return areEqual, err
	}

	if guestValue == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"guestValue", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'guestValue' is a nil pointer")

		return areEqual, err
	}

	if nvt == guestValue {

		areEqual = true

		return areEqual, err
	}

	lockFuncPtr := new(numericValueTypeUtil070)

	err = lockFuncPtr.lockPairNumericValueTypes(nvt, guestValue)

	if err != nil {

		areEqual = false

		return areEqual, err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericValueTypes(nvt, guestValue)

		err = errors.Join(err, unlockErr)

	}()

	if !nvt.isValid {

		areEqual = false

		return areEqual, err
	}

	if !guestValue.isValid {

		areEqual = false

		return areEqual, err
	}

	if nvt.valueType == guestValue.valueType {

		areEqual = true

		err = nil
	}

	return areEqual, err
}

// CloneNoError returns a newly created *NumericValueType object
// which is an exact clone of the host object.  This method
// differs from method CloneOnError() in that this method does
// not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  A NumericValueType object in an invalid state will
// return 'false' when evaluated by methods IsValidNoError()
// and IsValidOnError().
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value.  The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericValueType
// Pointer to a newly created NumericValueType object containing
// duplicate member variable values to those in the host object.
// If the pointer receiver is nil, or if the host object fails
// validation, an invalid object is returned in place of the
// clone.
func (nvt *NumericValueType) CloneNoError() *NumericValueType {

	invalidNumericValueType := new(NumericValueType)

	err := new(numericValueTypeUtil040).
		setInvalidNumericValueType(invalidNumericValueType)

	if err != nil {
		return invalidNumericValueType
	}

	if nvt == nil {
		return invalidNumericValueType
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	cloned := new(NumericValueType)

	err = new(numericValueTypeUtil060).cloneInto(nvt, cloned)

	if err != nil {
		return invalidNumericValueType
	}

	return cloned
}

// CloneOnError returns a newly created *NumericValueType object
// which is an exact clone of the host object, together with an
// error describing the outcome of the operation.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value.  The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// Unlike CloneNoError(), this method reports failures through
// the returned error value.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericValueType
// Pointer to a newly created NumericValueType object containing
// duplicate member variable values to those in the host object.
// On error, an invalid object is returned in place of the
// clone.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid, or
// if the deep copy operation fails.
func (nvt *NumericValueType) CloneOnError() (*NumericValueType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"CloneOnError()")

	invalidNumericValueType := new(NumericValueType)

	err := new(numericValueTypeUtil040).
		setInvalidNumericValueType(invalidNumericValueType)

	if err != nil {
		return invalidNumericValueType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericValueTypeUtil040",
				"setInvalidNumericValueType()",
				"",
				"",
				err)
	}

	if nvt == nil {
		return invalidNumericValueType,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nvt", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	cloned := new(NumericValueType)

	err = new(numericValueTypeUtil060).cloneInto(nvt, cloned)

	if err != nil {
		return invalidNumericValueType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericValueTypeUtil060",
				"cloneInto()",
				"",
				"",
				err)
	}

	return cloned, nil
}

// CopyIn receives an incoming [NumericValueType] object
// (copySource) and copies that source object's member variable
// values into the corresponding member variables of the host,
// or receiving, [NumericValueType] object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [numericValueTypeUtil070.lockPairNumericValueTypes] helper,
// which enforces a global lock order based on each mutex's
// unique lockID(), so concurrent cross-copying between any pair
// of objects can never deadlock.
//
// The method acquires the host mutex for the duration of the
// copy and also locks the source object's mutex while reading
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// source object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copySource *NumericValueType
// Member variable values from this NumericValueType object will
// be copied into the corresponding member variables of the
// host, or receiving, object.  This parameter must be a non-nil
// pointer to a valid object.
//
// # Return Parameters
//
// err error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer, or
// if the source object fails validation.
func (nvt *NumericValueType) CopyIn(copySource *NumericValueType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"CopyIn()")

	if nvt == nil {
		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")

		return err
	}

	if copySource == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copySource' is a nil pointer")

		return err
	}

	if copySource == nvt {
		return err
	}

	lockFuncPtr := new(numericValueTypeUtil070)

	err2 := lockFuncPtr.lockPairNumericValueTypes(nvt, copySource)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericValueTypeUtil070",
			"lockPairNumericValueTypes(nvt, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericValueTypes(nvt, copySource)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(numericValueTypeUtil060).cloneInto(copySource, nvt)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericValueTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut copies the host (source) [NumericValueType] object's
// member variable values into the corresponding member
// variables of the outgoing 'copyDestination' object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [numericValueTypeUtil070.lockPairNumericValueTypes] helper,
// which enforces a global lock order based on each mutex's
// unique lockID(), so concurrent cross-copying between any pair
// of objects can never deadlock.
//
// The method locks the host mutex for the duration of the copy
// and also locks the destination object's mutex while writing
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// host object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copyDestination *NumericValueType
// Member variable values from the host (source) object will be
// copied into corresponding member variables of this
// copyDestination object.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// err error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// or if the host object fails validation.
func (nvt *NumericValueType) CopyOut(copyDestination *NumericValueType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"CopyOut()")

	if nvt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if copyDestination == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	if copyDestination == nvt {
		return nil
	}

	lockFuncPtr := new(numericValueTypeUtil070)

	err2 := lockFuncPtr.lockPairNumericValueTypes(nvt, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericValueTypeUtil070",
			"lockPairNumericValueTypes(nvt, copyDestination)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericValueTypes(
			nvt, copyDestination)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(numericValueTypeUtil060).cloneInto(nvt, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericValueTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// GetValueType returns the host object's encapsulated
// enumerated value type value, together with an error describing
// the outcome of the operation.
//
// If the host object is nil or invalid, the zero value
// [InvalidNumericValueTypeState] is returned alongside a non-nil
// error.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// NumericValueTypeState
// Returns the host object's encapsulated enumerated value type
// value.  If the host object is nil or invalid, the zero value
// [InvalidNumericValueTypeState] is returned.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nvt *NumericValueType) GetValueType() (NumericValueTypeState, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"GetValueType()")

	if nvt == nil {
		return InvalidNumericValueTypeState,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nvt", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return InvalidNumericValueTypeState,
			errGenericCfg.GetErrorNativeToFunction(
				"nvt.isValid == false", "", "", "",
				"'isValid' flag signals invalid NumericValueType object",
				"Error: NumericValueType object is judged 'invalid'.\n"+
					"Re-initialize this NumericValueType object.")
	}

	return new(numericValueTypeUtil050).getValueType(nvt), nil
}

// IsFloatingPoint reports whether the host object's value type
// equals FloatingPointValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host value type is
// FloatingPointValueState; otherwise 'false'.
func (nvt *NumericValueType) IsFloatingPoint() bool {

	if nvt == nil {
		return false
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return false
	}

	if new(numericValueTypeUtil050).getValueType(nvt) == FloatingPointValueState {
		return true
	}

	return false
}

// IsFractionPart reports whether the host object's value type
// equals FractionPartValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host value type is
// FractionPartValueState; otherwise 'false'.
func (nvt *NumericValueType) IsFractionPart() bool {

	if nvt == nil {
		return false
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return false
	}

	if new(numericValueTypeUtil050).getValueType(nvt) == FractionPartValueState {
		return true
	}

	return false
}

// IsInteger reports whether the host object's value type equals
// IntegerValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host value type is IntegerValueState;
// otherwise 'false'.
func (nvt *NumericValueType) IsInteger() bool {

	if nvt == nil {
		return false
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return false
	}

	if new(numericValueTypeUtil050).getValueType(nvt) == IntegerValueState {
		return true
	}

	return false
}

// IsScientificNotation reports whether the host object's value
// type equals ScientificNotationValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host value type is
// ScientificNotationValueState; otherwise 'false'.
func (nvt *NumericValueType) IsScientificNotation() bool {

	if nvt == nil {
		return false
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return false
	}

	if new(numericValueTypeUtil050).getValueType(nvt) == ScientificNotationValueState {
		return true
	}

	return false
}

// IsValidNoError reports whether the host object is currently in
// a valid state.  This method never returns an error; every
// failure condition is reported as a boolean value of 'false'.
//
// The host object is judged 'valid' when the 'isValid' flag is
// set to 'true'.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, a boolean value of 'false' is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object passes validation;
// otherwise 'false'.
func (nvt *NumericValueType) IsValidNoError() bool {

	if nvt == nil {
		return false
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	isValid, err := new(numericValueTypeUtil020).
		isValidOnErrorNumericValueType(nvt)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host object is currently in
// a valid state.  This method differs from method
// IsValidNoError() in that this method returns a boolean value
// of 'false' plus an error identifying the defect which
// triggered the invalid status.
//
// The host object is judged 'valid' when the 'isValid' flag is
// set to 'true'.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, a boolean value of 'false' plus a non-nil error
// is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object passes validation;
// otherwise 'false'.
//
// error
// If the host object evaluates as 'invalid', this return
// parameter contains an error message identifying the
// underlying defect.  Otherwise, this return parameter is set
// to 'nil'.
func (nvt *NumericValueType) IsValidOnError() (bool, error) {

	if nvt == nil {
		errGenericCfg := new(ePref.ErrorGenericFactory).
			NewErrorGenericConfig(
				"numericValueType_0001000.go",
				"NumericValueType",
				"IsValidOnError()")

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	return new(numericValueTypeUtil020).
		isValidOnErrorNumericValueType(nvt)
}

// NewNumericValueType creates and returns a pointer to a newly
// allocated NumericValueType object whose member variables are
// initialized to a valid state with the value type set to
// InvalidNumericValueTypeState.
//
// The returned object is owned exclusively by the caller.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericValueType
// Pointer to a newly allocated NumericValueType object.
func (nvt *NumericValueType) NewNumericValueType() *NumericValueType {

	newNumericValueType := new(NumericValueType)

	err := new(numericValueTypeUtil030).
		setDefaultNumericValueType(newNumericValueType)

	if err != nil {
		return newNumericValueType
	}

	return newNumericValueType
}

// NewNumericValueTypeFromState creates and returns a pointer to
// a newly allocated NumericValueType object whose value type is
// initialized from the incoming enumerated
// [NumericValueTypeState] constant, together with an error
// describing the outcome of the operation.
//
// If the incoming value type constant is
// [InvalidNumericValueTypeState], the returned object is placed
// in an invalid state.  Otherwise, the returned object is placed
// in a valid state with the incoming value type value.
//
// # Input Parameters
//
// valueType NumericValueTypeState
// The enumerated value type constant used to initialize the value
// type of the returned NumericValueType object.
//
// # Return Parameters
//
// *NumericValueType
// Pointer to a newly allocated NumericValueType object
// initialized from the incoming value type constant.  If the
// pointer receiver is nil, this return parameter is nil.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (nvt *NumericValueType) NewNumericValueTypeFromState(
	valueType NumericValueTypeState) (*NumericValueType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericValueType_0001000.go",
		"NumericValueType",
		"NewNumericValueTypeFromState()")

	if nvt == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"nvt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newNumericValueType, err := new(numericValueTypeUtil020).
		newNumericValueTypeFromState(valueType)

	if err != nil {
		return newNumericValueType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericValueTypeUtil020",
				"newNumericValueTypeFromState()",
				"",
				"",
				err)
	}

	return newNumericValueType, nil
}

// SetFractionPart sets the host object's value type to
// FractionPartValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetFractionPart() {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, FractionPartValueState)
}

// SetFloatingPoint sets the host object's value type to
// FloatingPointValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetFloatingPoint() {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, FloatingPointValueState)
}

// SetInteger sets the host object's value type to
// IntegerValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetInteger() {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, IntegerValueState)
}

// SetInvalidNumericValueType sets the host object's value type
// to InvalidNumericValueTypeState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetInvalidNumericValueType() {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, InvalidNumericValueTypeState)
}

// SetScientificNotation sets the host object's value type to
// ScientificNotationValueState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetScientificNotation() {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, ScientificNotationValueState)
}

// SetValueType stores the incoming enumerated value type value on
// the host object and refreshes the host object's 'isValid' flag.
//
// If the incoming value type constant is
// [InvalidNumericValueTypeState], the host object is placed in an
// invalid state.  Otherwise, the host object is placed in a valid
// state with the incoming value type value.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, no action is taken and no error is returned.
//
// # Input Parameters
//
// valueType NumericValueTypeState
// The enumerated value type value stored on the host object.
//
// # Return Parameters
//
// None.
func (nvt *NumericValueType) SetValueType(valueType NumericValueTypeState) {

	if nvt == nil {
		return
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	new(numericValueTypeUtil050).setValueType(nvt, valueType)
}

// String returns the string representation of the host
// NumericValueType value type.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host value type, or
// "InvalidNumericValueType" if the host object is nil or invalid.
func (nvt *NumericValueType) String() string {

	if nvt == nil {
		return "InvalidNumericValueType"
	}

	nvt.mu.Lock()

	defer nvt.mu.Unlock()

	if !nvt.isValid {
		return "InvalidNumericValueType"
	}

	foundValueType := new(numericValueTypeUtil050).getValueType(nvt)

	intFoundState := int(foundValueType)

	if intFoundState < 1 ||
		intFoundState >= len(NumericValueTypeStateNames) {

		return "InvalidNumericValueType"
	}

	return NumericValueTypeStateNames[foundValueType]
}
