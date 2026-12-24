package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type numStrFloatHelperUtil020 struct {
}

//	 analyzeNumStrFloat subjects a floating point number string
//	 to analysis and validation.
//
//	 If successful, the number of integer numerical digits and
//	 fractional numeric digits are returned in a NumStrFloatDto
//	 object.
//
//	 If the floating point number string is found to be invalid,
//	 an error is returned.
//
//	 Input Parameters
//	 ----------------
//
//	 floatNumStr  string
//	   This parameter must be formatted as a number string containing one or
//		  more numeric digits. An included decimal point ('.') is optional.
//
//		  If any characters other than numeric digits or a single decimal point
//		  ('.') are identified in floatNumStr, an error will be returned.
//
//	 Return Parameters
//	 -----------------
//
//		numStrStatus NumStrFloatDto
//	   If successful, this method returns a NumStrStatusDto object
//	   encapsulating detailed information on the floating point value
//	   passed as input parameter floatNumStr. This information includes
//	   number of integer and fractional digits in floatNumStr.
//
//		err error
func (nStrFloatHlpr *numStrFloatHelperUtil020) analyzeNumStrFloat(floatNumStr string) (
	numStrStatus *NumStrFloatDto, err error) {

	numStrStatus = new(NumStrFloatDto).NewNumStrFloatDto()

	// TODO - Refactor and send number string to numStrStatus

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"floatmech/numstrFloat_0002000.go", // sourceFile
		"numStrFloatF0002000",              // parentType (leave "" if none)
		"analyzeNumStrFloat()")             // thisFunction

	if len(floatNumStr) == 0 {

		return &NumStrFloatDto{},
			errGenericCfg.GetErrorInputParameterOutOfRange(
				"floatNumStr",
				"",
				"",
				"",
				"Input parameter 'floatNumStr' must contain at least one numeric digit",
				"ERROR: Input parameter 'floatNumStr' is an empty string")
	}

	err = numStrStatus.SetNumStrFloat(floatNumStr, ".", ",")

	if err != nil {

		return &NumStrFloatDto{},
			errGenericCfg.GetErrorFromFunctionCall(
				"NumStrFloatDto",
				"SetNumStrFloat",
				"err = numStrStatus.SetNumStrFloat(floatNumStr, \".\")",
				fmt.Sprintf("floatNumStr= %s", floatNumStr),
				err)

	}

	return numStrStatus, nil
}
