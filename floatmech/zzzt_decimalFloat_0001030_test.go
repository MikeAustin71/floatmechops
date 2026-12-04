package floatmech

import (
	"math/big"
	"testing"
)

func TestDecimalFloat_CopyOut_00010(t *testing.T) {

	hostFloatNumStr := "62.7957"

	host, err := new(DecimalFloat).NewFromFloatNumStr(hostFloatNumStr, 4, big.ToNearestAway)

	if err != nil {
		t.Errorf("host, err := new(DecimalFloat).NewFromFloatNumStr() failed\n"+
			"hostFloatNumStr=%s"+
			"Error: %s", hostFloatNumStr, err.Error())

		return
	}

	origDestinationNumStr := "36897.538451"

	destination, err := new(DecimalFloat).NewFromFloatNumStr(origDestinationNumStr, 7, big.ToNearestAway)

	if err != nil {
		t.Errorf("destination, err := new(DecimalFloat).NewFromFloatNumStr() failed\n"+
			"origDestinationNumStr=%s"+
			"Error: %s", origDestinationNumStr, err.Error())

		return
	}

	if err := host.CopyOut(destination); err != nil {
		t.Errorf("host.CopyIn(src) failed: %s", err.Error())

		return
	}

	finalDestinationNumStr := destination.String()

	if finalDestinationNumStr != hostFloatNumStr {
		t.Errorf("finalDestinationNumStr = %s; want %s", finalDestinationNumStr, hostFloatNumStr)
	}

	return
}
