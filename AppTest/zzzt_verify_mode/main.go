package main

import (
	"fmt"
	"math"
	"math/big"
)

func calcPrecisionSafe(intDigits uint, reqFracDigits uint, safetyDigits uint) uint {
	totalProjectedDigits := uint64(intDigits + reqFracDigits + safetyDigits)
	totalBaseBits := uint64(math.Ceil(float64(totalProjectedDigits) * 3.32192809488736))
	return uint(totalBaseBits)
}

func main() {
	// Replicate getDecFloatFromNumStrDto() for "62.7957", target=8, mode=ToNearestAway
	intDigits := uint(2)
	numFrac := uint(4)
	target := uint(8)
	effFrac := max(target, numFrac) // max(8,4)=8

	totalPrecisionBits := calcPrecisionSafe(intDigits, effFrac, uint(5))
	fmt.Printf("totalPrecisionBits = %d\n", totalPrecisionBits)

	numFloatStr := "62." + "7957"
	fmt.Printf("numFloatStr = %q\n", numFloatStr)

	decFloatVal, ok := new(big.Float).SetPrec(totalPrecisionBits).SetString(numFloatStr)
	fmt.Printf("SetString ok = %v\n", ok)

	gotMode := decFloatVal.Mode()
	fmt.Printf("val.Mode() = %v (ToNearestEven=%v ToNearestAway=%v)\n",
		gotMode, big.ToNearestEven, big.ToNearestAway)

	fmt.Printf("val.Prec() = %d  (== totalPrecisionBits? %v)\n", decFloatVal.Prec(), decFloatVal.Prec() == totalPrecisionBits)

	inputMode := big.ToNearestAway
	fmt.Printf("input mode = %v\n", inputMode)
	fmt.Printf("MISMATCH? val.Mode() != input mode => %v\n", gotMode != inputMode)

	actual := decFloatVal.Text('f', int(target))
	fmt.Printf("Text('f',%d) = %q\n", int(target), actual)
	fmt.Printf("actual == numFloatStr? %v\n", actual == numFloatStr)

	fmt.Println("---- String() via Text('f',8) ----")
	fmt.Printf("%s\n", decFloatVal.Text('f', 8))

	runPrec()
}
