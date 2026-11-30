[TOC]



# 2026-11-30 15:50 Google Search RWMutex



# Question No: 1

## Background



```
package floatmech

import (
	"fmt"
	"math/big"
	"math/bits"
	"sync"

	ePref "github.com/MikeAustin71/errpref/v2"
)

const (
	// maxSciExp caps the absolute value of a scientific notation exponent (e.g., 1e10000)
	// to prevent big.Rat.SetString from allocating huge buffers.
	maxSciExp = 10000

	// maxFracDigits caps requested fractional digits to prevent int(reqFracDigits)
	// overflow and excessive memory allocation.
	maxFracDigits = 1_000_000
)

type DecimalFloat struct {
	mu                     sync.Mutex
	val                    *big.Float
	targetFractionalDigits uint
	prec                   uint
	mode                   big.RoundingMode
}

func (df *DecimalFloat) IsValid() bool {

	if df == nil {
		return false
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	return df.val != nil
}

// CopyIn receives an incoming 'DecimalFloat' object (copySource)
// and copies those structure member variable values into the
// structure member variables of the host, or receiving,
// 'DecimalFloat' object.
//
// Input Parameters
// ----------------
//
// copySource *DecimalFloat
// 'Member variable values from this DecimalFloat object will
// be copied into the corresponding member variables of the
// host, or receiving, DecimalFloat object.'
//
// Return Parameters
// -----------------
//
// error
func (df *DecimalFloat) CopyIn(copySource *DecimalFloat) error {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"CopyIn()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	if copySource == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource == nil",
			"",
			"",
			"",
			"copySource is a nil pointer",
			"Error: Input parameter 'copySource' is a nil pointer")
	}

	if copySource == df {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource == df",
			"",
			"",
			"",
			"Self-copy is not permitted",
			"Error: 'copySource' and host 'df' are the same pointer; self-copy would deadlock")
	}

	copySource.mu.Lock()

	if copySource.val == nil {

		copySource.mu.Unlock()

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"copySource.val == nil",
			"",
			"",
			"",
			"copySource member variable 'val' is a nil pointer",
			"Error: Input parameter 'copySource' member variable 'val' is a nil pointer")
	}

	srcVal := new(big.Float).SetPrec(copySource.prec).SetMode(copySource.val.Mode()).Set(copySource.val)

	srcFracDigits := copySource.targetFractionalDigits

	srcPrec := copySource.prec

	srcMode := copySource.mode

	copySource.mu.Unlock()

	df.mu.Lock()

	defer df.mu.Unlock()

	df.val = srcVal

	df.targetFractionalDigits = srcFracDigits

	df.prec = srcPrec

	df.mode = srcMode

	return nil
}

// NewFromFloatNumStr constructs an immutable Decimal sized to
// preserve at least targetFractionalDigits decimal places for
// the value's magnitude.
//
// The input numeric string value is padded with a fixed number
// of trailing '0' characters prior to parsing, raising the
// parsed value's magnitude so that the derived working
// precision retains the requested number of fractional digits.
//
// Input Parameters
// ----------------
//
// floatNumStr string
//
//	Numeric string value used to construct the Decimal. If
//	'floatNumStr' is an empty string, an error is returned.
//
// targetFractionalDigits uint
//
//	Number of base-10 fractional digits to be preserved by the
//	constructed Decimal.
//
// mode big.RoundingMode
//
//	Rounding mode applied when the parsed value is rounded to
//	the working precision.
//
// Return Parameters
// -----------------
//
// *DecimalFloat
//
//	Pointer to the newly constructed Decimal object.
//
// error
func (df *DecimalFloat) NewFromFloatNumStr(
	floatNumStr string,
	targetFractionalDigits uint,
	mode big.RoundingMode) (*DecimalFloat, error) {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"NewFromFloatNumStr()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return &DecimalFloat{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'd' is a nil pointer")
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if targetFractionalDigits > maxFracDigits {

		return &DecimalFloat{},
			errGenericCfg.GetErrorNativeToFunction(
				fmt.Sprintf("targetFractionalDigits= %v", targetFractionalDigits),
				"",
				"",
				"",
				"Input parameter 'targetFractionalDigits' exceeds maximum allowed value.",
				fmt.Sprintf("ERROR: targetFractionalDigits (%d) exceeds maximum allowed (%d)",
					targetFractionalDigits, maxFracDigits))
	}

	numValueType, err := new(decimalFloatUtil040).validateFloatNumStr(
		floatNumStr)

	if err != nil {

		// GetErrorFromFunctionCall()
		//
		// func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
		//    calledFunctionType string,
		//    calledFunction string,
		//    errorContext string,
		//    errorMessage string,
		//    returnedCalledFunctionError error) error
		//
		// Adds error context to errors returned by other
		// Functions.
		return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
			"numStrConstructorMechanics",
			"constructFromNumStr()",
			"",
			"",
			err)
	}

	if numValueType.IsInteger() {

		numValueType.SetFloatingPoint()

	}

	if numValueType.IsFloatingPoint() {

		numStrStatus, err := new(numStrFloatHelperUtil020).analyzeNumStrFloat(floatNumStr, targetFractionalDigits)

		if err != nil {

			return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
				"numStrFloatF0002000",
				"analyzeNumStrFloat()",
				"",
				"",
				err)
		}

		decFloat, err := new(decimalFloatUtil050).getDecFloatFromNumStrDto(
			numStrStatus,
			targetFractionalDigits,
			mode)

		if err != nil {

			return &DecimalFloat{}, errGenericCfg.GetErrorFromFunctionCall(
				"decimalFloatUtil050",
				"getDecFloatFromNumStrDto()",
				"",
				"",
				err)
		}

		return decFloat, nil
	}

	if !numValueType.IsScientificNotation() {

		return &DecimalFloat{},
			errGenericCfg.GetErrorNativeToFunction(
				"if !numValueType.IsScientificNotation()",
				"",
				"",
				"",
				fmt.Sprintf("floatNumStr = %s", floatNumStr),
				"Error: 'floatNumStr' did NOT qualify as an 'Integer',\n"+
					"'Floating Point' or Scientific Notation value!")

	}

	// TODO Add Scientific Notation Handling
	return &DecimalFloat{}, errGenericCfg.GetErrorNativeToFunction(
		"",
		"",
		"",
		"",
		"",
		"We currently have no way to calculate Scientific Notation Types")
}

//		PowDecimal raises baseStr to a non-negative integer exponent (exp) and returns:
//	 	1. A fixed-point decimal string rounded to reqFracDigits fractional places.
//	 	2. A high-precision *big.Float representing that exact rounded result.
//
//		Special Cases:
//			- Any valid base raised to exp == 0 (including "0"^0 and "-2.5"^0) returns 1.
//	  	- exp == 1 performs direct rational rounding without an exponentiation loop.
//	  	- Moderate inputs (exp <= 250 and reqFracDigits <= 1000) use exact [big.Rat]
//	    	arithmetic; larger inputs automatically switch to guard-buffered [big.Float]
//	    	exponentiation by squaring.
//
//		Input Parameters
//		----------------
//
//		baseStr string
//			Input Format Requirements (baseStr):
//
//			baseStr must be a non-empty base-10 decimal or scientific notation string with no
//			whitespace, underscores ('_'), or fraction slashes ('/').
//
//			Allowable scientific notation strings follow the structure:
//
//			[Sign][Mantissa][ExponentMarker][ExponentSign][ExponentDigits]
//
//			Where:
//	  		- Sign (optional): '+' or '-' at index 0 only.
//	  		- Mantissa (required): Base-10 digits ('0'-'9') with at most one decimal point
//	    		('.'). Leading or trailing decimal points (e.g., ".5" or "5.") are permitted.
//	  		- ExponentMarker (required for scientific notation): 'e' or 'E'.
//	  		- ExponentSign (optional): '+' or '-' immediately following 'e' or 'E'.
//	  		- ExponentDigits (required): Base-10 integer digits representing a signed
//	    		exponent within [-maxSciExp, maxSciExp] ([-10000, 10000]).
//
//			Valid Examples:
//
//				"-2.5", "0", "-1.25e-10", "2.5E+4", ".5e-3", "1e10000"
//
//			Invalid Examples:
//
//				" -2.5"      (leading/trailing whitespace)
//				"1_000.5e2"  (underscore separators)
//				"1/3"        (rational fraction slash)
//				"12-3.4e5"   (minus sign not at index 0)
//				"1.25e1-0"   (exponent minus sign not immediately after 'e'/'E')
//				"1e10001"    (exponent exceeds [-maxSciExp, maxSciExp])
//
//		error
//			Returns an error if baseStr violates the format or exponent bounds above, or if
//			reqFracDigits exceeds maxFracDigits (1,000,000).
func (df *DecimalFloat) PowDecimal(
	baseStr string, exp uint, reqFracDigits uint) (string, *big.Float, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"floatmech/decimalFloat_0001000.go", // sourceFile
		"DecimalFloat",                      // parentType (leave "" if none)
		"PowDecimal()")                      // thisFunction

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return "", big.NewFloat(0), errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if reqFracDigits > maxFracDigits {

		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				fmt.Sprintf("reqFracDigits= %v", reqFracDigits),
				"",
				"",
				"",
				"Input parameter 'reqFracDigits' exceeds maximum allowed value.",
				fmt.Sprintf("ERROR: reqFracDigits (%d) exceeds maximum allowed (%d)", reqFracDigits, maxFracDigits))
	}

	if err := new(decimalFloatUtil020).validateBaseFormat(baseStr); err != nil {

		return "", big.NewFloat(0), errGenericCfg.GetErrorFromFunctionCall(
			"",
			"validateBaseFormat(baseStr)",
			fmt.Sprintf("baseStr: %s", baseStr),
			"",
			err)
	}

	dfUtil030 := new(decimalFloatUtil030)

	// Fast path: exp == 0 (includes 0^0 = 1 and (-x)^0 = 1)
	if exp == 0 {

		if _, ok := new(big.Rat).SetString(baseStr); !ok {

			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		ratOne := big.NewRat(1, 1)

		resStr := ratOne.FloatString(int(reqFracDigits))

		resFloat, ok := new(big.Float).SetPrec(dfUtil030.calcBits(1, reqFracDigits, 1)).SetString(resStr)

		if !ok {

			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(calcBits(1, reqFracDigits, 1)).SetString(resStr) returned 'ok' == false"))

		}

		return resStr, resFloat, nil
	}

	// Fast path: exp == 1 (exact rounding with no multiplication loop)
	if exp == 1 {

		baseRat, ok := new(big.Rat).SetString(baseStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		resStr := baseRat.FloatString(int(reqFracDigits))

		finalPrec := dfUtil030.calcBits(uint(baseRat.Num().BitLen()), reqFracDigits, 1)

		resFloat, ok := new(big.Float).SetPrec(finalPrec).SetString(resStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(finalPrec).SetString(resStr) returned 'ok' == false"))
		}

		return resStr, resFloat, nil
	}

	// TIER 1: Exact Rational Math for moderate exponents & fractional precision
	// exp <= 250 && reqFracDigits <= 1000
	if exp <= 250 && reqFracDigits <= 1000 {

		baseRat, ok := new(big.Rat).SetString(baseStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'baseStr' = %v", baseStr),
					fmt.Sprintf("new(big.Rat).SetString(baseStr) returned 'ok' == false"))
		}

		resRat := dfUtil030.powRat(baseRat, exp)

		resStr := resRat.FloatString(int(reqFracDigits))

		finalPrec := dfUtil030.calcBits(uint(resRat.Num().BitLen()), reqFracDigits, 1)

		resFloat, ok := new(big.Float).SetPrec(finalPrec).SetString(resStr)

		if !ok {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'ok' == false",
					"",
					"",
					"",
					fmt.Sprintf("'resStr' = %v", resStr),
					fmt.Sprintf("new(big.Float).SetPrec(finalPrec).SetString(resStr) returned 'ok' == false"))
		}

		return resStr, resFloat, nil
	}

	// TIER 2: Guard-buffered big.Float for large exponents
	// (exponent value >250) or reqFracDigits > 1,000 fractional digits
	coarse, ok := new(big.Float).SetPrec(64).SetString(baseStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'baseStr' = %v", baseStr),
				fmt.Sprintf("new(big.Float).SetPrec(64).SetString(baseStr) returned 'ok' == false"))
	}

	// Estimate integer bits needed using absolute magnitude with overflow protection
	var mant big.Float

	binExp := coarse.MantExp(&mant)

	var estIntBits uint64

	if binExp > 0 {

		hi, lo := bits.Mul64(uint64(binExp), uint64(exp))

		if hi != 0 {
			return "", big.NewFloat(0),
				errGenericCfg.GetErrorNativeToFunction(
					"'hi' != 0",
					"",
					"",
					"",
					fmt.Sprintf("'binExp' = %v, 'exp' = %v", binExp, exp),
					"result magnitude overflows precision limits")
		}

		estIntBits = lo
	}

	workPrec, err := dfUtil030.calcBitsSafe(estIntBits, reqFracDigits, exp)

	if err != nil {
		return "", big.NewFloat(0), err
	}

	baseFloat, ok := new(big.Float).SetPrec(workPrec).SetString(baseStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'baseStr' = %v", baseStr),
				fmt.Sprintf("new(big.Float).SetPrec(workPrec).SetString(baseStr) returned 'ok' == false"))
	}

	resFloat := dfUtil030.powFloat(baseFloat, exp, workPrec)

	resStr := resFloat.Text('f', int(reqFracDigits))

	// Re-parse the formatted string so the returned big.Float matches resStr
	finalFloat, ok := new(big.Float).SetPrec(workPrec).SetString(resStr)

	if !ok {
		return "", big.NewFloat(0),
			errGenericCfg.GetErrorNativeToFunction(
				"'ok' == false",
				"",
				"",
				"",
				fmt.Sprintf("'resStr' = %v", resStr),
				"SetString(resStr) - result magnitude overflows precision limits")
	}

	return resStr, finalFloat, nil
}

func (df *DecimalFloat) String() string {

	if df == nil {
		return ""
	}

	df.mu.Lock()

	defer df.mu.Unlock()

	if df.val == nil {
		return "0"
	}

	if df.val.IsInf() {
		return df.val.String()
	}

	return df.val.Text('f', int(df.targetFractionalDigits))
}

// Clone returns a newly created *DecimalFloat object which is an
// exact clone of the host DecimalFloat object.
//
// The clone's 'val' is a deep copy of the host's 'big.Float',
// created under the host's mutex so concurrent readers and
// writers of the host never observe a partially-copied value.
// The returned clone is a brand-new object owned exclusively by
// the caller and is not locked.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *DecimalFloat
// Pointer to a newly created DecimalFloat object containing
// duplicate member variable values to those in the host
// DecimalFloat object.
//
// error
func (df *DecimalFloat) Clone() (*DecimalFloat, error) {

	// NewErrorGenericConfig()
	//
	// func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	//    sourceFile string,
	//    parentType string,
	//    thisFunction string) *ErrorGenericFactory
	//
	// Add identification information for this function
	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalFloat_0001000.go",
		"DecimalFloat",
		"Clone()")

	if df == nil {

		// GetErrorInputParameterNilPointer()
		//
		// func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
		//    parameter string,
		//    path string,
		//    fileName string,
		//    url string,
		//    errorContext string,
		//    errorMessage string) error
		//
		// Formats error message and error context for when nil pointers
		// are passed as Function input parameters.
		return &DecimalFloat{}, errGenericCfg.GetErrorInputParameterNilPointer(
			"df == nil",
			"",
			"",
			"",
			"Invalid Pointer Receiver",
			"Error: Pointer Receiver 'df' is a nil pointer")
	}

	cloned := new(DecimalFloat)

	df.mu.Lock()

	defer df.mu.Unlock()

	if df.val == nil {

		return cloned, errGenericCfg.GetErrorInputParameterNilPointer(
			"df.val == nil",
			"",
			"",
			"",
			"host member variable 'val' is a nil pointer",
			"Error: host 'df' member variable 'val' is a nil pointer")
	}

	cloned.val = new(big.Float).SetPrec(df.prec).SetMode(df.val.Mode()).Set(df.val)

	cloned.targetFractionalDigits = df.targetFractionalDigits

	cloned.prec = df.prec

	cloned.mode = df.mode

	return cloned, nil
}

```

## Background

My question deals Mutexes. Specifically, `sync.Mutex` vs `sync.RWMutex` . Consider the the code in the uploaded file which uses `sync.Mutex`.



## Questions

1. In general, please explain the background and advantages offered by `sync.Mutex` vs `snync.RWMutex`.
2. I am considering swapping `sync.Mutex` for `snync.RWMutex`. Please compare the advantages and disadvantages of switching to `sync.RWMutex` with respect the type ***DecimalFloat*** shown in the code above. 



# Google Search Response No: 1

***\*Keep\** `sync.Mutex` on `DecimalFloat`** rather than switching to `sync.RWMutex`, because your current methods either mutate state, don't touch `df`'s fields at all, or perform fast memory reads where `sync.RWMutex`'s extra atomic bookkeeping adds overhead without meaningful concurrency gains.

------

1. General Background: `sync.Mutex` vs. `sync.RWMutex`

Both primitives protect shared memory from data races, but they optimize for different access patterns:

| Feature               | `sync.Mutex`                                                 | `sync.RWMutex`                                               |
| --------------------- | ------------------------------------------------------------ | ------------------------------------------------------------ |
| **Access Model**      | Exclusive (1 goroutine at a time, regardless of read or write). | Shared reads (unlimited concurrent `RLock` holders) OR 1 exclusive writer (`Lock`). |
| **Internal Overhead** | Minimal: a single atomic integer state (`locked`, `woken`, `starving`) + semaphore. | Higher: tracks active reader count, pending readers, writer intent, and reader-wait semaphore. |
| **Writer Starvation** | FIFO-fair after 1ms (starvation mode prevents writers from waiting forever). | Blocks new `RLock()` calls once a writer calls `Lock()`, preventing indefinite writer starvation. |
| **Best Use Case**     | Short critical sections, write-heavy workloads, or mixed fast operations. | Read-heavy workloads where read critical sections are **long** (e.g., scanning large maps, I/O, heavy computation). |

**Key Rule of Thumb:** `sync.RWMutex` only beats `sync.Mutex` when **multiple readers contend simultaneously** AND the **read operation takes significantly longer** than the extra atomic operations required to acquire/release `RLock`/`RUnlock`.

------

2. Evaluation for `DecimalFloat`

Looking at `decimalFloat_0001000.go`: [1]

Method-by-Method Breakdown

- **`CopyIn(copySource)`**: Reads `copySource` (candidate for `RLock`) and writes to `df` (requires `Lock`). However, copying four fields and a `big.Float` takes nanoseconds. [1]
- **`IsValid()`**: Checks `df.val != nil`. A single pointer nil-check takes ~1–2 nanoseconds—far shorter than the overhead of `RWMutex` reader counting. [1]
- **`Clone()`**: Reads `df` fields and allocates/copies `big.Float`. For standard precisions, this is still microsecond-scale work. [1]
- **`String()`**: Formats `df.val.Text('f', ...)`. For huge `targetFractionalDigits` (e.g., 100,000+ digits), `Text()` can take milliseconds, which is the *only* read operation long enough to theoretically benefit from concurrent `RLock`s. [1]
- **`NewFromFloatNumStr()` & `PowDecimal()`**: **Neither method reads or writes `df`'s struct fields** (`df.val`, `df.prec`, `df.mode`, `df.targetFractionalDigits`). They act as factory/utility methods attached to a receiver, yet both currently call `df.mu.Lock()`. (If you remove the lock from these two stateless methods—keeping only the `df == nil` check if desired—they won't block readers or writers at all.) [1]

Advantages of Switching to `sync.RWMutex`

- **Concurrent `String()` and `Clone()` calls**: Multiple goroutines formatting very large `DecimalFloat` values (e.g., 50,000+ fractional digits) or cloning the same shared instance won't block each other.
- **Non-blocking `CopyIn` sources**: Multiple goroutines can read from the same `copySource` simultaneously via `copySource.mu.RLock()`. [1]

Disadvantages of Switching to `sync.RWMutex`

- **Higher CPU & cache contention on fast reads**: Every `RLock()`/`RUnlock()` executes atomic increments/decrements on a shared `readerCount` cache line. Under high concurrency, multiple cores calling `IsValid()` or small `String()` calls bounce that cache line between CPU cores, making `RWMutex` **slower** than `sync.Mutex`. [1]
- **Larger struct footprint**: `sync.RWMutex` is **24 bytes** (on 64-bit architectures) vs. **8 bytes** for `sync.Mutex`.
- **Higher bug risk (deadlocks & lock upgrades)**:
  - Calling `Lock()` while holding `RLock()` on the same goroutine causes an immediate deadlock.
  - Calling `RLock()` recursively on the same goroutine deadlocks if another goroutine calls `Lock()` in between (because pending writers block new `RLock()`s).
  - Mixing up `Lock()`/`RUnlock()` or `RLock()`/`Unlock()` causes a runtime panic.
- **No benefit if `DecimalFloat` is treated as immutable**: Your `NewFromFloatNumStr` doc comment notes *"constructs an immutable Decimal"*. If `DecimalFloat` instances are never mutated after construction (except via `CopyIn`), you may not even need locks on read-only methods once initialized. [1]

------

Summary Recommendation

1. **Keep `sync.Mutex`** if `DecimalFloat` instances are either rarely shared across dozens of concurrent reader goroutines or mostly hold moderate precision (<10,000 digits). [1]
2. **Consider `sync.RWMutex` only if** your workload shares a single `DecimalFloat` instance across many goroutines concurrently calling `String()` or `Clone()` on **massive precision values** (e.g., 50,000–1,000,000 fractional digits). [1]
3. **Quick win right now**: Remove `df.mu.Lock()` from `NewFromFloatNumStr` and `PowDecimal` (since neither accesses any fields on `df`), which eliminates unnecessary lock contention immediately without changing mutex types. [1]

If you'd like, let me know:

- Whether other methods in `floatmech` **mutate `DecimalFloat` in place** (e.g., `Add`, `Set`, `Round`)
- How many **goroutines typically share** a single `DecimalFloat` instance concurrently

I can give you a concrete concurrency pattern or benchmark setup tailored to your package.

