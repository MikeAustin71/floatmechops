---
name: go-coding-style-enumerations
description: Use this skill ONLY when creating or refactoring Enumerations (a.k.a. enums) in the 'Go' programming language.
---

# go-coding-style-enumerations

## Agent Directive

> **MANDATORY**: When creating or refactoring Go code, AI Agents must adhere to the conventions in this skill for declaring, initializing, and managing enumerated types (a.k.a. enums). The canonical reference implementations are ***NumericSignType*** and ***LeadingNumericSignType*** (source files `floatmech\numericSignType_0001000.go` … `_0007000.go` and `floatmech\leadingNumericSignType_0001000.go` … `_0007000.go`). Every new enumeration, and every refactored enumeration, MUST mimic the architectural design described here.

> **MANDATORY BEFORE ANY EDIT**: Before renaming, re-signing, re-typing or deleting any exported or unexported identifier that belongs to an enumeration, complete the **Call-Site Inventory Procedure** (Section 20) and record its output in a TechNotes document. No source file may be edited until that inventory exists.

---

## 1. Architecture Overview (Two-Part Design)

Each enumeration is implemented as **two distinct types** working together:

1. **The Enumeration Type** — a named integer type holding the enumerated constants:

   ```go
   type NumericSignState int
   ```

2. **The Container (Wrapper) Struct Type** — a struct that encapsulates the enumeration value together with an `orderedFloatMechMutex` and an `isValid` flag:

   ```go
   type NumericSignType struct {
   	mu        orderedFloatMechMutex
   	isValid   bool
   	signState NumericSignState
   }
   ```

**Naming collision rule.** The container struct and the enumeration type **cannot share the same identifier** in the same Go package. Two naming resolutions are permitted:

| Situation | Resolution | Example |
|---|---|---|
| The legacy value-enum already occupies the short, natural name (`NumericSignType`, `LeadingNumericSignType`) | Keep the short name on the **container struct** and rename the enumeration type to a longer, state-qualified name. This minimizes call-site churn, because callers already spell the short name. | enum `NumericSignState`, container `NumericSignType` |
| The short name is already taken by something other than the enum | Rename whichever type is cheapest to change, preferring the enumeration type. | enum `<Name>State`, container `<Name>` |

Never introduce two container structs with different names for the same enumeration, and never leave a legacy value-enum sharing its name with a new container struct — Go does not permit it.

Advantages of this design over the previous design:

- **Thread safety**: The `orderedFloatMechMutex` guarantees concurrent readers and writers never observe a partially-updated state.
- **Explicit validity**: The `isValid` flag tracks whether the encapsulated value currently evaluates as valid, and validation logic is centralized in dedicated private utility types.
- **Separation of concerns**: All internal helpers live in dedicated unexported utility struct types, each in its own source code file, so public methods never depend on each other.
- **Nil-safety**: Every public and private method tolerates a nil pointer receiver and/or nil input parameters by returning a zero value plus an error (or a benign zero value) instead of panicking.
- **Type-safe state transitions**: The enumerated-state trio (Section 6) replaces legacy raw integer assignments (e.g., `numSignType = 0`) and raw integer-to-enum casts (e.g., `NumericSignType(PositiveSignValue)`) that were required by the old value-type enum design.
- **No lock copying**: Because the mutex lives behind a pointer, passing or comparing container objects can no longer duplicate a `sync.Mutex` and trip `go vet`'s lock-value checker.

---

## 2. Source Code File Layout

An enumeration is spread across a family of numbered source code files following the pattern **`<enumerationName>_NNNN000.go`**:

| File | Contents |
|---|---|
| `<enumerationName>_0001000.go` | Enumeration type declaration, `const` block, string array, the enumeration-type `String()` method, and ALL public methods on the container struct type. |
| `<enumerationName>_0002000.go` | Private utility type `<enumerationName>Util020` — validation and state factory (`isValidOnError<EnumContainer>()`, `new<EnumContainer>From<EnumField>()`). |
| `<enumerationName>_0003000.go` | Private utility type `<enumerationName>Util030` — default-state initialization. |
| `<enumerationName>_0004000.go` | Private utility type `<enumerationName>Util040` — invalidation (reset to invalid state). |
| `<enumerationName>_0005000.go` | Private utility type `<enumerationName>Util050` — state accessor (getter/setter); assumes the mutex is already locked by the caller. |
| `<enumerationName>_0006000.go` | Private utility type `<enumerationName>Util060` — deep copy (`cloneInto`). |
| `<enumerationName>_0007000.go` | Private utility type `<enumerationName>Util070` — locking and unlocking mutexes |

Rules:

- The main file (`..._0001000.go`) contains the **type declaration, constants, string array, the enumeration-type `String()` method, and all public methods only**.
- Each private utility type lives in its **own separate file**, uses an unexported struct type (e.g., `numericSignTypeUtil020 struct{}`), and contains only unexported methods.
- File name references passed to `NewErrorGenericConfig` must match the actual source file name. A stale file name in an error configuration (for example a `NewErrorGenericConfig("leadingNumericSignType_0001000.go", ...)` call inside `numericValueType_0001000.go`) is a defect, not a style preference — verify every one of them against the file the method actually lives in.
- The seven files are named after the **container struct**, in lowerCamelCase (`numericSignType_0001000.go` for container `NumericSignType`), not after the enumeration type. When the enumeration type is renamed during a refactor, the file names do not change.
- When a refactor changes the number of source files, update this table and Section 11 in the same commit.

---

## 3. Enumeration Type and Constants

### 3.1 Type Declaration

Always define a custom underlying integer type (typically `int`, or `uint8` when memory is a concern):

```go
type NumericSignState int
```

### 3.2 `const` (Constants) Numbering Scheme

- Enumeration constant numbering **always begins with a value of `0`** using `iota`. To date the only known exception is type ***RoundingType***.
- The **zero value (`0`) is always reserved for the invalid state**. To date the only known exception is type ***RoundingType*** (see Section 3.4).
- The invalid-state constant is always named for the enumeration type to avoid name collisions across the package. Example: ***InvalidNumericSignState***, ***InvalidLeadingNumericSignState***.
- An enumeration whose zero value must *not* be the invalid state (for example one whose constant `0` is a meaningful, externally-standard value) must keep the meaningful constants on plain `iota` numbering starting at `0` and **append the invalid sentinel last**, so the valid constants stay 1:1 compatible with the external standard. See Section 3.4.

```go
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
```

### 3.3 Constant Naming Style

- **Exported (Public) Constants**: Use **PascalCase**.

  ```go
  const MaxPacketSize = 512
  ```

- **Unexported (Private) Constants**: Use **lowerCamelCase**.

  ```go
  const maxBufferSize = 1024
  ```

### 3.4 Exception: Enums Whose Zero Value Is Meaningful (***RoundingType***)

Type ***RoundingType*** is the standing exception to the rule that the zero value is the invalid state. Its constant `0` is `ToNearestEvenVal`, an IEEE 754-2008 defined mode that **must** retain the value `0` so the enum mirrors `math/big.RoundingMode` constant-for-constant without arithmetic. That constraint outranks the numbering rule.

Rules for this exception:

- **Never re-number the standard constants.** The value `0` stays `ToNearestEvenVal`; `iota` numbering continues from there in the order dictated by the external standard (here, `math/big.RoundingMode`).
- **The invalid state is appended last and carries the value that immediately follows the valid range.** With `iota` starting at `0` for `ToNearestEvenVal`, the trailing `InvalidRoundingTypeState` lands at `6` — one past `ToPositiveInfVal`. Do **not** assign it an explicit negative value and do not put it first in the block; its position after the last valid constant is what keeps the valid constants 1:1 compatible with the external standard:

  ```go
  const (
      ToNearestEvenVal RoundingTypeState = iota // == 0, big.ToNearestEven
      ToNearestAwayVal                           // == 1
      ToZeroVal                                    // == 2
      AwayFromZeroVal                                // == 3
      ToNegativeInfVal                                // == 4
      ToPositiveInfVal                                    // == 5
      InvalidRoundingTypeState                       // == 6, no big.Math equivalent
  )
  ```

  The first spec must pin its value explicitly with `= iota` so the `iota` index of every following spec is well-defined regardless of future edits.
- **Validity tests become a range check**, not a zero check. The `Util020` validator must accept only constants in `[0, len(RoundingTypeNames)-1]`, treating `InvalidRoundingTypeState` as out-of-range.
- **The string array is indexed by constant value** and covers only the valid constants. The invalid sentinel is handled as a special case in the enum-type `String()` method (compared against `InvalidRoundingTypeState` before any indexing), and the array's doc comment records that the invalid state has no entry.
- **A new exception may be added only with an explicit written justification** recorded in this document. Absent that justification, the zero value is invalid.
- **`iota` pitfall:** an explicit value on the *first* const spec shifts the `iota` index of every following spec. Writing `InvalidRoundingTypeState = -1` first forces `ToNearestEvenVal = iota - 1` to keep the valid value at `0`. If the invalid state is instead appended last (the shipped design), the block reads naturally with no arithmetic adjustments.

---

## 4. Enumeration String Array and String() Method

- Every enumeration declaration **must** be accompanied by a fixed-size string array mapping each constant to its textual representation:

  ```go
  // NumericSignStateNames
  //
  // Maps numeric sign state constants to their string
  // representations.  Index 0 represents the invalid state.
  var NumericSignStateNames = [...]string{
      "InvalidNumericSign",
      "Negative",
      "Positive",
  }
  ```

- Because constants start at index `0` and index `0` signals the invalid state, index `0` of the string array **must always be the invalid-state name**.
- **The enumeration type itself implements `fmt.Stringer`** using a **value receiver** (the only value-receiver method permitted on an enumeration). The value receiver makes a nil check unnecessary — a nil `NumericSignState` value is simply out-of-range and falls back to the invalid-state string. The method must safely index into the string array and return the invalid-state string for out-of-range values:

  ```go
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
  ```

- The container struct's `String()` method (pointer receiver, Section 5) is a separate method that reads the encapsulated value through the `Util050` accessor while holding the host mutex.

---

## 5. Standard Public Method Names on the Container Struct

Every enumeration container struct type implements the following standard public methods. ***NumericSignType*** is the placeholder for the enumeration container type name:

```go
func (nst *NumericSignType) AreEqual(guestValue *NumericSignType) (bool, error)
func (nst *NumericSignType) CloneNoError() *NumericSignType
func (nst *NumericSignType) CloneOnError() (*NumericSignType, error)
func (nst *NumericSignType) CopyIn(copySource *NumericSignType) error
func (nst *NumericSignType) CopyOut(copyDestination *NumericSignType) error
func (nst *NumericSignType) GetSignState() (NumericSignState, error)
func (nst *NumericSignType) IsValidNoError() bool
func (nst *NumericSignType) IsValidOnError() (bool, error)
func (nst *NumericSignType) NewNumericSignType() *NumericSignType
func (nst *NumericSignType) NewNumericSignTypeFromState(signState NumericSignState) (*NumericSignType, error)
func (nst *NumericSignType) SetInvalidNumericSign()
func (nst *NumericSignType) SetSignState(signState NumericSignState)
func (nst *NumericSignType) String() string
```

Method semantics:

- **AreEqual** — compares the host value against a guest value; returns `(bool, error)`. Includes the identical-pointer guard (Section 8).
- **CloneNoError** — returns a deep copy; on any failure returns a newly allocated *invalid* object and no error.
- **CloneOnError** — returns a deep copy plus an error describing the outcome.
- **CopyIn** — copies a source object's values into the host; re-validates the source before copying. Includes the identical-pointer guard (Section 8).
- **CopyOut** — copies the host's values into a destination object. Includes the identical-pointer guard (Section 8).
- **Get\<EnumField>()** — returns the encapsulated enumerated state plus an error; a nil or invalid receiver returns the zero value `Invalid<EnumType>` alongside a non-nil error (see Section 6).
- **IsValidNoError / IsValidOnError** — report validity; the `NoError` variant reports failure only as `false`.
- **New\<EnumContainer>()** — allocates and returns a new object initialized to a valid default state via the `Util030` default-state utility.
- **New\<EnumerationType>From\<EnumField>()** — the enumerated-state factory (Section 6); returns `(*\<EnumContainer>, error)`.
- **Set\<EnumField>()** — the enumerated-state setter (Section 6); void return, nil-tolerant.
- **String** — implements `fmt.Stringer`; returns the invalid-state string for a nil receiver, an invalid host, or an out-of-range value.

---

## 6. The Enumerated-State Trio

In addition to the per-constant is-getter and setter methods (Section 7), every enumeration implements a **trio** of public methods that provide direct, type-safe access to the encapsulated enumerated state. This trio is the architectural replacement for the legacy patterns of raw integer assignment (`numSignType = 0`) and raw integer-to-enum casting (`NumericSignType(PositiveSignValue)`), both of which are forbidden under the new design.

**Naming rule**: the trio names keep the enum-field qualifier that ties every method back to the enumeration type. The trio is **derived mechanically** from two things chosen before any code is written: the container struct name and the private enum field name.

Given container struct name `<EnumContainer>` and enum field name `<enumField>`, the trio is:

```go
func (<recv> *<EnumContainer>) New<EnumContainer>From<EnumField>(<enumField> <EnumType>) (*<EnumContainer>, error)
func (<recv> *<EnumContainer>) Get<EnumField>() (<EnumType>, error)
func (<recv> *<EnumContainer>) Set<EnumField>(<enumField> <EnumType>)
```

where `<EnumField>` is `<enumField>` converted from lowerCamelCase to PascalCase. Worked example (container `NumericSignType`, enum field `signState`, enum type `NumericSignState`):

```go
func (nst *NumericSignType) NewNumericSignTypeFromState(signState NumericSignState) (*NumericSignType, error)
func (nst *NumericSignType) GetSignState() (NumericSignState, error)
func (nst *NumericSignType) SetSignState(signState NumericSignState)
```

Choosing the enum field name:

- The field name is a **domain noun for what the enum enumerates**, not a generic word. `signState` for `NumericSignState`; `roundingMode` would be correct for a rounding enum.
- The field name is what appears in all three method names, so it must read unambiguously when copied across sibling enumerations in the same package. If two sibling enums would produce identical method names, at least one field name is wrong.
- Record the chosen container name, enum field name and enum type name in the Call-Site Inventory document (Section 20) **before** writing code, so the naming is decided once, deliberately, rather than drifting file by file.

Do **not** shorten these to generic names such as `NewNumericSignSpec`, `GetState`, or `SetState`. Generic names drop the type-qualifying qualifier, read ambiguously when the same structure is propagated across sibling enumerations (for example, a `NumericValueType` would then expose `GetState`/`SetState` with no indication of what state they access), and collide with the established setter naming pattern.

Method contracts:

- **New\<EnumContainer>From\<EnumField>()** — factory. Allocates a new container object whose state is initialized from the incoming enumerated constant; if the incoming constant is the invalid constant, the returned object is invalid. Returns `(*\<EnumContainer>, error)` per the standard error conventions (nil receiver produces a nil object plus a non-nil error). Delegates to the `Util020` state-factory method.
- **Get\<EnumField>()** — getter. Returns `(\<EnumType>, error)`. A nil receiver or an invalid host returns the zero value `Invalid\<EnumType>` alongside a non-nil error, per the skill's zero-value-plus-error convention. Reads through the `Util050` accessor after acquiring the host mutex.
- **Set\<EnumField>(signState)** — setter. **Void return, deliberately.** It matches the existing per-constant setters (`SetNegativeSign()`, `SetInvalidNumericSign()`), which are nil-tolerant and return nothing. An error-returning setter would imply validation semantics the type does not enforce (validation lives in `IsValidOnError()`); callers that require validation must invoke it afterward. The setter writes through the `Util050` accessor, which refreshes the `isValid` flag automatically.

---

## 7. Per-Constant Is-Getter and Setter Methods

In addition to the standard methods, each enumeration type implements an **is-getter** and a **setter** method for each valid enumerated constant (not for the invalid constant, which uses `SetInvalid...`):

```go
func (nst *NumericSignType) IsNegative() bool
func (nst *NumericSignType) IsPositive() bool
```

```go
func (nst *NumericSignType) SetInvalidNumericSign()
func (nst *NumericSignType) SetNegativeSign()
func (nst *NumericSignType) SetPositiveSign()
```

- **Is-getters** return `false` when the receiver is nil, the host is invalid, or the state does not match. They read the state through the `Util050` accessor (see Section 8 on locking).
- **Setters** return nothing; they write through the `Util050` accessor, which refreshes the `isValid` flag automatically.

---

## 8. Pointer Receivers, Nil-Safety, and the Identical-Pointer Guard

All methods on the container struct type use **pointer receivers**, except the enumeration-type `String()` method, which uses a value receiver (Section 4). Pointer receivers are always tested for a nil value first.

**Two-object methods MUST use the global lock-order helpers** (Section 10.1) rather than hand-rolled lock sequences. The `AreEqual()` example below shows the full method shape: nil checks first, then the identical-pointer guard, then `lockPair()`/`unlockPair()`:

```go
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

    // numericSignTypeUtil070 located in source code file:
    // numericSignType_0007000.go
	lockFuncPtr := new(numericSignTypeUtil070)

    // host and guestValue mutexes are locked together, in
    // sequence.
	err = lockFuncPtr.lockPairNumericSignTypes(nst, guestValue)

	if err != nil {

		areEqual = false

		return areEqual, err
	}

	var unlockErr error

	defer func() {
        
	    // host and guestValue mutexes are unlocked together, in
    	// sequence.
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
```

Nil-safety expectations:

- Methods returning `(value, error)` return the zero value plus a non-nil error on a nil receiver or nil input.
- Methods returning a bare `bool` or `string` return `false` or the invalid-state string on a nil receiver (they do not produce errors).
- Void methods (setters) return immediately when the receiver is nil.
- Private utility methods are nil-receiver tolerant as well.

**The identical-pointer (self-instance) guard is MANDATORY.** Because `orderedFloatMechMutex` is non-reentrant, any method that locks **two** objects — the host and a peer — will **self-deadlock** when both pointers reference the same instance. Every method with this shape must compare pointers *before* acquiring any locks:

- **AreEqual** — `if nst == guestValue { return true, nil }` before locking. A self-comparison is trivially equal; locking would deadlock.
- **CopyIn** — `if copySource == nst { return nil }` before locking. Self-copy is a no-op.
- **CopyOut** — `if copyDestination == nst { return nil }` before locking. Self-copy is a no-op.

Rules:

- Place the identical-pointer check **before** the first `Lock()` call, immediately after the nil checks.
- The method doc comment must document the guard (e.g., "If the source and destination parameters reference the same object instance, the copy is a no-op. Locking both objects would otherwise self-deadlock on the non-reentrant orderedFloatMechMutex.").
- This hazard exists in **any** two-object lock pattern across the project, not only in enumeration containers. Apply the same guard whenever a public method locks a host object and a caller-supplied peer object.
- Regression tests must exercise the self-instance scenario (self-comparison, self-copy) to prove no deadlock occurs. See `floatmech\zzzt_numericSignType_0001000_test.go`.

---

## 9. Concurrency, Parallelism and Thread Safety

#### 9.1 Architectural Design Goals

The architectural design goals of **Concurrency**, **Parallelism** and **Thread Safety** are addressed through the integration of two public custom types:

- **orderedFloatMechMutex** - Encapsulates a ***sync.Mutex*** object
- **lockOpsFloatMechMutex** - Coordinates low-level locking and unlocking operations for pairs of ***orderedFloatMechMutex*** objects

#### 9.2 Definition of Terms: Concurrency, Parallelism and Thread Safety

##### Concurrency

Concurrency in software development is the practice of structuring a program so multiple tasks make progress during overlapping time periods, even on a single CPU, by interleaving their execution.

##### 1-b-2.1 Parallelism

Parallelism in software development refers to executing multiple tasks simultaneously—typically across multiple CPU cores—to improve performance, speed, and throughput in compute‑intensive or multi-version development workflows.

##### 1-b-2.2 Thread Safety

**Thread safety** refers to the property of a function, class, method, or data structure that ensures it can be accessed or modified by multiple threads **concurrently without causing incorrect behavior, race conditions, or data corruption**

### 9.3 Private Custom Type: ***orderedFloatMechMutex***

Encapsulates a sync.Mutex object and provides a unique ***Identifier (id)*** for each instance of ***orderedFloatMechMutex***. This ***id*** ensures correct processing sequence for mutex locking and unlocking operations.

***orderedFloatMechMutex*** Source Code

```go
// Source Code File: orderedFloatMechMutex_0001000.go
package floatmech

import (
	"sync"
	"sync/atomic"
)

// nextOrderedFloatMechMutexID generates globally unique, non-zero
// lock-ordering identifiers for orderedFloatMechMutex instances.
var nextOrderedFloatMechMutexID atomic.Uint64

// orderedFloatMechMutex wraps a sync.Mutex together with an
// immutable, lazily-initialized unique ID so multiple mutexes can
// always be acquired in a globally consistent order without relying
// on memory addresses or reflection.
type orderedFloatMechMutex struct {
	mu sync.Mutex
	id atomic.Uint64
}

// Lock acquires the underlying sync.Mutex and engages a lock.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (om *orderedFloatMechMutex) Lock() {
	om.mu.Lock()
}

// Unlock releases the underlying sync.Mutex lock.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
func (om *orderedFloatMechMutex) Unlock() {
	om.mu.Unlock()
}

// lockID returns the permanent, unique, non-zero lock-ordering
// identifier for this orderedFloatMechMutex.  Zero-initialized
// instances are atomically assigned an ID on first call.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// uint64
// The returned uint64 contains the ID encapsulated in the
// orderedFloatMechMutex instance.
func (om *orderedFloatMechMutex) lockID() uint64 {

	if id := om.id.Load(); id != 0 {
		return id
	}

	newID := nextOrderedFloatMechMutexID.Add(1)

	// If om.id = 0 - assign om.id the new value of 'newID'
	if om.id.CompareAndSwap(0, newID) {
		return newID
	}

	return om.id.Load()
}

```

##### ***orderedFloatMechMutex*** Usage

```go
// Example: Public Custom Type configured with a orderedFloatMechMutex
type DecimalFloat struct {
	mu                     orderedFloatMechMutex // Encapsulates sync.Mutex
	val                    *big.Float
	isValid                bool
	targetFractionalDigits uint
	prec                   uint
	mode                   big.RoundingMode

...
    
}
```



### 9.4 Private Custom Type: ***lockOpsFloatMechMutex***

This private custom type encapsulates low-level methods designed to lock and unlock pairs of ***orderedFloatMechMutex*** objects.

These locking and unlocking operations on ***sync.Mutex*** objects encapsulated by ***orderedFloatMechMutex*** present challenges in that the order of mutex locking and unlocking can lead to deadlocks. The situation is further complicated by the ***go*** garbage collector, which can alter or reuse pointer addresses, so **pointer address order is not a usable lock-ordering key**. The risk of deadlocks is mitigated by passing ***orderedFloatMechMutex*** objects to private methods on type ***lockOpsFloatMechMutex*** for purposes of locking and unlocking operations. Those methods order the pair by each mutex's lazily-assigned, monotonically increasing `lockID()` value, never by address. This ensures the mutex with the lower `lockID()` is always locked first, and that when unlocking, the lower `lockID()` mutex is unlocked last.

##### ***lockOpsFloatMechMutex*** Source Code

> **Note:** the code block below is reproduced verbatim from the package. It still contains the pre-existing defect described in Section 13 — both `NewErrorGenericConfig` calls pass `"orderedFloatMechMutex_0002000.go"` as the file name, but the containing file is `lockOpsFloatMechMutex_0001000.go`. Correct it when this file is next edited.

```go
// Source Code File: lockOpsFloatMechMutex_0001000.go

package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// lockOpsFloatMechMutex encapsulates methods designed to lock and
// unlock pairs of orderedFloatMechMutex objects.
//
// Type orderedFloatMechMutex is located in source code file
// orderedFloatMechMutex_0001000.go.
type lockOpsFloatMechMutex struct{}

// lockOrderedFloatMechMutexPair acquires two orderedFloatMechMutex instances in
// strictly ascending lockID() order.
func (lockOps *lockOpsFloatMechMutex) lockOrderedFloatMechMutexPair(a *orderedFloatMechMutex, b *orderedFloatMechMutex) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"orderedFloatMechMutex_0002000.go",
		"lockOpsFloatMechMutex",
		"lockOrderedFloatMechMutexPair()")

	if lockOps == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lockOps", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'lockOps' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' is a nil pointer")
	}

	if a == b {

		a.Lock()

		return nil
	}

	if a.lockID() < b.lockID() {

		a.Lock()

		b.Lock()

		return nil
	}

	b.Lock()

	a.Lock()

	return nil
}

// unlockOrderedFloatMechMutexPair releases two orderedFloatMechMutex instances in
// the exact reverse order in which lockOrderedFloatMechMutexPair acquired
// them.
func (lockOps *lockOpsFloatMechMutex) unlockOrderedFloatMechMutexPair(
	a *orderedFloatMechMutex, b *orderedFloatMechMutex) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"orderedFloatMechMutex_0002000.go",
		"lockOpsFloatMechMutex",
		"unlockOrderedFloatMechMutexPair()")

	if lockOps == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"lockOps", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'lockOps' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' is a nil pointer")
	}

	if a == b {

		a.Unlock()

		return nil
	}

	if a.lockID() < b.lockID() {

		b.Unlock()

		a.Unlock()

		return nil
	}

	a.Unlock()

	b.Unlock()

	return nil
}

```

------



## 10. Mutex and Locking Conventions

- Every method that reads or mutates the host object acquires the host's `mu` before access and releases it via `defer nst.mu.Unlock()`.
- **Two-object methods MUST acquire locks in a globally consistent order via the `lockPair<Enumeration Name>s()`/`unlockPair<Enumeration Name>s()` helpers** (Section 10.1), which delegate to `lockOpsFloatMechMutex` (Section 9.4). Hand-rolled lock sequences in two-object methods (locking the host, then the peer) create a lock-ordering deadlock hazard: when two concurrent callers swap the host and peer roles between the same pair of objects (e.g., goroutine A calls `a.CopyIn(b)` while goroutine B calls `b.CopyOut(a)`), each goroutine holds one mutex and waits for the other, producing a permanent deadlock. This defect was observed in the wild in the first concurrency test suite run.
- **Lock order is determined by `lockID()`, never by pointer address.** `lockOpsFloatMechMutex.lockOrderedFloatMechMutexPair()` compares `a.lockID() < b.lockID()`. Memory addresses are not a stable ordering key: the garbage collector can move or reuse allocations, and two objects created in different orders can be at addresses that contradict each other. Any comment, doc string or test that claims ordering is by "lower-addressed object" or "object address" is wrong and must be corrected on sight.
- Cross-object copies (`CopyIn`, `CopyOut`, `AreEqual`) lock **both** the host and the peer object while reading/writing member values so neither side ever observes a partially-copied state — but only after the identical-pointer guard (Section 8) has passed.
- A returned clone is a brand-new object whose mutex is left unlocked and untouched; the caller owns it exclusively.
- **`Util050` accessors do NOT lock** — they assume the calling public method already holds the host's mutex. This prevents a self-deadlock on the non-reentrant `orderedFloatMechMutex`. The calling method's doc comment must document this contract, and the accessor method must document that it assumes the mutex is already locked.

### 10.1 Enumeration Type Mutex Lock-Order Helpers (lockPair[Enumeration Name]s / unlockPair[Enumeration Name]s)

Every enumeration that contains a two-object public method (`AreEqual`, `CopyIn`, `CopyOut`) MUST declare a pair of private helpers, `lockPair<Enumeration Name>s()` and `unlockPair<Enumeration Name>s()`, **on the `Util070` type in the enumeration's `_0007000.go` file** (Section 2). They must not live in `_0001000.go`, and they must not be declared twice for the same enumeration:

```go
// lockPairNumericSignTypes acquires the mutexes of two distinct
// NumericSignType objects in a globally consistent order so
// concurrent callers can never deadlock against each other.  The
// object with the lower lockID() value is always acquired first,
// regardless of which object is the host and which is the guest,
// because a fixed global lock order makes deadlock impossible.
//
// This helper must only be called when both pointers are
// non-nil and distinct.  Callers are responsible for verifying
// those conditions before invoking this function.
func (nstUtil70 *numericSignTypeUtil070) lockPairNumericSignTypes(
	a *NumericSignType, b *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0007000.go",
		"numericSignTypeUtil070",
		"lockPairNumericSignTypes()")

	if nstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumericSignType) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"lockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}

// unlockPairNumericSignTypes releases the mutexes acquired by the
// numericSignTypeUtil070.lockPairNumericSignTypes() helper.  Because
// Go's sync.Mutex is a LIFO stack for deferred unlocks, this
// function is called via defer from the methods that acquire the
// locks, guaranteeing both mutexes are released in the reverse order
// of acquisition.
//
// This helper must only be called after a successful call to
// numericSignTypeUtil070.lockPairNumericSignTypes() with the same two
// object pointers.
func (nstUtil70 *numericSignTypeUtil070) unlockPairNumericSignTypes(
	a *NumericSignType, b *NumericSignType) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numericSignType_0007000.go",
		"numericSignTypeUtil070",
		"unlockPairNumericSignTypes()")

	if nstUtil70 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"nstUtil70", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'nstUtil70' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*NumericSignType) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*NumericSignType) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}

```



## 11. Private Utility Types

Internal helpers live in dedicated unexported utility struct types (Section 2). Each utility type:

- Is declared as an empty struct: `type numericSignTypeUtil020 struct{}`.
- Is instantiated per use with `new(...)` at the call site rather than stored as a field.
- Contains only unexported methods with the standard nil-receiver and nil-input checks.
- Follows these responsibilities (mirroring the reference implementations):

| Utility Type | Responsibility |
|---|---|
| `...Util020` | Validation and state factory — `isValidOnError<EnumContainer>()` checks the `isValid` flag and that the enumerated value matches one of the valid constants; `new<EnumContainer>From<EnumField>()` builds a container object initialized from an enumerated constant. |
| `...Util030` | Default state — `setDefault<EnumContainer>()` resets an object to a valid state with the default enumerated value. |
| `...Util040` | Invalidation — `setInvalid<EnumContainer>()` resets an object to the invalid state. |
| `...Util050` | Accessor — `get<EnumField>()` / `set<EnumField>()`; assumes the host mutex is already locked by the caller. |
| `...Util060` | Deep copy — `cloneInto(source, dest)` re-validates the source, then performs a plain value copy into the destination. |
| `...Util070` | Mutex Pairs locking and unlocking operations — `lockPair<EnumContainer>s(a, b)` / `unlockPair<EnumContainer>s(a, b)`. |

Naming and placement rules for utility types:

- The utility type name is derived from the **container struct file base name**, not from the enumeration type: container `NumericSignType` in file `numericSignType_0001000.go` yields `numericSignTypeUtil020` … `numericSignTypeUtil070`.
- Every `NewErrorGenericConfig` call inside a utility method must pass the utility's **own** file name and the utility's own type name (`"numericSignType_0005000.go"`, `"numericSignTypeUtil050"`), never the container's file name.
- Method names on utility types carry the `<EnumField>` qualifier (`getSignState`/`setSignState`), so two sibling enumerations in one package can never silently collide.

---

## 12. Method Ordering

All methods within a given source code file must be listed **in alphabetical order by method name** (e.g., in `numericSignType_0001000.go`: `AreEqual`, `CloneNoError`, `CloneOnError`, `CopyIn`, `CopyOut`, `GetSignState`, `IsNegative`, `IsPositive`, `IsValidNoError`, `IsValidOnError`, `NewNumericSignTypeFromState`, `NewNumericSignType`, `SetInvalidNumericSign`, `SetNegativeSign`, `SetSignState`, `SetPositiveSign`, `String`).

Note: `NewNumericSignTypeFromState` sorts alphabetically before `NewNumericSignType` because the longer name's differing character (`F` vs `T` after the common prefix) appears earlier in the alphabet.

The alphabetical rule applies **within each file independently**, including the `Util` files. When a refactor adds methods, re-sort every touched file rather than appending.



---

## 13. Error Handling Conventions

All public and private methods follow the project error-handling conventions defined in skill **`go-coding-style-error-handling`** using configurations created via ***ePref.ErrorGenericFactory***:

- Every method that can fail first creates an error configuration:

  ```go
  errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
      "<sourceFileName>.go",   // actual file name containing the method
      "<TypeName>",            // receiver or utility type name
      "<MethodName>()")        // method name with parentheses
  ```

- Nil pointer receivers or arguments produce an ***ErrorInputParameterNilPointer*** error via `GetErrorInputParameterNilPointer`.
- Out-of-range input parameters produce an ***ErrorInputParameterOutOfRange*** error via `GetErrorInputParameterOutOfRange`.
- Subordinate function errors are wrapped in an ***ErrorFromFunctionCall*** error via `GetErrorFromFunctionCall`.
- Validation or internal logic failures produce an ***ErrorNativeToFunction*** error via `GetErrorNativeToFunction`.
- Methods returning `(value, error)` pairs, where the value is a bool or string, return the zero value alongside the non-nil error.
- Clone/invalid fallback pattern: methods that cannot surface an error (e.g., `CloneNoError`) build a fresh invalid object via the `Util040` invalidation utility and return it in place of the value.
- The first argument to `NewErrorGenericConfig` must be the **actual file that contains the method being written**, and the second argument must be the **actual type on which the method is declared**. Copy-pasting an error configuration from a sibling enumeration without correcting both arguments is a defect: it makes every resulting error message point at the wrong file. Grep for the old file name after any rename or move.



---

## 14. Method Calling Constraints

*   **NO Public-to-Public Calls**: Public Methods configured on a specific Custom Type **MUST NOT** call other Public Methods on that same Custom Type instance. No exceptions.
*   **Separation of Concerns**: Custom Types should generally contain either all Public Methods or all Private Methods. If a Public Method needs a helper, put the Private Method in a separate Custom Type source code file. 



------

## 15. Temporary Files, Scratch Files, Custom Test Files or Custom Directory Structures

If temporary files, scratch files or custom test files or custom directory structures are required, load skill  **`go-coding-style-temporary-files`** and follow the directives.



------

## 16. Migration Notes: Legacy Value-Type Enums

Perform the Call-Site Inventory (Section 20) **before** starting a migration, then work the checklist in order. Each item is a distinct class of change; a migration that misses a class will compile-clean but behave incorrectly at runtime.

1. **Name collision**: Decide the container struct name, enum type name and enum field name up front (Section 1 naming collision rule, Section 6 naming rule) and record them in the inventory document. A Go package cannot declare a struct type and a named int type with the same identifier.
2. **Field declarations**: Convert value-type fields (e.g., `numSignType NumericSignType`) to pointer fields (`numSignType *NumericSignType`). A value field copies the embedded `orderedFloatMechMutex` on every assignment — a latent bug and a `go vet` lock-copy violation.
3. **Return signatures**: Find every method or function that returns the enum type **by value** and change it to return the enum constant type or a pointer. These are the highest-risk sites because they change the public API silently at every caller.
4. **Reset sites**: Replace raw integer assignments (e.g., `decInt.numSignType = 0`) with `new(NumericSignType)` followed by `SetInvalidNumericSign()` (or the default-state utility).
5. **Validation sites**: Replace range checks on raw integers (e.g., `source.numSignType < -1 || source.numSignType > 1`) with pointer nil checks plus `IsValidNoError()`.
6. **Copy sites**: Replace plain struct assignments (`dest.numSignType = source.numSignType`) with a lazy allocation plus `CopyIn()`.
7. **Raw casts**: Replace integer-to-enum casts (e.g., `NumericValueType(ScientificNotationValue)`) with the named constant or the enumerated-state trio.
8. **Test tables**: Replace raw constant table fields (e.g., `numSignType NumericSignType(PositiveSignValue)`) with either the enum constant type (`NumericSignState`) compared via `String()`, or pointer objects built through the enumerated-state trio.
9. **Error message formatting**: Never pass the container struct value to `t.Errorf`/`fmt` verbs (`%v`, `%d`) — copying the struct copies the mutex and `go vet` will flag it (`call of t.Errorf copies lock value`). Pass `.String()` instead.
10. **File family**: Create the `_0002000.go` … `_0007000.go` utility files and confirm every `NewErrorGenericConfig` file-name argument matches the file the method lives in.
11. **Verification**: `gofmt -l .` reports zero files, `go vet ./...` is clean, the full package suite passes, and a `-race` run passes (Section 19, Section 20).

---



## 17. Test Coverage Expectations

Per skill **`go-coding-test-guidelines`**, all public methods on the container struct must be covered by tests, including:

- The enumeration-type `String()` method, including out-of-range fallback (table-driven).
- `AreEqual()` self-comparison (identical-pointer guard), distinct instances, nil receiver, and nil guest.
- `CopyIn(self)` and `CopyOut(self)` no-op self-copy guards.
- The enumerated-state trio: `Get<EnumField>()`/`Set<EnumField>()` on valid, invalidated, and nil receivers; `New<EnumContainer>From<EnumField>()` with valid, invalid, and out-of-range constants plus a nil receiver.
- `IsValidNoError()`/`IsValidOnError()`/`String()` across valid, invalid, and nil states.
- Clone independence: mutating a clone must not affect the host, and vice versa.
- Nil-receiver and nil-input error paths for every public method and every private utility method (the utility types are unexported but testable from in-package tests).

Reference test file layout for a migrated enumeration (see `floatmech\zzzt_numericSignType_000N000_test.go`):

| Test File | Contents |
|---|---|
| `zzzt_<enumName>_0001000_test.go` | Core public surface — `String()`, `AreEqual()`, self-copy, state accessors, `New…From…()`, validity, clone and copy. |
| `zzzt_<enumName>_0002000_test.go` | Per-constant is-getters and setters, copy error paths, invalid-host clone, state cycles, util nil tolerance. |
| `zzzt_<enumName>_0003000_test.go` | Concurrency — shared-object read/write, cross-copy, state transitions, equality/copy mix. |
| `zzzt_<enumName>_0004000_test.go` | Pair-pool stress — many objects locked in mixed directions, asserting no deadlock and no race. |
| `zzzt_<enumName>_0005000_test.go` | ABBA scenarios — `CopyIn`/`CopyOut`/mixed copies from two directions plus concurrent self-copy. |

------



## 18. Concurrency Test Requirements

Every enumeration container must be accompanied by a **dedicated concurrency test file** (e.g., `zzzt_numericSignType_0003000_test.go`) designed to be run under the race detector (`go test -race`). This is the only reliable way to prove the mutex architecture works and to surface lock-ordering defects. Required test scenarios:

1. **Concurrent read/write against a shared object** — N goroutines × M iterations calling `Set<EnumField>()`, the per-constant is-getters and setters (`Is<EnumConstant>()`, `Set<EnumConstant>()`), `String()`, `Get<EnumField>()`, and `CloneNoError()`/`CloneOnError()` on a single shared object, followed by a final consistency assertion.
2. **Concurrent cross-copying** — N goroutines invoking `CopyIn()`/`CopyOut()` between two shared objects in mixed directions, proving the global lock order prevents deadlock and that neither object becomes invalid.
3. **Concurrent state transitions** — N goroutines toggling valid → invalid → valid on a shared object, proving the `isValid` flag transitions remain consistent and never deadlock.
4. **Concurrent equality/copy mix** — N goroutines calling `AreEqual()`, `CopyIn()`, `CopyOut()`, and `CloneNoError()` against two shared objects simultaneously.

Test file layout rules:

- Keep each test file under **1,000 lines**. Split additional tests into a new numbered test file (`zzzt_<enumName>_0002000_test.go`, `_0003000_test.go`, …) rather than growing one file beyond the limit.
- Concurrency tests must use bounded workloads (fixed goroutine count and iteration count) so they complete quickly under `-race` and fail fast on deadlock via the test timeout.
- Every `t.Errorf()` call must be followed by `return`, and each test function must end with a trailing `return`, per skill **`go-coding-test-guidelines`**.
- Concurrency tests should run the full package suite with `-race` during verification; a passing `-race` run is the acceptance criterion for the mutex architecture.

------



## 19. After Creating, Modifying or Deleting any Source Code Always Follow These Procedures and Run These Commands

Load skill ***go-coding-test-guidelines*** and reference:

###  ***go-coding-test-guidelines*** - After Creating, Modifying or Deleting any Source Code Always Run **`go vet` and ** **`gofmt`** 

### ***go-coding-test-guidelines*** - After Creating, Modifying or Deleting any Source Code Always Run Tests

Verification is not complete until all four of the following are true:

1. `gofmt -l .` reports **zero** files.
2. `go vet ./...` reports **zero** findings.
3. The full package test suite passes.
4. A `go test -race` run of the full package passes.

Encoding rule: Go source files must remain **LF, UTF-8 without BOM**. Never create or overwrite a `.go` file through a PowerShell redirection (`>`, `Out-File`, `Set-Content`), which writes UTF-16LE/CRLF and corrupts the file. Use the editor's file-write path only.

---

## 20. Call-Site Inventory Procedure (Mandatory Before Refactoring an Enumeration)

Refactoring an enumeration changes an identifier's name, its kind (value type → container struct pointer), or its method signature. Each of those ripples into unrelated files that a compile error will *not* necessarily reveal — value-to-pointer conversions, raw integer casts and test table literals can all silently change meaning. Therefore, before touching any source file, produce an inventory of every call site and classify it.

**Procedure**

1. Grep the whole repository for the enumeration type name and for each of its constants.
2. Classify every hit into one of these categories:

   | Category | Example | Migration Action |
   |---|---|---|
   | Self-reference | the enum's own file family | rewritten as part of the refactor |
   | Struct field declaration | `numSignType *NumericSignType` | value field → pointer field |
   | Value-returning signature | `func GetNumValueType() NumericValueType` | return the enum constant type or a pointer; **highest risk** |
   | Raw integer cast | `NumericValueType(ScientificNotationValue)` | replace with the named constant |
   | Reset site | `x.numSignType = 0` | `new(T)` plus an invalidating setter |
   | Validation site | `if int(*nvt) < 1 …` | nil check plus `IsValidNoError()` |
   | Copy site | `dest.f = source.f` | lazy allocation plus `CopyIn()` |
   | Test table entry | table literal holding a raw constant | use the enum constant type or a container object |
   | Test format verb | `t.Errorf("%v", containerValue)` | pass `.String()` instead |

3. Record the inventory in a TechNotes document **before** the first edit, together with the chosen container name, enum type name and enum field name.
4. Work the categories in that order — declarations and signatures first, then call sites, then tests — because the compile errors surface in that order and are cheapest to resolve while the types are still consistent.
5. After the last edit, re-run the grep and confirm no category remains unaddressed.

**Why this is mandatory:** an inventory taken *after* the fact cannot detect the sites that were changed incorrectly rather than missed. The procedure exists because a `NumericValueType`-style migration touches DTO fields, public return signatures and test tables at the same time, and only a pre-change census makes those changes reviewable.

