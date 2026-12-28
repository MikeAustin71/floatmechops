package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// NumStrNumSymbolDto consists of boolean flags designed to record
// and track the number symbols in a number string. Number symbols
// as defined here include:
//   - Leading plus signs ('+')
//   - Leading minus signs ('-')
//   - Leading parenthesis ['(']
//   - Trailing parenthesis [')']
//   - Leading and Trailing parenthesis ['()']
//
// # NumStrNumSymbolDto Use Cases
//
// Type NumStrNumSymbolDto is designed to be used for one of two
// purposes:
//
// (1) Use case number 1 is to simply classify and accurately record
// the number symbols discovered in a number string.
//
// In this case, a user typically loops over the bytes or runes in a
// number string and records number symbols discovered in the number
// string by calling one of the NumStrNumSymbolDto 'SetConditional'
// methods. Number symbols identified in this manner will be
// classified according to the "Conditional Assignment of Leading &
// Trailing Number Symbol Rules", shown below.
//
// For this use case, the purpose is to simply identify, classify and
// record and report the number symbols discovered in the number
// string using the NumStrNumSymbolDto 'SetConditional' methods.
//
// Upon completion of this number string analysis, the record of
// identified number symbols is maintained in the internal member
// variables of the NumStrNumSymbolDto instance. They may be accessed
// by calling any of the 'Getter' methods on the NumStrNumSymbolDto
// instance.
//
// Users should recognize that while the NumStrNumSymbolDto
// accurately preserves the record of identified number symbols in
// the analyzed number string, the NumStrNumSymbolDto internal member
// variables may exist in an inconsistent state with respect to
// leading and trailing parentheses.
//
// In other words, a leading parenthesis may have been captured
// without a corresponding trailing parenthesis, or vice versa.
//
// (2) A second use case for NumStrNumSymbolDto involves analyzing a
// number string and generating internal member variables which are
// consistent, meaningful and valid in all respects. When
// NumStrNumSymbolDto exist in 'reconciled' state, they may be used
// to classify a number string as having a positive or negative value.
//
// To achieve this reconciled state, loop over the bytes or runes in
// a number string and record number symbols discovered in that
// number string by calling one of the NumStrNumSymbolDto
// 'SetConditional' methods. Number symbols identified in this manner
// will be classified according to the "Conditional Assignment of
// Leading & Trailing Number Symbol Rules", shown below.
//
// Once this number string analysis is completed, execute method
// NumStrNumSymbolDto.ReconcileLeadingTrailingParentheses().
//
// Once this method has completed, the host instance of
// NumStrNumSymbolDto will be in a consistent, meaningful and valid
// state. Then, simply call the appropriate 'Getter' methods to
// return the internal member variable values.
type NumStrNumSymbolDto struct {
	mu                           orderedFloatMechMutex
	hasLeadingPlusSign           bool
	hasLeadingMinusSign          bool
	hasLeadingParenSign          bool
	hasTrailingParenSign         bool
	hasLeadingTrailingParenSigns bool
}

// ClearReset resets all the internal boolean flags in this instance
// of NumStrNumSymbolDto to their original zero values ('false').
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) ClearReset() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"ClearReset()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasLeadingPlusSign = false

	nsSymDto.hasLeadingMinusSign = false

	nsSymDto.hasLeadingParenSign = false

	nsSymDto.hasTrailingParenSign = false

	nsSymDto.hasLeadingTrailingParenSigns = false

	return nil
}

// ReconcileLeadingTrailingParentheses will reconcile the state of
// the host NumStrNumSymbolDto instance member variables for Leading
// and Trailing parentheses. Before executing this method, users
// should fully understand the implications.
//
// # Be Advised
//
// This method, ReconcileLeadingTrailingParentheses(), may alter
// internal member variable values for the host instance of
// NumStrNumSymbolDto. In this case, the prior state of
// NumStrNumSymbolDto cannot be recovered.
//
// Type NumStrNumSymbolDto is designed to be used for one of two
// purposes:
//
// (1) Use case number 1 is to simply classify and accurately record
// the number symbols discovered in a number string.
//
// In this case, a user typically loops over the bytes or runes in a
// number string and records number symbols discovered in the number
// string by calling one of the NumStrNumSymbolDto 'SetConditional'
// methods. Number symbols identified in this manner will be
// classified according to the "Conditional Assignment of Leading &
// Trailing Number Symbol Rules", shown below.
//
// For this use case, the purpose is to simply identify, classify and
// record and report the number symbols discovered in the number
// string using the NumStrNumSymbolDto 'SetConditional' methods.
//
// Upon completion of this number string analysis, the record of
// identified number symbols is maintained in the internal member
// variables of the NumStrNumSymbolDto instance. They may be accessed
// by calling any of the 'Getter' methods on the NumStrNumSymbolDto
// instance.
//
// Users should recognize that while the NumStrNumSymbolDto
// accurately preserves the record of identified number symbols in
// the analyzed number string, the NumStrNumSymbolDto internal member
// variables may exist in an inconsistent state with respect to
// leading and trailing parentheses.
//
// In other words, a leading parenthesis may have been captured
// without a corresponding trailing parenthesis, or vice versa.
//
// (2) A second use case for NumStrNumSymbolDto involves analyzing a
// number string and generating internal member variables which are
// consistent, meaningful and valid in all respects. When
// NumStrNumSymbolDto exist in 'reconciled' state, they may be used
// to classify a number string as having a positive or negative value.
//
// To achieve this reconciled state, loop over the bytes or runes in
// a number string and record number symbols discovered in that
// number string by calling one of the NumStrNumSymbolDto
// 'SetConditional' methods. Number symbols identified in this manner
// will be classified according to the "Conditional Assignment of
// Leading & Trailing Number Symbol Rules", shown below.
//
// Once this number string analysis is completed, execute method
// NumStrNumSymbolDto.ReconcileLeadingTrailingParentheses().
//
// Once this method has completed, the host instance of
// NumStrNumSymbolDto will be in a consistent, meaningful and valid
// state. Then, simply call the appropriate 'Getter' methods to
// return the internal member variable values.
//
// # Conditional Assignment of Leading & Trailing Number Symbol Rules
//
// (1) Leading Number Symbols cannot exist at a position in the
// number string when valid numeric digits have been discovered at
// positions in the number string before the position at which this
// leading number symbol was discovered.
//
// (2) The last valid Leading Number Symbol discovered at a position
// in the number string before the first position at which valid
// numeric digits were discovered will be recognized as the only
// valid leading number symbol and all previously identified leading
// number symbols will be discarded. Essentially, the last valid leading
// number symbol discovered before the first valid numeric digit is the
// only leading number symbol validated and recorded.
//
// (3) Trailing Number Symbols will not be recognized before the
// corresponding Leading Number Symbol has been discovered, validated and
// recorded.
func (nsSymDto *NumStrNumSymbolDto) ReconcileLeadingTrailingParentheses() error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"ReconcileLeadingTrailingParentheses()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	if nsSymDto.hasLeadingParenSign == true &&
		nsSymDto.hasTrailingParenSign == true {

		nsSymDto.hasLeadingTrailingParenSigns = true

	} else {

		nsSymDto.hasLeadingTrailingParenSigns = false

		nsSymDto.hasLeadingParenSign = false

		nsSymDto.hasTrailingParenSign = false
	}

	return nil
}

// SetOverrideLeadingPlusSign arbitrarily sets the
// 'hasLeadingPlusSign' internal member variable boolean flag for the
// host instance of NumStrNumSymbolDto to the value passed as input
// parameter 'hasLeadingPlusSign'.
//
// # Input Parameters
//
// hasLeadingPlusSign bool
// This boolean flag is used to set the 'hasLeadingPlusSign' internal
// member variable boolean flag for the host instance of
// NumStrNumSymbolDto. This action is direct and arbitrary. No
// validation is performed on input parameter 'hasLeadingPlusSign'.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetOverrideLeadingPlusSign(hasLeadingPlusSign bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetOverrideLeadingPlusSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasLeadingPlusSign = hasLeadingPlusSign

	return nil
}

// SetOverrideLeadingMinusSign arbitrarily sets the
// 'hasLeadingMinusSign' boolean flag for the host instance of
// NumStrNumSymbolDto to the value passed as input parameter
// 'hasLeadingMinusSign'.
//
// # Input Parameters
//
// hasLeadingMinusSign bool
// This boolean flag is used to set the 'hasLeadingMinusSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto. This action is direct and arbitrary. No
// validation is performed on input parameter 'hasLeadingMinusSign'.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetOverrideLeadingMinusSign(
	hasLeadingMinusSign bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetOverrideLeadingMinusSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasLeadingMinusSign = hasLeadingMinusSign

	return nil
}

// SetOverrideLeadingParenSign arbitrarily sets the
// 'hasLeadingParenSign' boolean flag for the host instance of
// NumStrNumSymbolDto to the value passed as input parameter
// 'hasLeadingParenSign'.
//
// An example of the leading parenthesis character is ['('].
//
// # Input Parameters
//
// hasLeadingParenSign bool
// This boolean flag is used to set the 'hasLeadingParenSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto. This action is direct and arbitrary. No
// validation is performed on input parameter 'hasLeadingParenSign'.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetOverrideLeadingParenSign(
	hasLeadingParenSign bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetOverrideLeadingParenSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasLeadingParenSign = hasLeadingParenSign

	return nil
}

// SetOverrideTrailingParenSign arbitrarily sets the
// 'hasTrailingParenSign' boolean flag for the host instance of
// NumStrNumSymbolDto to the value passed as input parameter
// 'hasTrailingParenSign'.
//
// An example of the leading parenthesis character is [')'].
//
// # Input Parameters
//
// hasTrailingParenSign bool
// This boolean flag is used to set the 'hasTrailingParenSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto. This action is direct and arbitrary. No
// validation is performed on input parameter 'hasTrailingParenSign'.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetOverrideTrailingParenSign(
	hasTrailingParenSign bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetOverrideTrailingParenSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasTrailingParenSign = hasTrailingParenSign

	return nil
}

// SetOverrideLeadingTrailingParenSigns arbitrarily sets the
// 'hasLeadingTrailingParenSigns' boolean flag for the host instance
// of NumStrNumSymbolDto to the value passed as input parameter
// 'hasLeadingTrailingParenSigns'.
//
// An example of the leading and trailing parentheses characters is
// ['()'].
//
// # Input Parameters
//
// hasLeadingTrailingParenSigns bool
// This boolean flag is used to set the 'hasLeadingTrailingParenSigns'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto. This action is direct and arbitrary. No
// validation is performed on input parameter 'hasLeadingTrailingParenSigns'.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetOverrideLeadingTrailingParenSigns(
	hasLeadingTrailingParenSigns bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetOverrideLeadingTrailingParenSigns()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	nsSymDto.hasLeadingTrailingParenSigns = hasLeadingTrailingParenSigns

	return nil
}

// SetConditionalLeadingPlusSign sets the 'hasLeadingPlusSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto to 'true', contingent upon the value of boolean
// input parameter 'foundValidNumericDigitsInNumStr'.
//
// If 'foundValidNumericDigitsInNumStr' is 'true', then the internal
// 'hasLeadingPlusSign' will NOT be set to 'true', no action will be
// taken and the original value of the host NumStrNumSymbolDto member
// variable 'hasLeadingPlusSign' will NOT be altered. If
// 'foundValidNumericDigitsInNumStr' is 'true', it signals that valid
// numeric digits were previously discovered and already exist in the
// number string. Consequently, any leading number symbols at this
// position in the number string are therefore invalid.
//
// If 'foundValidNumericDigitsInNumStr' is 'false', then the internal
// 'hasLeadingPlusSign' WILL BE SET to 'true' and the other internal
// flags 'hasLeadingMinusSign', 'hasLeadingParenSign',
// 'hasTrailingParenSign' and 'hasLeadingTrailingParenSigns' will
// automatically be set to 'false'
//
// This behavior is based on the following rules:
//
// # Conditional Assignment of Leading & Trailing Number Symbol Rules
//
// (1) Leading Number Symbols cannot exist at a position in the
// number string when valid numeric digits have been discovered at
// positions in the number string before the position at which this
// leading number symbol was discovered.
//
// (2) The last valid Leading Number Symbol discovered at a position
// in the number string before the first position at which valid
// numeric digits were discovered will be recognized as the only
// valid leading number symbol and all previously identified leading
// number symbols will be discarded. Essentially, the last valid leading
// number symbol discovered before the first valid numeric digit is the
// only leading number symbol validated and recorded.
//
// (3) Trailing Number Symbols will not be recognized before the
// corresponding Leading Number Symbol has been discovered, validated and
// recorded.
//
// # Input Parameters
//
// foundValidNumericDigitsInNumStr bool
// This boolean value is the conditional flag that determines whether
// the host NumStrNumSymbolDto internal member variable flag
// 'hasLeadingPlusSign' will be set to 'true', or not. See the section
// 'Conditional Assignment of Leading Number Symbols' above for more
// information.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetConditionalLeadingPlusSign(
	foundValidNumericDigitsInNumStr bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetConditionalLeadingPlusSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	if !foundValidNumericDigitsInNumStr {
		nsSymDto.hasLeadingPlusSign = true

		nsSymDto.hasLeadingMinusSign = false
		nsSymDto.hasLeadingParenSign = false
		nsSymDto.hasTrailingParenSign = false
		nsSymDto.hasLeadingTrailingParenSigns = false
	}

	return nil
}

// SetConditionalLeadingMinusSign sets the 'hasLeadingMinusSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto to 'true', contingent upon the value of boolean
// input parameter 'foundValidNumericDigitsInNumStr'.
//
// If 'foundValidNumericDigitsInNumStr' is 'true', then the internal
// 'hasLeadingMinusSign' will NOT be set to 'true', no action will be
// taken and the original value of the host NumStrNumSymbolDto member
// variable 'hasLeadingMinusSign' will NOT be altered. If
// 'foundValidNumericDigitsInNumStr' is 'true', it signals that valid
// numeric digits were previously discovered and already exist in the
// number string. Consequently, any leading number symbols at this
// position in the number string are therefore invalid.
//
// If 'foundValidNumericDigitsInNumStr' is 'false', then the internal
// 'hasLeadingMinusSign' WILL BE SET to 'true' and the other internal
// flags 'hasLeadingPlusSign', 'hasLeadingParenSign',
// 'hasTrailingParenSign' and 'hasLeadingTrailingParenSigns' will
// automatically be set to 'false'
//
// This behavior is based on the following rules:
//
// # Conditional Assignment of Leading & Trailing Number Symbol Rules
//
// (1) Leading Number Symbols cannot exist at a position in the
// number string when valid numeric digits have been discovered at
// positions in the number string before the position at which this
// leading number symbol was discovered.
//
// (2) The last valid Leading Number Symbol discovered at a position
// in the number string before the first position at which valid
// numeric digits were discovered will be recognized as the only
// valid leading number symbol and all previously identified leading
// number symbols will be discarded. Essentially, the last valid leading
// number symbol discovered before the first valid numeric digit is the
// only leading number symbol validated and recorded.
//
// (3) Trailing Number Symbols will not be recognized before the
// corresponding Leading Number Symbol has been discovered, validated and
// recorded.
//
// # Input Parameters
//
// foundValidNumericDigitsInNumStr bool
// This boolean value is the conditional flag that determines whether
// the host NumStrNumSymbolDto internal member variable flag
// 'hasLeadingMinusSign' will be set to 'true', or not. See the section
// 'Conditional Assignment of Leading Number Symbols' above for more
// information.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetConditionalLeadingMinusSign(
	foundValidNumericDigitsInNumStr bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetConditionalLeadingMinusSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	if !foundValidNumericDigitsInNumStr {
		nsSymDto.hasLeadingMinusSign = true

		nsSymDto.hasLeadingPlusSign = false
		nsSymDto.hasLeadingParenSign = false
		nsSymDto.hasTrailingParenSign = false
		nsSymDto.hasLeadingTrailingParenSigns = false
	}

	return nil
}

// SetConditionalLeadingParenSign sets the 'hasLeadingParenSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto to 'true', contingent upon the value of boolean
// input parameter 'foundValidNumericDigitsInNumStr'.
//
// # Rules for Conditional Assignment of Leading & Trailing Number Symbols
//
// If 'foundValidNumericDigitsInNumStr' is 'true', then the internal
// 'hasLeadingParenSign' will NOT be set to 'true', no action will be
// taken and the original value of the host NumStrNumSymbolDto member
// variable 'hasLeadingParenSign' will NOT be altered. If
// 'foundValidNumericDigitsInNumStr' is 'true', it signals that valid
// numeric digits were previously discovered and already exist in the
// number string. Consequently, any leading number symbols at this
// position in the number string are therefore invalid.
//
// If 'foundValidNumericDigitsInNumStr' is 'false', then the internal
// 'hasLeadingParenSign' WILL BE SET to 'true' and the other internal
// flags 'hasLeadingPlusSign', 'hasLeadingMinusSign',
// 'hasTrailingParenSign' and 'hasLeadingTrailingParenSigns' will
// automatically be set to 'false'
//
// This behavior is based on the following rules:
//
// # Conditional Assignment of Leading & Trailing Number Symbol Rules
//
// (1) Leading Number Symbols cannot exist at a position in the
// number string when valid numeric digits have been discovered at
// positions in the number string before the position at which this
// leading number symbol was discovered.
//
// (2) The last valid Leading Number Symbol discovered at a position
// in the number string before the first position at which valid
// numeric digits were discovered will be recognized as the only
// valid leading number symbol and all previously identified leading
// number symbols will be discarded. Essentially, the last valid leading
// number symbol discovered before the first valid numeric digit is the
// only leading number symbol validated and recorded.
//
// (3) Trailing Number Symbols will not be recognized before the
// corresponding Leading Number Symbol has been discovered, validated and
// recorded.
//
// # Input Parameters
//
// foundValidNumericDigitsInNumStr bool
// This boolean value is the conditional flag that determines whether
// the host NumStrNumSymbolDto internal member variable flag
// 'hasLeadingParenSign' will be set to 'true', or not. See the section
// 'Conditional Assignment of Leading Number Symbols' above for more
// information.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetConditionalLeadingParenSign(
	foundValidNumericDigitsInNumStr bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetConditionalLeadingParenSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	if !foundValidNumericDigitsInNumStr {
		nsSymDto.hasLeadingParenSign = true

		nsSymDto.hasLeadingPlusSign = false
		nsSymDto.hasLeadingMinusSign = false
		nsSymDto.hasTrailingParenSign = false
		nsSymDto.hasLeadingTrailingParenSigns = false
	}

	return nil
}

// SetConditionalTrailingParenSign sets the 'hasTrailingParenSign'
// internal member variable boolean flag for the host instance of
// NumStrNumSymbolDto to 'true', contingent upon the value of boolean
// input parameter 'foundValidNumericDigitsInNumStr'.
//
// If 'foundValidNumericDigitsInNumStr' is 'false', then the internal
// 'hasTrailingParenSign' will NOT be set to 'true', no action will
// be taken and the original value of the host NumStrNumSymbolDto
// member variable 'hasTrailingParenSign' will NOT be altered. If
// 'foundValidNumericDigitsInNumStr' is 'false', it signals that no
// valid numeric digits were previously discovered and already exist
// in the number string. Consequently, any trailing number symbols at
// this position in the number string are therefore invalid.
//
// If 'foundValidNumericDigitsInNumStr' is 'true', then the internal
// 'hasTrailingParenSign' WILL BE SET to 'true'. No other internal
// host NumStrNumSymbolDto member variable flags will be altered.
//
// This behavior is based on the following rules:
//
// # Conditional Assignment of Leading & Trailing Number Symbol Rules
//
// (1) Leading Number Symbols cannot exist at a position in the
// number string when valid numeric digits have been discovered at
// positions in the number string before the position at which this
// leading number symbol was discovered.
//
// (2) The last valid Leading Number Symbol discovered at a position
// in the number string before the first position at which valid
// numeric digits were discovered will be recognized as the only
// valid leading number symbol and all previously identified leading
// number symbols will be discarded. Essentially, the last valid leading
// number symbol discovered before the first valid numeric digit is the
// only leading number symbol validated and recorded.
//
// (3) Trailing Number Symbols will not be recognized before the
// corresponding Leading Number Symbol has been discovered, validated and
// recorded.
//
// # Be Advised
//
// This behavior for trailing parenthesis number symbols is subject
// to error and misinterpretation. When a trailing parenthesis is
// discovered and recorded it may also be the case that
// NumStrNumSymbolDto internal member variable flags for leading
// number symbols like 'hasLeadingPlusSign' or 'hasLeadingMinusSign'
// have already been set to 'true'. Likewise, NumStrNumSymbolDto
// internal member variable flag, 'hasLeadingMinusSign', may have
// been set to 'false'. In other words, the Leading Number Symbol
// flag settings may be inconsistent with a trailing parenthesis,
// because to be meaningful and a valid number symbol, both the
// Leading Parenthesis and Trailing Parenthesis must exist at
// leading and trailing positions in the number string,
// respectively.
//
// If the purpose of this NumStrNumSymbolDto instance is to simply
// and accurately determine the metrics of the subject number string,
// then no further action is necessary. Leading and Trailing
// parentheses can safely remain in an inconsistent state.
//
// However, if the user's intent is to produce a valid, meaningful
// and consistent state for the number symbols extracted from a
// number analysis, the user should take the following actions:
//   - Analyze the number string and record the number symbols
//     identified using an instance of NumStrNumSymbolDto and the
//     NumStrNumSymbolDto 'SetConditional' methods.
//     methods.
//   - After the number string analysis is completed, call
//     the NumStrNumSymbolDto method
//     'NumStrNumSymbolDto.ReconcileLeadingTrailingParentheses()'.
//     This method will review and reset the internal member variables
//     to a meaningful, consistent and valid state with respect to
//     Leading and Trailing parentheses.
//
// # Input Parameters
//
// foundValidNumericDigitsInNumStr bool
// This boolean value is the conditional flag that determines whether
// the host NumStrNumSymbolDto internal member variable flag
// 'hasTrailingParenSign' will be set to 'true', or not. See the section
// 'Conditional Assignment of Leading Number Symbols' above for more
// information.
//
// # Return Parameters
//
// None.
func (nsSymDto *NumStrNumSymbolDto) SetConditionalTrailingParenSign(
	foundValidNumericDigitsInNumStr bool) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrNumSymbolDto_0001000.go",
		"NumStrNumSymbolDto",
		"SetConditionalTrailingParenSign()")

	if nsSymDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nsSymDto", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nsSymDto' is 'nil'")
	}

	nsSymDto.mu.Lock()

	defer nsSymDto.mu.Unlock()

	if foundValidNumericDigitsInNumStr {
		nsSymDto.hasTrailingParenSign = true
	}

	return nil
}
