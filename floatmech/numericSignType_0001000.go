package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// NumericSignType encapsulates the enumerated sign state of a
// numeric value as Negative or Positive.  A zero numeric value
// is treated as having a Positive sign state.
//
// The object is guarded by an [orderedFloatMechMutex] so
// concurrent readers and writers never observe a partially-
// updated state.  The 'isValid' flag tracks whether the
// encapsulated sign state currently evaluates as valid.  The
// encapsulated sign state value is stored in the private member
// variable 'signState'.
type NumericSignType struct {
	mu        orderedFloatMechMutex
	isValid   bool
	signState NumericSignState
}

// NumericSignState is the enumerated sign state of a numeric
// value.  The zero value of this enumeration represents the
// invalid state.
type NumericSignState int

// InvalidNumericSignState, NegativeSign, PositiveSign
//
// Enumerated constants representing the possible sign states
// of a numeric value.  The invalid state is the zero value of
// this enumeration.
const (
	InvalidNumericSignState NumericSignState = iota
	NegativeSign
	PositiveSign
)

// NumericSignStateNames
//
// Maps numeric sign state constants to their string
// representations.  Index 0 represents the invalid state.
var NumericSignStateNames = [...]string{
	"InvalidNumericSign",
	"Negative",
	"Positive",
}

// String returns the string representation of the host
// NumericSignState enumerated sign state constant.
//
// The method safely indexes into the
// [NumericSignStateNames] array.  Out-of-range values return
// "InvalidNumericSign".  A nil pointer receiver is not
// applicable because this method has a value receiver.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host sign state
// constant, or "InvalidNumericSign" for out-of-range values.
func (nss NumericSignState) String() string {

	intState := int(nss)

	if intState < 0 || intState >= len(NumericSignStateNames) {
		return "InvalidNumericSign"
	}

	return NumericSignStateNames[nss]
}

// AreEqual reports whether the host [NumericSignType] object
// and the guest [NumericSignType] object hold the same sign
// state.
//
// If the host and guest parameters reference the same object
// instance, the method returns 'true' without acquiring any
// locks, preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// When the host and guest are distinct objects, this method
// acquires both mutexes through the private
// [numericSignTypeUtil070.lockPairNumericSignTypes] helper,
// which enforces a global lock order based on each mutex's
// unique lockID().  This prevents deadlock when two concurrent
// callers swap the host and guest roles between the same pair
// of objects.
//
// Two objects are judged equal only when both pass validation
// and both hold identical sign state values.
//
// # Input Parameters
//
// guestValue *NumericSignType
// The guest value whose sign state is compared to that of the
// host value for equality.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// areEqual bool
// Returns true if both objects are valid and hold equal sign
// state values; otherwise false.
//
// err error
// Returns nil on success.  Returns a non-nil error if the
// pointer receiver is nil or if the guest value is a nil
// pointer.
func (nst *NumericSignType) AreEqual(guestValue *NumericSignType) (areEqual bool, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"AreEqual()")

	areEqual = false

	err = nil

	if nst == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nst' is 'nil'")

		return areEqual, err
	}

	if guestValue == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"guestValue", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'guestValue' is a nil pointer")

		return areEqual, err
	}

	if nst == guestValue {

		areEqual = true

		return areEqual, err
	}

	lockFuncPtr := new(numericSignTypeUtil070)

	err = lockFuncPtr.lockPairNumericSignTypes(nst, guestValue)

	if err != nil {

		areEqual = false

		return areEqual, err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericSignTypes(nst, guestValue)

		err = errors.Join(err, unlockErr)

	}()

	if !nst.isValid {

		areEqual = false

		return areEqual, err
	}

	if !guestValue.isValid {

		areEqual = false

		return areEqual, err
	}

	if nst.signState == guestValue.signState {

		areEqual = true

		err = nil
	}

	return areEqual, err
}

// CloneNoError returns a newly created *NumericSignType object
// which is an exact clone of the host object.  This method
// differs from method CloneOnError() in that this method does
// not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  A NumericSignType object in an invalid state will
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
// *NumericSignType
// Pointer to a newly created NumericSignType object containing
// duplicate member variable values to those in the host object.
// If the pointer receiver is nil, or if the host object fails
// validation, an invalid object is returned in place of the
// clone.
func (nst *NumericSignType) CloneNoError() *NumericSignType {

	invalidNumericSignType := new(NumericSignType)

	err := new(numericSignTypeUtil040).
		setInvalidNumericSignType(invalidNumericSignType)

	if err != nil {
		return invalidNumericSignType
	}

	if nst == nil {
		return invalidNumericSignType
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	cloned := new(NumericSignType)

	err = new(numericSignTypeUtil060).cloneInto(nst, cloned)

	if err != nil {
		return invalidNumericSignType
	}

	return cloned
}

// CloneOnError returns a newly created *NumericSignType object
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
// *NumericSignType
// Pointer to a newly created NumericSignType object containing
// duplicate member variable values to those in the host object.
// On error, an invalid object is returned in place of the
// clone.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid, or
// if the deep copy operation fails.
func (nst *NumericSignType) CloneOnError() (*NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"CloneOnError()")

	invalidNumericSignType := new(NumericSignType)

	err := new(numericSignTypeUtil040).
		setInvalidNumericSignType(invalidNumericSignType)

	if err != nil {
		return invalidNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericSignTypeUtil040",
				"setInvalidNumericSignType()",
				"",
				"",
				err)
	}

	if nst == nil {
		return invalidNumericSignType,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nst", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	cloned := new(NumericSignType)

	err = new(numericSignTypeUtil060).cloneInto(nst, cloned)

	if err != nil {
		return invalidNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericSignTypeUtil060",
				"cloneInto()",
				"",
				"",
				err)
	}

	return cloned, nil
}

// CopyIn receives an incoming [NumericSignType] object
// (copySource) and copies that source object's member variable
// values into the corresponding member variables of the host,
// or receiving, [NumericSignType] object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [numericSignTypeUtil070.lockPairNumericSignTypes] helper,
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
// copySource *NumericSignType
// Member variable values from this NumericSignType object will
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
func (nst *NumericSignType) CopyIn(copySource *NumericSignType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"CopyIn()")

	if nst == nil {
		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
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

	if copySource == nst {
		// err = nil
		return err
	}

	lockFuncPtr := new(numericSignTypeUtil070)

	err2 := lockFuncPtr.lockPairNumericSignTypes(nst, copySource)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericSignTypeUtil070",
			"lockPairNumericSignTypes(nst, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericSignTypes(nst, copySource)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(numericSignTypeUtil060).cloneInto(copySource, nst)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut copies the host (source) [NumericSignType] object's
// member variable values into the corresponding member
// variables of the outgoing 'copyDestination' object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [numericSignTypeUtil070.lockPairNumericSignTypes] helper,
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
// copyDestination *NumericSignType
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
func (nst *NumericSignType) CopyOut(copyDestination *NumericSignType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"CopyOut()")

	if nst == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if copyDestination == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	if copyDestination == nst {
		return nil
	}

	lockFuncPtr := new(numericSignTypeUtil070)

	err2 := lockFuncPtr.lockPairNumericSignTypes(nst, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericSignTypeUtil070",
			"lockPairNumericSignTypes(nst, copyDestination)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairNumericSignTypes(
			nst, copyDestination)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(numericSignTypeUtil060).cloneInto(nst, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"numericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// GetSignState returns the host object's encapsulated
// enumerated sign state value, together with an error describing
// the outcome of the operation.
//
// If the host object is nil or invalid, the zero value
// [InvalidNumericSignState] is returned alongside a non-nil
// error.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// NumericSignState
// Returns the host object's encapsulated enumerated sign state
// value.  If the host object is nil or invalid, the zero value
// [InvalidNumericSignState] is returned.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nst *NumericSignType) GetSignState() (NumericSignState, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"GetSignState()")

	if nst == nil {
		return InvalidNumericSignState,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"nst", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	if !nst.isValid {
		return InvalidNumericSignState,
			errGenericCfg.GetErrorNativeToFunction(
				"nst.isValid == false", "", "", "",
				"'isValid' flag signals invalid NumericSignType object",
				"Error: NumericSignType object is judged 'invalid'.\n"+
					"Re-initialize this NumericSignType object.")
	}

	return new(numericSignTypeUtil050).getSignState(nst), nil
}

// IsNegative reports whether the host object's sign state
// equals NegativeSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is NegativeSign;
// otherwise 'false'.
func (nst *NumericSignType) IsNegative() bool {

	if nst == nil {
		return false
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	if !nst.isValid {
		return false
	}

	if new(numericSignTypeUtil050).getSignState(nst) == NegativeSign {
		return true
	}

	return false
}

// IsPositive reports whether the host object's sign state
// equals PositiveSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is PositiveSign;
// otherwise 'false'.
func (nst *NumericSignType) IsPositive() bool {

	if nst == nil {
		return false
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	if !nst.isValid {
		return false
	}

	if new(numericSignTypeUtil050).getSignState(nst) == PositiveSign {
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
func (nst *NumericSignType) IsValidNoError() bool {

	if nst == nil {
		return false
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	isValid, err := new(numericSignTypeUtil020).
		isValidOnErrorNumericSignType(nst)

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
func (nst *NumericSignType) IsValidOnError() (bool, error) {

	if nst == nil {
		errGenericCfg := new(ePref.ErrorGenericFactory).
			NewErrorGenericConfig(
				"numericSignType_0001000.go",
				"NumericSignType",
				"IsValidOnError()")

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	return new(numericSignTypeUtil020).
		isValidOnErrorNumericSignType(nst)
}

// NewNumericSignTypeFromState creates and returns a pointer to
// a newly allocated NumericSignType object whose sign state is
// initialized from the incoming enumerated
// [NumericSignState] constant, together with an error describing
// the outcome of the operation.
//
// If the incoming sign state constant is
// [InvalidNumericSignState], the returned object is placed in an
// invalid state.  Otherwise, the returned object is placed in a
// valid state with the incoming sign state value.
//
// # Input Parameters
//
// signState NumericSignState
// The enumerated sign state constant used to initialize the sign
// state of the returned NumericSignType object.
//
// # Return Parameters
//
// *NumericSignType
// Pointer to a newly allocated NumericSignType object
// initialized from the incoming sign state constant.  If the
// pointer receiver is nil, this return parameter is nil.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (nst *NumericSignType) NewNumericSignTypeFromState(
	signState NumericSignState) (*NumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0001000.go",
		"NumericSignType",
		"NewNumericSignTypeFromState()")

	if nst == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"nst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newNumericSignType, err := new(numericSignTypeUtil020).
		newNumericSignTypeFromState(signState)

	if err != nil {
		return newNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"numericSignTypeUtil020",
				"newNumericSignTypeFromState()",
				"",
				"",
				err)
	}

	return newNumericSignType, nil
}

// NewNumericSignType creates and returns a pointer to a newly
// allocated NumericSignType object whose member variables are
// initialized to a valid state with the sign state set to
// PositiveSign.
//
// The returned object is owned exclusively by the caller.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *NumericSignType
// Pointer to a newly allocated NumericSignType object in a
// valid state with the sign state set to PositiveSign.
func (nst *NumericSignType) NewNumericSignType() *NumericSignType {

	newNumericSignType := new(NumericSignType)

	err := new(numericSignTypeUtil030).
		setDefaultNumericSignType(newNumericSignType)

	if err != nil {
		return newNumericSignType
	}

	return newNumericSignType
}

// SetInvalidNumericSign sets the host object's sign state to
// InvalidNumericSignState.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nst *NumericSignType) SetInvalidNumericSign() {

	if nst == nil {
		return
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	new(numericSignTypeUtil050).setSignState(nst, InvalidNumericSignState)
}

// SetNegativeSign sets the host object's sign state to
// NegativeSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nst *NumericSignType) SetNegativeSign() {

	if nst == nil {
		return
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	new(numericSignTypeUtil050).setSignState(nst, NegativeSign)
}

// SetSignState stores the incoming enumerated sign state value
// on the host object and refreshes the host object's 'isValid'
// flag.
//
// If the incoming sign state constant is
// [InvalidNumericSignState], the host object is placed in an
// invalid state.  Otherwise, the host object is placed in a
// valid state with the incoming sign state value.
//
// This method is safe to call on a nil pointer receiver.  In that
// case, no action is taken and no error is returned.
//
// # Input Parameters
//
// signState NumericSignState
// The enumerated sign state value stored on the host object.
//
// # Return Parameters
//
// None.
func (nst *NumericSignType) SetSignState(signState NumericSignState) {

	if nst == nil {
		return
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	new(numericSignTypeUtil050).setSignState(nst, signState)
}

// SetPositiveSign sets the host object's sign state to
// PositiveSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nst *NumericSignType) SetPositiveSign() {

	if nst == nil {
		return
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	new(numericSignTypeUtil050).setSignState(nst, PositiveSign)
}

// String returns the string representation of the host
// NumericSignType sign state.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host sign state, or
// "InvalidNumericSign" if the host object is nil or invalid.
func (nst *NumericSignType) String() string {

	if nst == nil {
		return "InvalidNumericSign"
	}

	nst.mu.Lock()

	defer nst.mu.Unlock()

	if !nst.isValid {
		return "InvalidNumericSign"
	}

	foundSignState := new(numericSignTypeUtil050).getSignState(nst)

	intFoundState := int(foundSignState)

	if intFoundState < 1 ||
		intFoundState >= len(NumericSignStateNames) {

		return "InvalidNumericSign"
	}

	return NumericSignStateNames[foundSignState]
}
