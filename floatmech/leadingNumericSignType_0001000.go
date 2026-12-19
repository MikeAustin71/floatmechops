package floatmech

import (
	"sync"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// LeadingNumericSignType encapsulates the leading sign state
// observed at the front of a numeric string, including negative
// signs, plus signs, implied plus signs and balanced
// parenthesis sign pairs.
//
// The object is guarded by a sync.Mutex so concurrent readers
// and writers never observe a partially-updated state.  The
// 'isValid' flag tracks whether the encapsulated sign state
// currently evaluates as valid.  The encapsulated sign state
// value is stored in the private member variable 'signState'.
type LeadingNumericSignType struct {
	mu        sync.Mutex
	isValid   bool
	signState LeadingNumericSignState
}

// LeadingNumericSignState is the enumerated sign state of a
// numeric string's leading sign character.  The zero value of
// this enumeration represents the invalid state.
type LeadingNumericSignState int

// InvalidLeadingSign, LeadingMinusSign, LeadingPlusSign,
// ImpliedPlusSign, LeadingTrailingParenSigns
//
// Enumerated constants representing the possible leading sign
// states of a numeric string.  The invalid state is the zero
// value of this enumeration.
const (
	InvalidLeadingSign LeadingNumericSignState = iota
	LeadingMinusSign
	LeadingPlusSign
	ImpliedPlusSign // There is no sign present but a plus sign is implied
	LeadingTrailingParenSigns
)

// LeadingNumericSignStateNames
//
// Maps leading numeric sign state constants to their string
// representations.  Index 0 represents the invalid state.
var LeadingNumericSignStateNames = [...]string{
	"InvalidLeadingSign",
	"LeadingMinus",
	"LeadingPlus",
	"ImpliedPlus",
	"LeadingTrailingParen",
}

// CloneNoError returns a newly created *LeadingNumericSignType
// object which is an exact clone of the host object.  This
// method differs from method CloneOnError() in that this method
// does not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  A LeadingNumericSignType object in an invalid state
// will return 'false' when evaluated by methods
// IsValidNoError() and IsValidOnError().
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
// Pointer to a newly created LeadingNumericSignType object
// containing duplicate member variable values to those in the
// host object.  If the pointer receiver is nil, or if the
// host object fails validation, an invalid object is returned
// in place of the clone.
func (lnst *LeadingNumericSignType) CloneNoError() *LeadingNumericSignType {

	invalidLeadingNumericSignType := new(LeadingNumericSignType)

	err := new(leadingNumericSignTypeUtil080).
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

// CloneOnError returns a newly created *LeadingNumericSignType
// object which is an exact clone of the host object, together
// with an error describing the outcome of the operation.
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

	err := new(leadingNumericSignTypeUtil080).
		setInvalidLeadingNumericSignType(invalidLeadingNumericSignType)

	if err != nil {
		return invalidLeadingNumericSignType,
			errGenericCfg.GetErrorFromFunctionCall(
				"leadingNumericSignTypeUtil080",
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

// CopyIn receives an incoming 'LeadingNumericSignType' object
// (copySource) and copies that source object's member variable
// values into the corresponding member variables of the host, or
// receiving, 'LeadingNumericSignType' object.
//
// The method acquires the host mutex for the duration of the
// copy and also locks the source object's mutex while reading
// its member values, so concurrent readers and writers of either
// object never observe a partially-copied state.  The source
// object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copySource *LeadingNumericSignType
// Member variable values from this LeadingNumericSignType
// object will be copied into the corresponding member
// variables of the host, or receiving, object.  This
// parameter must be a non-nil pointer to a valid object.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer, or
// if the source object fails validation.
func (lnst *LeadingNumericSignType) CopyIn(copySource *LeadingNumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"leadingNumericSignType_0001000.go",
		"LeadingNumericSignType",
		"CopyIn()")

	if lnst == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lnst", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if copySource == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copySource' is a nil pointer")
	}

	copySource.mu.Lock()

	defer copySource.mu.Unlock()

	err := new(leadingNumericSignTypeUtil060).
		cloneInto(copySource, lnst)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err)
	}

	return nil
}

// CopyOut copies the host (source) LeadingNumericSignType
// object's member variable values into the corresponding member
// variables of the outgoing 'copyDestination' object.
//
// The method locks the host mutex for the duration of the copy
// and also locks the destination object's mutex while writing
// its member values, so concurrent readers and writers of either
// object never observe a partially-copied state.  The host
// object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copyDestination *LeadingNumericSignType
// Member variable values from the host (source) object will be
// copied into corresponding member variables of this
// copyDestination object.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is a nil pointer,
// or if the host object fails validation.
func (lnst *LeadingNumericSignType) CopyOut(copyDestination *LeadingNumericSignType) error {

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

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if copyDestination == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	copyDestination.mu.Lock()

	defer copyDestination.mu.Unlock()

	err := new(leadingNumericSignTypeUtil060).
		cloneInto(lnst, copyDestination)

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"leadingNumericSignTypeUtil060",
			"cloneInto()",
			"",
			"",
			err)
	}

	return nil
}

// NewLeadingNumericSignType creates and returns a pointer to a
// newly allocated LeadingNumericSignType object whose member
// variables are initialized to a valid state with the sign state
// set to LeadingMinusSign.
//
// The returned object is owned exclusively by the caller.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *LeadingNumericSignType
// Pointer to a newly allocated LeadingNumericSignType object in
// a valid state with the sign state set to LeadingMinusSign.
func (lnst *LeadingNumericSignType) NewLeadingNumericSignType() *LeadingNumericSignType {

	newLeadingNumericSignType := new(LeadingNumericSignType)

	err := new(leadingNumericSignTypeUtil070).
		setDefaultLeadingNumericSignType(newLeadingNumericSignType)

	if err != nil {
		return newLeadingNumericSignType
	}

	return newLeadingNumericSignType
}

// String
//
// Returns the string representation of the host
// LeadingNumericSignType sign state.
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

	if int(lnst.getSignState()) < 1 ||
		int(lnst.getSignState()) >= len(LeadingNumericSignStateNames) {

		return "InvalidLeadingSign"
	}

	return LeadingNumericSignStateNames[lnst.getSignState()]
}

// IsLeadingMinus reports whether the host object's sign state
// equals LeadingMinusSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is LeadingMinusSign;
// otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingMinus() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if lnst.getSignState() == LeadingMinusSign {
		return true
	}

	return false
}

// IsLeadingPlus reports whether the host object's sign state
// equals LeadingPlusSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is LeadingPlusSign;
// otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingPlus() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if lnst.getSignState() == LeadingPlusSign {
		return true
	}

	return false
}

// IsImpliedPlusSign reports whether the host object's sign state
// equals ImpliedPlusSign.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is ImpliedPlusSign;
// otherwise 'false'.
func (lnst *LeadingNumericSignType) IsImpliedPlusSign() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if lnst.getSignState() == ImpliedPlusSign {
		return true
	}

	return false
}

// IsLeadingTrailingParen reports whether the host object's sign
// state equals LeadingTrailingParenSigns.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host sign state is
// LeadingTrailingParenSigns; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsLeadingTrailingParen() bool {

	if lnst == nil {
		return false
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if !lnst.isValid {
		return false
	}

	if lnst.getSignState() == LeadingTrailingParenSigns {
		return true
	}

	return false
}

// IsInvalidLeadingSign reports whether the host object fails
// validation.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host object is nil or does not reflect
// a valid enumerated leading sign state; otherwise 'false'.
func (lnst *LeadingNumericSignType) IsInvalidLeadingSign() bool {

	if lnst == nil {
		return true
	}

	lnst.mu.Lock()

	defer lnst.mu.Unlock()

	if lnst.isValid {
		return false
	}

	return true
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

// SetLeadingMinusSign sets the host object's sign state to
// LeadingMinusSign.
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

	lnst.setSignState(LeadingMinusSign)
}

// SetLeadingPlusSign sets the host object's sign state to
// LeadingPlusSign.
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

	lnst.setSignState(LeadingPlusSign)
}

// SetImpliedPlusSign sets the host object's sign state to
// ImpliedPlusSign.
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

	lnst.setSignState(ImpliedPlusSign)
}

// SetLeadingTrailingParenSigns sets the host object's sign
// state to LeadingTrailingParenSigns.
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

	lnst.setSignState(LeadingTrailingParenSigns)
}

// SetInvalidLeadingSign sets the host object's sign state to
// InvalidLeadingSign.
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

	lnst.setSignState(InvalidLeadingSign)
}

// getSignState returns the host object's encapsulated sign
// state value.  The method is nil receiver tolerant: calling it
// on a nil pointer receiver returns InvalidLeadingSign.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant sync.Mutex.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// LeadingNumericSignState
// Returns the host object's encapsulated sign state value.
func (lnst *LeadingNumericSignType) getSignState() LeadingNumericSignState {

	if lnst == nil {
		return InvalidLeadingSign
	}

	return lnst.signState
}

// setSignState stores the incoming sign state value on the host
// object and refreshes the host object's 'isValid' flag.
//
// This method assumes the host mutex is already locked by the
// calling method.  It does not acquire the host mutex itself,
// preventing a self-deadlock on the non-reentrant sync.Mutex.
//
// # Input Parameters
//
// signState LeadingNumericSignState
// The enumerated sign state value to store on the host object.
//
// # Return Parameters
//
// None.
func (lnst *LeadingNumericSignType) setSignState(signState LeadingNumericSignState) {

	if lnst == nil {
		return
	}

	lnst.signState = signState

	if signState == InvalidLeadingSign {
		lnst.isValid = false
	} else {
		lnst.isValid = true
	}
}
