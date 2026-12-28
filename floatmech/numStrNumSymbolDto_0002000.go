package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// numStrNumSymbolDtoUtil020 provides internal deep-copy utilities
// for [NumStrNumSymbolDto] objects.
//
// All methods on this utility type are nil receiver tolerant:
// calling any method on a nil pointer receiver returns an error
// instead of panicking.
type numStrNumSymbolDtoUtil020 struct{}

// cloneInto deep-copies the member variable values of the source
// [NumStrNumSymbolDto] object into the destination
// [NumStrNumSymbolDto] object.
//
// The source object's five boolean number symbol flag member
// variables are copied one at a time into the destination object's
// corresponding member variables.  The copy is a plain value copy
// so the destination object never shares memory with the source
// object.  The destination object's [orderedFloatMechMutex] is
// intentionally left unlocked and untouched so the returned clone
// is freely usable by its new owner.
//
// The copy does not acquire any mutex locks on the source or
// destination objects.  Callers that require thread safety must
// hold the appropriate locks before calling this method.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an error instead of panicking.
//
// # Input Parameters
//
// source *NumStrNumSymbolDto
// Pointer to the [NumStrNumSymbolDto] object whose member variable
// values are copied into the destination object.  This
// parameter must be a non-nil pointer to a valid object.
//
// dest *NumStrNumSymbolDto
// Pointer to the destination [NumStrNumSymbolDto] object receiving
// the source object's member variable values.  This
// parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the source object fails validation.
func (nsSymDtoU020 *numStrNumSymbolDtoUtil020) cloneInto(
	source *NumStrNumSymbolDto, dest *NumStrNumSymbolDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0002000.go",
		"numStrNumSymbolDtoUtil020",
		"cloneInto()")

	if nsSymDtoU020 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDtoU020", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDtoU020' is 'nil'")
	}

	if source == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"dest", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'dest' is a nil pointer")
	}

	dest.hasLeadingPlusSign = source.hasLeadingPlusSign

	dest.hasLeadingMinusSign = source.hasLeadingMinusSign

	dest.hasLeadingParenSign = source.hasLeadingParenSign

	dest.hasTrailingParenSign = source.hasTrailingParenSign

	dest.hasLeadingTrailingParenSigns = source.hasLeadingTrailingParenSigns

	return nil
}
