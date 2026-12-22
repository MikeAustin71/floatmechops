package floatmech

import (
	"errors"
	"fmt"
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

// RoundingType encapsulates the enumerated rounding mode used when
// converting a numeric value to a lower precision or to an
// integer representation.
//
// The object is guarded by an [orderedFloatMechMutex] so
// concurrent readers and writers never observe a partially-
// updated state.  The 'isValid' flag tracks whether the
// encapsulated rounding mode currently evaluates as valid.  The
// encapsulated rounding mode value is stored in the private
// member variable 'roundingState'.
type RoundingType struct {
	mu            orderedFloatMechMutex
	isValid       bool
	roundingState RoundingTypeState
}

// RoundingTypeState is the enumerated rounding mode of a numeric
// value.  The enumeration intentionally mirrors the standard
// library [math/big.RoundingMode] constant values: the valid mode
// constants start at zero, with [ToNearestEvenVal] (== 0) as the
// IEEE 754-2008 default.  The invalid sentinel
// [InvalidRoundingTypeState] carries the next value after the
// valid range (== 6) so that the valid constant values remain
// 1:1 compatible with [math/big.RoundingMode].
type RoundingTypeState int

// ToNearestEvenVal, ToNearestAwayVal, ToZeroVal, AwayFromZeroVal,
// ToNegativeInfVal, ToPositiveInfVal, InvalidRoundingTypeState
//
// Enumerated constants representing the rounding modes supported
// by [RoundingType].  The six valid mode constants are assigned
// consecutive values starting at zero, matching the constant
// values of the standard library [math/big.RoundingMode] type
// one-for-one: [ToNearestEvenVal] (== 0) is the IEEE 754-2008
// default rounding mode (roundTiesToEven).  The invalid sentinel
// [InvalidRoundingTypeState] (== 6) is assigned the value that
// immediately follows the valid range so that it can never
// collide with a valid [math/big.RoundingMode] value.
// The constant values correspond to IEEE 754-2008 section 4.3.1
// (roundTiesToEven, roundTiesToAway) and section 4.3.2
// (roundTowardZero, roundTowardNegative, roundTowardPositive),
// plus one Go-specific extension (AwayFromZero) with no IEEE
// 754-2008 equivalent.
const (
	ToNearestEvenVal RoundingTypeState = iota
	ToNearestAwayVal
	ToZeroVal
	AwayFromZeroVal
	ToNegativeInfVal
	ToPositiveInfVal
	InvalidRoundingTypeState
)

// RoundingTypeStateNames
//
// Maps RoundingTypeState constants to their string
// representations.  The constant [InvalidRoundingTypeState]
// carries the value 6 and is handled as a special case by
// methods [RoundingTypeState.String] and
// [RoundingType.String]; it has no entry in this array.
var RoundingTypeStateNames = [...]string{
	"ToNearestEven",
	"ToNearestAway",
	"ToZero",
	"AwayFromZero",
	"ToNegativeInf",
	"ToPositiveInf",
}

// String returns the string representation of the host
// RoundingTypeState enumerated rounding mode constant.
//
// The method safely indexes into the
// [RoundingTypeStateNames] array.  Out-of-range values return
// "NOT SET - INVALID".  A nil pointer receiver is not
// applicable because this method has a value receiver.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host rounding mode
// constant, or "NOT SET - INVALID" for out-of-range values.
func (rts RoundingTypeState) String() string {

	if rts == InvalidRoundingTypeState {
		return "NOT SET - INVALID"
	}

	intState := int(rts)

	if intState < 0 || intState >= len(RoundingTypeStateNames) {
		return "NOT SET - INVALID"
	}

	return RoundingTypeStateNames[rts]
}

// AreEqual reports whether the host [RoundingType] object and
// the guest [RoundingType] object hold the same rounding mode.
//
// If the host and guest parameters reference the same object
// instance, the method returns 'true' without acquiring any
// locks, preventing a self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// When the host and guest are distinct objects, this method
// acquires both mutexes through the private
// [roundingTypeUtil070.lockPairRoundingTypes] helper, which
// enforces a global lock order based on each mutex's unique
// lockID().  This prevents deadlock when two concurrent callers
// swap the host and guest roles between the same pair of
// objects.
//
// Two objects are judged equal only when both pass validation
// and both hold identical rounding mode values.
//
// # Input Parameters
//
// guestValue *RoundingType
// The guest value whose rounding mode is compared to that of
// the host value for equality.  This parameter must be a non-nil
// pointer.
//
// # Return Parameters
//
// areEqual bool
// Returns true if both objects are valid and hold equal
// rounding mode values; otherwise false.
//
// err error
// Returns nil on success.  Returns a non-nil error if the
// pointer receiver is nil or if the guest value is a nil
// pointer.
func (rt *RoundingType) AreEqual(guestValue *RoundingType) (areEqual bool, err error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"AreEqual()")

	areEqual = false

	err = nil

	if rt == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'rt' is 'nil'")

		return areEqual, err
	}

	if guestValue == nil {

		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"guestValue", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'guestValue' is a nil pointer")

		return areEqual, err
	}

	if rt == guestValue {

		areEqual = true

		return areEqual, err
	}

	lockFuncPtr := new(roundingTypeUtil070)

	err = lockFuncPtr.lockPairRoundingTypes(rt, guestValue)

	if err != nil {

		areEqual = false

		return areEqual, err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairRoundingTypes(rt, guestValue)

		err = errors.Join(err, unlockErr)

	}()

	if !rt.isValid {

		areEqual = false

		return areEqual, err
	}

	if !guestValue.isValid {

		areEqual = false

		return areEqual, err
	}

	if rt.roundingState == guestValue.roundingState {

		areEqual = true

		err = nil
	}

	return areEqual, err
}

// CloneNoError returns a newly created *RoundingType object
// which is an exact clone of the host object.  This method
// differs from method CloneOnError() in that this method does
// not return an error.
//
// If errors are encountered, this method returns an invalid
// clone.  A RoundingType object in an invalid state will return
// 'false' when evaluated by methods IsValidNoError() and
// IsValidOnError().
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
// *RoundingType
// Pointer to a newly created RoundingType object containing
// duplicate member variable values to those in the host object.
// If the pointer receiver is nil, or if the host object fails
// validation, an invalid object is returned in place of the
// clone.
func (rt *RoundingType) CloneNoError() *RoundingType {

	invalidRoundingType := new(RoundingType)

	err := new(roundingTypeUtil040).
		setInvalidRoundingType(invalidRoundingType)

	if err != nil {
		return invalidRoundingType
	}

	if rt == nil {
		return invalidRoundingType
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	cloned := new(RoundingType)

	err = new(roundingTypeUtil060).cloneInto(rt, cloned)

	if err != nil {
		return invalidRoundingType
	}

	return cloned
}

// CloneOnError returns a newly created *RoundingType object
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
// *RoundingType
// Pointer to a newly created RoundingType object containing
// duplicate member variable values to those in the host object.
// On error, an invalid object is returned in place of the
// clone.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the host object is invalid, or
// if the deep copy operation fails.
func (rt *RoundingType) CloneOnError() (*RoundingType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"CloneOnError()")

	invalidRoundingType := new(RoundingType)

	err := new(roundingTypeUtil040).
		setInvalidRoundingType(invalidRoundingType)

	if err != nil {
		return invalidRoundingType,
			errGenericCfg.GetErrorFromFunctionCall(
				"roundingTypeUtil040",
				"setInvalidRoundingType()",
				"",
				"",
				err)
	}

	if rt == nil {
		return invalidRoundingType,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"rt", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	cloned := new(RoundingType)

	err = new(roundingTypeUtil060).cloneInto(rt, cloned)

	if err != nil {
		return invalidRoundingType,
			errGenericCfg.GetErrorFromFunctionCall(
				"roundingTypeUtil060",
				"cloneInto()",
				"",
				"",
				err)
	}

	return cloned, nil
}

// CopyIn receives an incoming [RoundingType] object
// (copySource) and copies that source object's member variable
// values into the corresponding member variables of the host,
// or receiving, [RoundingType] object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [roundingTypeUtil070.lockPairRoundingTypes] helper, which
// enforces a global lock order based on each mutex's unique
// lockID(), so concurrent cross-copying between any pair of
// objects can never deadlock.
//
// The method acquires the host mutex for the duration of the
// copy and also locks the source object's mutex while reading
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// source object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copySource *RoundingType
// Member variable values from this RoundingType object will be
// copied into the corresponding member variables of the host,
// or receiving, object.  This parameter must be a non-nil
// pointer to a valid object.
//
// # Return Parameters
//
// err error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the source is a nil pointer, or
// if the source object fails validation.
func (rt *RoundingType) CopyIn(copySource *RoundingType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"CopyIn()")

	if rt == nil {
		err = errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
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

	if copySource == rt {
		return err
	}

	lockFuncPtr := new(roundingTypeUtil070)

	err2 := lockFuncPtr.lockPairRoundingTypes(rt, copySource)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"roundingTypeUtil070",
			"lockPairRoundingTypes(rt, copySource)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairRoundingTypes(rt, copySource)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(roundingTypeUtil060).cloneInto(copySource, rt)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"roundingTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// CopyOut copies the host (source) [RoundingType] object's
// member variable values into the corresponding member
// variables of the outgoing 'copyDestination' object.
//
// If the source and destination parameters reference the same
// object instance, the copy is a no-op.  Locking both objects
// would otherwise self-deadlock on the non-reentrant
// [orderedFloatMechMutex].
//
// The method acquires both object mutexes through the private
// [roundingTypeUtil070.lockPairRoundingTypes] helper, which
// enforces a global lock order based on each mutex's unique
// lockID(), so concurrent cross-copying between any pair of
// objects can never deadlock.
//
// The method locks the host mutex for the duration of the copy
// and also locks the destination object's mutex while writing
// its member values, so concurrent readers and writers of
// either object never observe a partially-copied state.  The
// host object is re-validated before the copy proceeds.
//
// # Input Parameters
//
// copyDestination *RoundingType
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
func (rt *RoundingType) CopyOut(copyDestination *RoundingType) (err error) {

	err = nil

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"CopyOut()")

	if rt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if copyDestination == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copyDestination", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'copyDestination' is a nil pointer")
	}

	if copyDestination == rt {
		return nil
	}

	lockFuncPtr := new(roundingTypeUtil070)

	err2 := lockFuncPtr.lockPairRoundingTypes(rt, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"roundingTypeUtil070",
			"lockPairRoundingTypes(rt, copyDestination)",
			"",
			"'lock' operation failed",
			err2)

		return err
	}

	var unlockErr error

	defer func() {

		unlockErr = lockFuncPtr.unlockPairRoundingTypes(
			rt, copyDestination)

		err = errors.Join(err, unlockErr)

	}()

	err2 = new(roundingTypeUtil060).cloneInto(rt, copyDestination)

	if err2 != nil {

		err = errGenericCfg.GetErrorFromFunctionCall(
			"roundingTypeUtil060",
			"cloneInto()",
			"",
			"",
			err2)
	}

	return err
}

// GetRoundingState returns the host object's encapsulated
// enumerated rounding mode value, together with an error
// describing the outcome of the operation.
//
// If the host object is nil or invalid, the invalid sentinel
// [InvalidRoundingTypeState] is returned alongside a non-nil
// error.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// RoundingTypeState
// Returns the host object's encapsulated enumerated rounding
// mode value.  If the host object is nil or invalid, the
// invalid sentinel [InvalidRoundingTypeState] is returned.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (rt *RoundingType) GetRoundingState() (RoundingTypeState, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"GetRoundingState()")

	if rt == nil {
		return InvalidRoundingTypeState,
			errGenericCfg.GetErrorInputParameterNilPointer(
				"rt", "", "", "",
				"Invalid method pointer receiver",
				"Error: Pointer receiver is 'nil'")
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return InvalidRoundingTypeState,
			errGenericCfg.GetErrorNativeToFunction(
				"rt.isValid == false", "", "", "",
				"'isValid' flag signals invalid RoundingType object",
				"Error: RoundingType object is judged 'invalid'.\n"+
					"Re-initialize this RoundingType object.")
	}

	return new(roundingTypeUtil050).getRoundingState(rt), nil
}

// GetBigMathRoundingMode returns the equivalent math/big
// RoundingMode value for the host object's encapsulated
// rounding mode.  The RoundingType enumeration closely parallels
// the math/big RoundingMode type; this method maps the host's
// rounding mode value onto its math/big counterpart so it can
// be used directly with big.Float and the math/big rounding
// API.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// big.RoundingMode
// Returns the equivalent math/big RoundingMode value for the
// host object's rounding mode.  Because the valid
// [RoundingTypeState] constants intentionally mirror the
// [math/big.RoundingMode] constant values one-for-one, this
// method simply returns the encapsulated state value cast to
// big.RoundingMode.
//
// error
// Returns nil on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (rt *RoundingType) GetBigMathRoundingMode() (big.RoundingMode, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"GetBigMathRoundingMode()")

	if rt == nil {
		return 0, errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return 0, errGenericCfg.GetErrorNativeToFunction(
			"rt.isValid == false", "", "", "",
			"'isValid' flag signals invalid RoundingType object",
			"Error: RoundingType object is judged 'invalid'.\n"+
				"Re-initialize this RoundingType object.")
	}

	foundRoundingState := new(roundingTypeUtil050).getRoundingState(rt)

	if foundRoundingState < ToNearestEvenVal ||
		foundRoundingState > ToPositiveInfVal {
		return 0, errGenericCfg.GetErrorNativeToFunction(
			"foundRoundingState", "", "", "",
			fmt.Sprintf("RoundingTypeState value (%d) has no math/big "+
				"RoundingMode equivalent", int(foundRoundingState)),
			"RoundingType object holds an unrecognized rounding mode")
	}

	return big.RoundingMode(foundRoundingState), nil
}

// IsNearestEven reports whether the host object's rounding
// mode equals ToNearestEvenVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is
// ToNearestEvenVal; otherwise 'false'.
func (rt *RoundingType) IsNearestEven() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == ToNearestEvenVal {
		return true
	}

	return false
}

// IsNearestAway reports whether the host object's rounding
// mode equals ToNearestAwayVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is
// ToNearestAwayVal; otherwise 'false'.
func (rt *RoundingType) IsNearestAway() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == ToNearestAwayVal {
		return true
	}

	return false
}

// IsToZero reports whether the host object's rounding mode
// equals ToZeroVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is ToZeroVal;
// otherwise 'false'.
func (rt *RoundingType) IsToZero() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == ToZeroVal {
		return true
	}

	return false
}

// IsAwayFromZero reports whether the host object's rounding
// mode equals AwayFromZeroVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is
// AwayFromZeroVal; otherwise 'false'.
func (rt *RoundingType) IsAwayFromZero() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == AwayFromZeroVal {
		return true
	}

	return false
}

// IsToNegativeInf reports whether the host object's rounding
// mode equals ToNegativeInfVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is
// ToNegativeInfVal; otherwise 'false'.
func (rt *RoundingType) IsToNegativeInf() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == ToNegativeInfVal {
		return true
	}

	return false
}

// IsToPositiveInf reports whether the host object's rounding
// mode equals ToPositiveInfVal.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// bool
// Returns 'true' if the host rounding mode is
// ToPositiveInfVal; otherwise 'false'.
func (rt *RoundingType) IsToPositiveInf() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return false
	}

	if new(roundingTypeUtil050).getRoundingState(rt) == ToPositiveInfVal {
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
func (rt *RoundingType) IsValidNoError() bool {

	if rt == nil {
		return false
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	isValid, err := new(roundingTypeUtil020).
		isValidOnErrorRoundingType(rt)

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
func (rt *RoundingType) IsValidOnError() (bool, error) {

	if rt == nil {
		errGenericCfg := new(ePref.ErrorGenericFactory).
			NewErrorGenericConfig(
				"roundingType_0001000.go",
				"RoundingType",
				"IsValidOnError()")

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	return new(roundingTypeUtil020).
		isValidOnErrorRoundingType(rt)
}

// NewRoundingTypeFromState creates and returns a pointer to a
// newly allocated RoundingType object whose rounding mode is
// initialized from the incoming enumerated
// [RoundingTypeState] constant, together with an error
// describing the outcome of the operation.
//
// If the incoming rounding mode constant is
// [InvalidRoundingTypeState], the returned object is placed in
// an invalid state.  Otherwise, the returned object is placed
// in a valid state with the incoming rounding mode value.
//
// # Input Parameters
//
// roundingState RoundingTypeState
// The enumerated rounding mode constant used to initialize the
// rounding mode of the returned RoundingType object.
//
// # Return Parameters
//
// *RoundingType
// Pointer to a newly allocated RoundingType object initialized
// from the incoming rounding mode constant.  If the pointer
// receiver is nil, this return parameter is nil.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil.
func (rt *RoundingType) NewRoundingTypeFromState(
	roundingState RoundingTypeState) (*RoundingType, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"roundingType_0001000.go",
		"RoundingType",
		"NewRoundingTypeFromState()")

	if rt == nil {
		return nil, errGenericCfg.GetErrorInputParameterNilPointer(
			"rt", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	newRoundingType, err := new(roundingTypeUtil020).
		newRoundingTypeFromState(roundingState)

	if err != nil {
		return newRoundingType,
			errGenericCfg.GetErrorFromFunctionCall(
				"roundingTypeUtil020",
				"newRoundingTypeFromState()",
				"",
				"",
				err)
	}

	return newRoundingType, nil
}

// NewRoundingType creates and returns a pointer to a newly
// allocated RoundingType object whose member variables are
// initialized to a valid state with the rounding mode set to
// ToNearestEvenVal.
//
// The returned object is owned exclusively by the caller.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *RoundingType
// Pointer to a newly allocated RoundingType object in a valid
// state with the rounding mode set to ToNearestEvenVal.
func (rt *RoundingType) NewRoundingType() *RoundingType {

	newRoundingType := new(RoundingType)

	err := new(roundingTypeUtil030).
		setDefaultRoundingType(newRoundingType)

	if err != nil {
		return newRoundingType
	}

	return newRoundingType
}

// SetInvalidRoundingType sets the host object's rounding mode
// to InvalidRoundingTypeState, placing the host object in an
// invalid state.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetInvalidRoundingType() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, InvalidRoundingTypeState)
}

// SetToNearestEven sets the host object's rounding mode to
// ToNearestEvenVal (IEEE 754-2008 roundTiesToEven / Bankers'
// Rounding).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetToNearestEven() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, ToNearestEvenVal)
}

// SetToNearestAway sets the host object's rounding mode to
// ToNearestAwayVal (IEEE 754-2008 roundTiesToAway /
// Commercial Rounding).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetToNearestAway() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, ToNearestAwayVal)
}

// SetToZero sets the host object's rounding mode to ToZeroVal
// (IEEE 754-2008 roundTowardZero / Truncation).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetToZero() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, ToZeroVal)
}

// SetAwayFromZero sets the host object's rounding mode to
// AwayFromZeroVal (Go extension, no IEEE 754-2008
// equivalent).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetAwayFromZero() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, AwayFromZeroVal)
}

// SetToNegativeInf sets the host object's rounding mode to
// ToNegativeInfVal (IEEE 754-2008 roundTowardNegative /
// Floor).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetToNegativeInf() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, ToNegativeInfVal)
}

// SetToPositiveInf sets the host object's rounding mode to
// ToPositiveInfVal (IEEE 754-2008 roundTowardPositive /
// Ceiling).
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetToPositiveInf() {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, ToPositiveInfVal)
}

// SetRoundingState stores the incoming enumerated rounding mode
// value on the host object and refreshes the host object's
// 'isValid' flag.
//
// If the incoming rounding mode constant is
// [InvalidRoundingTypeState], the host object is placed in an
// invalid state.  Otherwise, the host object is placed in a
// valid state with the incoming rounding mode value.
//
// This method is safe to call on a nil pointer receiver.  In
// that case, no action is taken and no error is returned.
//
// # Input Parameters
//
// roundingState RoundingTypeState
// The enumerated rounding mode value stored on the host
// object.
//
// # Return Parameters
//
// None.
func (rt *RoundingType) SetRoundingState(roundingState RoundingTypeState) {

	if rt == nil {
		return
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	new(roundingTypeUtil050).setRoundingState(rt, roundingState)
}

// String returns the string representation of the host
// RoundingType rounding mode.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Returns the string representation of the host rounding mode,
// or "NOT SET - INVALID" if the host object is nil or invalid.
func (rt *RoundingType) String() string {

	if rt == nil {
		return "NOT SET - INVALID"
	}

	rt.mu.Lock()

	defer rt.mu.Unlock()

	if !rt.isValid {
		return "NOT SET - INVALID"
	}

	foundRoundingState := new(roundingTypeUtil050).getRoundingState(rt)

	return foundRoundingState.String()
}
