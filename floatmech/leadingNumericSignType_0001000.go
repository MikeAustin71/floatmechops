package floatmech

import (
	"errors"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// LeadingNumericSignType encapsulates the leading sign state
// observed at the front of a numeric string, including negative
// signs, plus signs, implied plus signs and balanced
// parenthesis sign pairs.
//
// The object is guarded by an orderedFloatMechMutex so concurrent
// readers and writers never observe a partially-updated state.
// The 'isValid' flag tracks whether the encapsulated sign state
// currently evaluates as valid.  The encapsulated sign state
// value is stored in the private member variable 'signState'.
type LeadingNumericSignType struct {
	mu        orderedFloatMechMutex
	isValid   bool
	signState LeadingNumericSignState
}

// LeadingNumericSignState is the enumerated sign state of a
// numeric string's leading sign character.  The zero value of
// this enumeration represents the invalid state, represented by
// the constant [InvalidLeadingNumericSignState].
type LeadingNumericSignState int

// InvalidLeadingNumericSignState, LeadingMinusSign, LeadingPlusSign,
// ImpliedPlusSign, LeadingTrailingParenSigns
//
// Enumerated constants representing the possible leading sign
// states of a numeric string.  The invalid state is the zero
// value of this enumeration.
const (
	InvalidLeadingNumericSignState LeadingNumericSignState = iota
	LeadingMinusSign
	LeadingPlusSign
	ImpliedPlusSign // There is no sign present but a plus sign is implied
	LeadingTrailingParenSigns
)

// LeadingNumericSignStateNames maps [LeadingNumericSignState]
// sign state constants to their string representations.  Index 0
// represents the invalid state.  This variable is used by the
// String() methods for rendering sign state constants.
var LeadingNumericSignStateNames = [...]string{
	"InvalidLeadingSign",
	"LeadingMinus",
	"LeadingPlus",
	"ImpliedPlus",
	"LeadingTrailingParen",
}

// String returns the string representation of the host
// LeadingNumericSignState enumerated sign state constant.
//
// The method safely indexes into the
// [LeadingNumericSignStateNames] array.  Out-of-range values
// return "InvalidLeadingSign".  A nil pointer receiver is not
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
// constant, or "InvalidLeadingSign" for out-of-range values.
// This satisfies the [fmt.Stringer] interface so sign state
// constants can be printed directly.
func (lnss LeadingNumericSignState) String() string {

	intState := int(lnss)

	if intState < 0 || intState >= len(LeadingNumericSignStateNames) {
		return "InvalidLeadingSign"
	}

	return LeadingNumericSignStateNames[lnss]
}

// AreEqual reports whether the host [LeadingNumericSignType]
// object and the guest [LeadingNumericSignType] object hold the
// same sign state.
//
// If the host and guest parameters reference the same object
// instance, the method returns 'true' without acquiring any
// locks, preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// When the host and guest are distinct objects, this method
// acquires both mutexes through the private
// [leadingNumericSignTypeUtil070.lockPairLeadingNumericSignTypes]
// helper, which enforces a global lock order.  This prevents
// deadlock when two concurrent callers swap the host and guest
// roles between the same pair of objects.
//
// Two objects are judged equal only when both pass validation
// and both hold identical sign state values.
//
// # Input Parameters
//
// guestValue *LeadingNumericSignType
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
func (lnst *LeadingNumericSignType) AreEqual(guestValue *LeadingNumericSignType) (areEqual bool, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"AreEqual()")

	areEqual = false

	err = nil

	if lnst == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'lnst' is 'nil'")

		return areEqual, err
	}

	if guestValue == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"guestValue", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'guestValue' is a nil pointer")

		return areEqual, err
	}

	if lnst == guestValue {

		areEqual = true

		return areEqual, err
	}

	lockFuncPtr := new(leadingNumericSignTypeUtil070)

	err = lockFuncPtr.lockPairLeadingNumericSignTypes(lnst, guestValue)

	if err != nil {

		areEqual = false

		return areEqual, err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairLeadingNumericSignTypes(lnst, guestValue)

		err = errors.Join(err, unlockErr)

	}()

	if !lnst.isValid {

		areEqual = false

		return areEqual, err
	}

	if !guestValue.isValid {

		areEqual = false

		return areEqual, err
	}

	if lnst.signState == guestValue.signState {

		areEqual = true

		err = nil
	}

	return areEqual, err
}

// CloneNoError returns a newly created [LeadingNumericSignType]
// object which is an exact clone of the host object.  This
// method differs from method [LeadingNumericSignType.CloneOnError]
// in that this method does not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  A [LeadingNumericSignType] object in an invalid state
// will return 'false' when evaluated by methods
// [LeadingNumericSignType.IsValidNoError] and
// [LeadingNumericSignType.IsValidOnError].
//
// This method is safe to call on a nil pointer receiver.  In
// that case, an invalid clone is returned.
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
// *LeadingNumericSignType
// Pointer to a newly created [LeadingNumericSignType] object
// containing duplicate member variable values to those in the
// host object.  If the pointer receiver is nil, or if the
// host object fails validation, an invalid object is returned
// in place of the clone.
func (lnst *LeadingNumericSignType) CloneNoError() *LeadingNumericSignType {

	invalidLeadingNumericSignType := new(LeadingNumericSignType)

	err := new(leadingNumericSignTypeUtil040).
		setInvalidLeadingNumericSignType(invalidLeadingNumericSignType)

	if err != nil {
		return invalidLeadingNumericSignType
	}

	if lnst == nil {
		return invalidLeadingNumericSignType
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	cloned := new(LeadingNumericSignType)

	err = new(leadingNumericSignTypeUtil060).
		cloneInto(lnst, cloned)

	if err != nil {
		return invalidLeadingNumericSignType
	}

	return cloned
}

// CloneOnError returns a newly created [LeadingNumericSignType]
// object which is an exact clone of the host object, together
// with an error describing the outcome of the operation.
//
// The clone is created under the host's mutex so concurrent
// readers and writers of the host never observe a partially
// copied value.  The returned clone is a brand-new object
// owned exclusively by the caller and is not locked.
//
// This method differs from method
// [LeadingNumericSignType.CloneNoError] in that this method
// reports failures through the returned error value.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, an invalid clone plus a non-nil error is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *LeadingNumericSignType
// Pointer to a newly created LeadingNumericSignType object
// containing duplicate member variable values to those in the
// host object.  On error, an invalid object is returned in
// place of the clone.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid, or
// if the deep copy operation fails.
func (lnst *LeadingNumericSignType) CloneOnError() (*LeadingNumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"CloneOnError()")

	invalidLeadingNumericSignType := new(LeadingNumericSignType)

	err := new(leadingNumericSignTypeUtil040).
		setInvalidLeadingNumericSignType(invalidLeadingNumericSignType)

	if err != nil {
		return invalidLeadingNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"leadingNumericSignTypeUtil040",
				"setInvalidLeadingNumericSignType()",
				"",
				"",
				err)
	}

	if lnst == nil {
		return invalidLeadingNumericSignType,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"lnst", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	cloned := new(LeadingNumericSignType)

	err = new(leadingNumericSignTypeUtil060).
		cloneInto(lnst, cloned)

	if err != nil {
		return invalidLeadingNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"leadingNumericSignTypeUtil060",
				"cloneInto()",
				"",
				"",
				err)
	}

	return cloned, nil
}

// CopyIn receives an incoming [LeadingNumericSignType] object
// (copySource) and copies that source object's member variable
// values into the corresponding member variables of the host, or
// receiving, [LeadingNumericSignType] object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [leadingNumericSignTypeUtil070.lockPairLeadingNumericSignTypes]
// helper, which enforces a global lock order, so concurrent
// cross-copying between any pair of objects can never deadlock.
//
// The method acquires the host mutex for the duration of the
// copy and also locks the source object's mutex while reading
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// source object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copySource *LeadingNumericSignType
// Member variable values from this [LeadingNumericSignType]
// object will be copied into the corresponding member
// variables of the host, or receiving, object.  This
// parameter must be a non-nil pointer to a valid object.
//
// # Return Parameters
//
// err error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer, or
// if the source object fails validation.
func (lnst *LeadingNumericSignType) CopyIn(copySource *LeadingNumericSignType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"CopyIn()")

	if lnst == nil {
		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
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

	if copySource == lnst {
		return err
	}

	lockFuncPtr := new(leadingNumericSignTypeUtil070)

	err2 := lockFuncPtr.lockPairLeadingNumericSignTypes(lnst, copySource)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil070",
			"lockPairLeadingNumericSignTypes(lnst, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairLeadingNumericSignTypes(lnst, copySource)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(leadingNumericSignTypeUtil060).
		cloneInto(copySource, lnst)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut copies the host (source) [LeadingNumericSignType]
// object's member variable values into the corresponding member
// variables of the outgoing 'copyDestination' object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [leadingNumericSignTypeUtil070.lockPairLeadingNumericSignTypes]
// helper, which enforces a global lock order, so concurrent
// cross-copying between any pair of objects can never deadlock.
//
// The method locks the host mutex for the duration of the copy
// and also locks the destination object's mutex while writing
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// host object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copyDestination *LeadingNumericSignType
// Member variable values from the host (source) object will be
// copied into corresponding member variables of this
// [LeadingNumericSignType] object.  This parameter must be a
// non-nil pointer.
//
// # Return Parameters
//
// err error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// or if the host object fails validation.
func (lnst *LeadingNumericSignType) CopyOut(copyDestination *LeadingNumericSignType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"CopyOut()")

	if lnst == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if copyDestination == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	if copyDestination == lnst {
		return nil
	}

	lockFuncPtr := new(leadingNumericSignTypeUtil070)

	err2 := lockFuncPtr.lockPairLeadingNumericSignTypes(lnst, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil070",
			"lockPairLeadingNumericSignTypes(lnst, copyDestination)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairLeadingNumericSignTypes(
			lnst, copyDestination)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(leadingNumericSignTypeUtil060).
		cloneInto(lnst, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// GetSignState returns the host [LeadingNumericSignType]
// object's encapsulated enumerated sign state value, together
// with an error describing the outcome of the operation.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, the zero value
// [InvalidLeadingNumericSignState] plus a non-nil error is
// returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// LeadingNumericSignState
// Returns the host object's encapsulated enumerated sign state
// value.  If the host object is nil or invalid, the zero value
// [InvalidLeadingNumericSignState] is returned.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (lnst *LeadingNumericSignType) GetSignState() (LeadingNumericSignState, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"GetSignState()")

	if lnst == nil {
		return InvalidLeadingNumericSignState,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"lnst", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return InvalidLeadingNumericSignState,
			errGenericCfg.GetErrorNativeToFunction(
				"lnst.isValid == false", "", "", "",
				"'isValid' flag signals invalid LeadingNumericSignType object",
				"Error: LeadingNumericSignType object is judged 'invalid'.\n"+
					"Re-initialize this LeadingNumericSignType object.")
	}

	return new(leadingNumericSignTypeUtil050).getSignState(lnst), nil
}

// IsImpliedPlusSign reports whether the host
// [LeadingNumericSignType] object's sign state equals
// [ImpliedPlusSign].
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
// Returns 'true' if the host sign state is
// [ImpliedPlusSign]; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsImpliedPlusSign() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if new(leadingNumericSignTypeUtil050).getSignState(lnst) == ImpliedPlusSign {
		return true
	}

	return false
}

// IsLeadingMinus reports whether the host
// [LeadingNumericSignType] object's sign state equals
// [LeadingMinusSign].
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
// Returns 'true' if the host sign state is
// [LeadingMinusSign]; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingMinus() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if new(leadingNumericSignTypeUtil050).getSignState(lnst) == LeadingMinusSign {
		return true
	}

	return false
}

// IsLeadingPlus reports whether the host
// [LeadingNumericSignType] object's sign state equals
// [LeadingPlusSign].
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
// Returns 'true' if the host sign state is
// [LeadingPlusSign]; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingPlus() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if new(leadingNumericSignTypeUtil050).getSignState(lnst) == LeadingPlusSign {
		return true
	}

	return false
}

// IsLeadingTrailingParen reports whether the host
// [LeadingNumericSignType] object's sign state equals
// [LeadingTrailingParenSigns].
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
// Returns 'true' if the host sign state is
// [LeadingTrailingParenSigns]; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingTrailingParen() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if new(leadingNumericSignTypeUtil050).getSignState(lnst) == LeadingTrailingParenSigns {
		return true
	}

	return false
}

// IsValidNoError reports whether the host
// [LeadingNumericSignType] object is currently in a valid state.
// This method never returns an error; every failure condition
// is reported as a boolean value of 'false'.
//
// The host object is judged 'valid' when the 'isValid' flag is
// set to 'true'.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, a boolean value of 'false' is returned.
//
// This method differs from method
// [LeadingNumericSignType.IsValidOnError] in that this method
// does not return an error.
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
func (lnst *LeadingNumericSignType) IsValidNoError() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	isValid, err := new(leadingNumericSignTypeUtil020).
		isValidOnErrorLeadingNumericSignType(lnst)

	if err != nil || !isValid {
		return false
	}

	return true
}

// IsValidOnError reports whether the host
// [LeadingNumericSignType] object is currently in a valid state.
// This method differs from method
// [LeadingNumericSignType.IsValidNoError] in that this method
// returns a boolean value of 'false' plus an error identifying
// the defect which triggered the invalid status.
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
func (lnst *LeadingNumericSignType) IsValidOnError() (bool, error) {

	if lnst == nil {
		errGenericCfg := new(ePref.ErrorGenericFactory).
			NewErrorGenericConfig(
				"leadingNumericSignType_0001000.go",
				"LeadingNumericSignType",
				"IsValidOnError()")

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	return new(leadingNumericSignTypeUtil020).
		isValidOnErrorLeadingNumericSignType(lnst)
}

// NewLeadingNumericSignTypeFromState creates and returns a
// pointer to a newly allocated [LeadingNumericSignType] object
// whose sign state is initialized from the incoming enumerated
// [LeadingNumericSignState] constant, together with an error
// describing the outcome of the operation.
//
// If the incoming sign state constant is
// [InvalidLeadingNumericSignState], the returned object is
// placed in an invalid state.  Otherwise, the returned object
// is placed in a valid state with the incoming sign state
// value.
//
// This method differs from method
// [LeadingNumericSignType.NewLeadingNumericSignType] in that
// this method allows the caller to choose the initial sign
// state.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, a nil object plus a non-nil error is returned.
//
// # Input Parameters
//
// signState LeadingNumericSignState
// The enumerated sign state constant used to initialize the sign
// state of the returned [LeadingNumericSignType] object.
//
// # Return Parameters
//
// *LeadingNumericSignType
// Pointer to a newly allocated [LeadingNumericSignType] object
// initialized from the incoming sign state constant.  If the
// pointer receiver is nil, this return parameter is nil.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (lnst *LeadingNumericSignType) NewLeadingNumericSignTypeFromState(
	signState LeadingNumericSignState) (*LeadingNumericSignType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"NewLeadingNumericSignTypeFromState()")

	if lnst == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newLeadingNumericSignType, err := new(leadingNumericSignTypeUtil020).
		newLeadingNumericSignTypeFromState(signState)

	if err != nil {
		return newLeadingNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"leadingNumericSignTypeUtil020",
				"newLeadingNumericSignTypeFromState()",
				"",
				"",
				err)
	}

	return newLeadingNumericSignType, nil
}

// NewLeadingNumericSignType creates and returns a pointer to a
// newly allocated [LeadingNumericSignType] object whose member
// variables are initialized to a valid state with the sign state
// set to [LeadingMinusSign].
//
// The returned object is owned exclusively by the caller.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, an invalid object is returned.
//
// This method differs from method
// [LeadingNumericSignType.NewLeadingNumericSignTypeFromState]
// in that this method always initializes the sign state to
// [LeadingMinusSign].
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *LeadingNumericSignType
// Pointer to a newly allocated [LeadingNumericSignType] object
// in a valid state with the sign state set to
// [LeadingMinusSign].
func (lnst *LeadingNumericSignType) NewLeadingNumericSignType() *LeadingNumericSignType {

	newLeadingNumericSignType := new(LeadingNumericSignType)

	err := new(leadingNumericSignTypeUtil030).
		setDefaultLeadingNumericSignType(newLeadingNumericSignType)

	if err != nil {
		return newLeadingNumericSignType
	}

	return newLeadingNumericSignType
}

// SetImpliedPlusSign sets the host [LeadingNumericSignType]
// object's sign state to [ImpliedPlusSign].
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetImpliedPlusSign() {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, ImpliedPlusSign)
}

// SetInvalidLeadingSign sets the host [LeadingNumericSignType]
// object's sign state to [InvalidLeadingNumericSignState], which
// also clears the host object's 'isValid' flag.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetInvalidLeadingSign() {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, InvalidLeadingNumericSignState)
}

// SetLeadingMinusSign sets the host [LeadingNumericSignType]
// object's sign state to [LeadingMinusSign].
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetLeadingMinusSign() {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, LeadingMinusSign)
}

// SetLeadingPlusSign sets the host [LeadingNumericSignType]
// object's sign state to [LeadingPlusSign].
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetLeadingPlusSign() {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, LeadingPlusSign)
}

// SetLeadingTrailingParenSigns sets the host
// [LeadingNumericSignType] object's sign state to
// [LeadingTrailingParenSigns].
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetLeadingTrailingParenSigns() {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, LeadingTrailingParenSigns)
}

// SetSignState stores the incoming enumerated sign state value
// on the host [LeadingNumericSignType] object and refreshes the
// host object's 'isValid' flag.
//
// If the incoming sign state constant is
// [InvalidLeadingNumericSignState], the host object is placed
// in an invalid state.  Otherwise, the host object is placed in
// a valid state with the incoming sign state value.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken and no error is returned.
//
// This method is the general-purpose counterpart to the
// dedicated setter methods, such as
// [LeadingNumericSignType.SetLeadingPlusSign].
//
// # Input Parameters
//
// signState LeadingNumericSignState
// The enumerated sign state value stored on the host object.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) SetSignState(signState LeadingNumericSignState) {

	if lnst == nil {
		return
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	new(leadingNumericSignTypeUtil050).setSignState(lnst, signState)
}

// String returns the string representation of the host
// [LeadingNumericSignType] sign state.
//
// This method satisfies the [fmt.Stringer] interface so
// [LeadingNumericSignType] objects can be printed directly.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, the string "InvalidLeadingSign" is returned.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host sign state, or
// "InvalidLeadingSign" if the host object is nil or invalid.
func (lnst *LeadingNumericSignType) String() string {

	if lnst == nil {
		return "InvalidLeadingSign"
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return "InvalidLeadingSign"
	}

	foundSignState := new(leadingNumericSignTypeUtil050).getSignState(lnst)

	intFoundState := int(foundSignState)

	if intFoundState < 1 ||
		intFoundState >= len(LeadingNumericSignStateNames) {

		return "InvalidLeadingSign"
	}

	return LeadingNumericSignStateNames[foundSignState]
}
