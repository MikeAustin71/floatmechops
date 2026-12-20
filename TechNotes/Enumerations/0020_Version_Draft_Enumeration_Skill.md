---
name: go-coding-style-enumerations
description: Use this skill ONLY when creating or refactoring Enumerations (a.k.a. enums) in the 'Go' programming language.
---

# go-coding-style-enumerations

## Agent Directive

> **MANDATORY**: When creating or refactoring Go code, AI Agents must adhere to the conventions in this skill for declaring, initializing, and managing enumerated types (a.k.a. enums). The canonical reference implementation is type ***LeadingNumericSignType***. Every new enumeration, and every refactored enumeration, MUST mimic the architectural design described here.

---

## 1. Architecture Overview (Two-Part Design)

Each enumeration is implemented as **two distinct types** working together:

1. **The Enumeration Type** — a named integer type holding the enumerated constants:

   ```go
   type LeadingNumericSignState int
   ```

2. **The Container (Wrapper) Struct Type** — a struct that encapsulates the enumeration value together with a `sync.Mutex` and an `isValid` flag:

   ```go
   type LeadingNumericSignType struct {
       mu        sync.Mutex
       isValid   bool
       signState LeadingNumericSignState
   }
   ```

Advantages of this design over the previous design:

- **Thread safety**: The `sync.Mutex` guarantees concurrent readers and writers never observe a partially-updated state.
- **Explicit validity**: The `isValid` flag tracks whether the encapsulated value currently evaluates as valid, and validation logic is centralized in dedicated private utility types.
- **Separation of concerns**: All internal helpers live in dedicated unexported utility struct types, each in its own source code file, so public methods never depend on each other.
- **Nil-safety**: Every public and private method tolerates a nil pointer receiver and/or nil input parameters by returning a zero value plus an error (or a benign zero value) instead of panicking.

---

## 2. Source Code File Layout

An enumeration is spread across a family of numbered source code files following the pattern **`<enumerationName>_NNNN000.go`**:

| File | Contents |
|---|---|
| `leadingNumericSignType_0001000.go` | Enumeration type declaration, `const` block, string array, and ALL public methods on the container struct type. |
| `leadingNumericSignType_0002000.go` | Private utility type `leadingNumericSignTypeUtil020` — validation (the `isValidOnError...` method). |
| `leadingNumericSignType_0003000.go` | Private utility type `leadingNumericSignTypeUtil030` — default-state initialization. |
| `leadingNumericSignType_0004000.go` | Private utility type `leadingNumericSignTypeUtil040` — invalidation (reset to invalid state). |
| `leadingNumericSignType_0005000.go` | Private utility type `leadingNumericSignTypeUtil050` — state accessor (getter/setter); assumes the mutex is already locked by the caller. |
| `leadingNumericSignType_0006000.go` | Private utility type `leadingNumericSignTypeUtil060` — deep copy (`cloneInto`). |

Rules:

- The main file (`..._0001000.go`) contains the **type declaration, constants, string array, and all public methods only**.
- Each private utility type lives in its **own separate file**, uses an unexported struct type (e.g., `leadingNumericSignTypeUtil020 struct{}`), and contains only unexported methods.
- File name references passed to `NewErrorGenericConfig` must match the actual source file name.

---

## 3. Enumeration Type and Constants

### 3.1 Type Declaration

Always define a custom underlying integer type (typically `int`, or `uint8` when memory is a concern):

```go
type LeadingNumericSignState int
```

### 3.2 `const` (Constants) Numbering Scheme

- Enumeration constant numbering **always begins with a value of `0`** using `iota`. To date the only known exception is type ***RoundingType***.
- The **zero value (`0`) is always reserved for the invalid state**. To date the only known exception is type ***RoundingType***.
- The invalid-state constant is always named for the enumeration type to avoid name collisions across the package. Example: ***InvalidLeadingNumericSignState***.

```go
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

---

## 4. Enumeration String Array

- Every enumeration declaration **must** be accompanied by a fixed-size string array mapping each constant to its textual representation:

  ```go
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
  ```

- Because constants start at index `0` and index `0` signals the invalid state, index `0` of the string array **must always be the invalid-state name**.
- The `String()` method must safely index into this array, returning the invalid-state string for out-of-range values (see section 8.8).

---

## 5. Standard Public Method Names on the Container Struct

Every enumeration container struct type implements the following standard public methods. ***LeadingNumericSignType*** is the placeholder for the enumeration container type name:

```go
func (lnst *LeadingNumericSignType) AreEqual(guestValue *LeadingNumericSignType) (bool, error)
func (lnst *LeadingNumericSignType) CloneNoError() *LeadingNumericSignType
func (lnst *LeadingNumericSignType) CloneOnError() (*LeadingNumericSignType, error)
func (lnst *LeadingNumericSignType) CopyIn(copySource *LeadingNumericSignType) error
func (lnst *LeadingNumericSignType) CopyOut(copyDestination *LeadingNumericSignType) error
func (lnst *LeadingNumericSignType) IsValidNoError() bool
func (lnst *LeadingNumericSignType) IsValidOnError() (bool, error)
func (lnst *LeadingNumericSignType) NewLeadingNumericSignType() *LeadingNumericSignType
func (lnst *LeadingNumericSignType) String() string
func (lnst *LeadingNumericSignType) SetInvalidLeadingSign() // Sets the instance to the invalid state
```

Method semantics:

- **AreEqual** — compares the host value against a guest value; returns `(bool, error)`.
- **CloneNoError** — returns a deep copy; on any failure returns a newly allocated *invalid* object and no error.
- **CloneOnError** — returns a deep copy plus an error describing the outcome.
- **CopyIn** — copies a source object's values into the host; re-validates the source before copying.
- **CopyOut** — copies the host's values into a destination object.
- **IsValidNoError / IsValidOnError** — report validity; the `NoError` variant reports failure only as `false`.
- **New\<EnumerationType>** — allocates and returns a new object initialized to a valid default state via the `Util030` default-state utility.
- **String** — implements `fmt.Stringer`; returns the invalid-state string for a nil receiver, an invalid host, or an out-of-range value.

---

## 6. Per-Constant Is-Getter and Setter Methods

In addition to the standard methods, each enumeration type implements an **is-getter** and a **setter** method for each valid enumerated constant (not for the invalid constant, which has `SetInvalidLeadingSign()`):

```go
func (lnst *LeadingNumericSignType) IsImpliedPlusSign() bool
func (lnst *LeadingNumericSignType) IsLeadingMinus() bool
func (lnst *LeadingNumericSignType) IsLeadingPlus() bool
func (lnst *LeadingNumericSignType) IsLeadingTrailingParen() bool
```

```go
func (lnst *LeadingNumericSignType) SetImpliedPlusSign()
func (lnst *LeadingNumericSignType) SetInvalidLeadingSign()
func (lnst *LeadingNumericSignType) SetLeadingMinusSign()
func (lnst *LeadingNumericSignType) SetLeadingPlusSign()
func (lnst *LeadingNumericSignType) SetLeadingTrailingParenSigns()
```

- **Is-getters** return `false` when the receiver is nil, the host is invalid, or the state does not match. They read the state through the `Util050` accessor (see section 9.2 on locking).
- **Setters** return nothing; they write through the `Util050` accessor, which refreshes the `isValid` flag automatically.

---

## 7. Pointer Receivers and Nil-Safety

All methods on enumeration types must use **pointer receivers**. The pointer receiver is always tested for a nil value first:

```go
func (lnst *LeadingNumericSignType) AreEqual(guestValue *LeadingNumericSignType) (bool, error) {

    errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
        "leadingNumericSignType_0001000.go",
        "LeadingNumericSignType",
        "AreEqual()")

    if lnst == nil {
        return false,
            errGenericCfg.GetErrorInputParameterNilPointer(
                "lnst", "", "", "",
                "Invalid method pointer receiver",
                "Error: Pointer receiver is 'nil'")
    }

    lnst.mu.Lock()

    defer lnst.mu.Unlock()

    if guestValue == nil {
        return false, errGenericCfg.GetErrorInputParameterNilPointer(
            "guestValue", "", "", "",
            "Invalid method input parameter",
            "Error: Input parameter 'guestValue' is a nil pointer")
    }

    if *lnst == *guestValue {
        return true, nil
    }

    return false, nil
}
```

Nil-safety expectations:

- Methods returning `(value, error)` return the zero value plus a non-nil error on a nil receiver or nil input.
- Methods returning a bare `bool` or `string` return `false` or the invalid-state string on a nil receiver (they do not produce errors).
- Void methods (setters) return immediately when the receiver is nil.
- Private utility methods are nil-receiver tolerant as well.

---

## 8. Mutex and Locking Conventions

- Every method that reads or mutates the host object acquires the host's `mu` before access and releases it via `defer lnst.mu.Unlock()`.
- Cross-object copies (`CopyIn`, `CopyOut`, `CloneOnError`) lock **both** the host and the peer object while reading/writing member values so neither side ever observes a partially-copied state.
- A returned clone is a brand-new object whose mutex is left unlocked and untouched; the caller owns it exclusively.
- **`Util050` accessors do NOT lock** — they assume the calling public method already holds the host's mutex. This prevents a self-deadlock on the non-reentrant `sync.Mutex`. The calling method's doc comment must document this contract, and the accessor method must document that it assumes the mutex is already locked.

---

## 9. Private Utility Types

Internal helpers live in dedicated unexported utility struct types (section 2). Each utility type:

- Is declared as an empty struct: `type leadingNumericSignTypeUtil020 struct{}`.
- Is instantiated per use with `new(...)` at the call site rather than stored as a field.
- Contains only unexported methods with the standard nil-receiver and nil-input checks.
- Follows these responsibilities (mirroring the reference implementation):

| Utility Type | Responsibility |
|---|---|
| `...Util020` | Validation — `isValidOnError<EnumerationType>()` checks the `isValid` flag and that the enumerated value matches one of the valid constants. |
| `...Util030` | Default state — `setDefault<EnumerationType>()` resets an object to a valid state with the default enumerated value. |
| `...Util040` | Invalidation — `setInvalid<EnumerationType>()` resets an object to the invalid state. |
| `...Util050` | Accessor — `getSignState()` / `setSignState()`; assumes the host mutex is already locked by the caller. |
| `...Util060` | Deep copy — `cloneInto(source, dest)` re-validates the source, then performs a plain value copy into the destination. |

---

## 10. Method Ordering

All methods within a given source code file must be listed **in alphabetical order by method name** (e.g., in `leadingNumericSignType_0001000.go`: `AreEqual`, `CloneNoError`, `CloneOnError`, `CopyIn`, `CopyOut`, `IsImpliedPlusSign`, `IsLeadingMinus`, ..., `SetLeadingTrailingParenSigns`, `String`).

---

## 11. Error Handling Conventions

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

---

## 12. Method Calling Constraints

- **NO Public-to-Public Calls**: Public methods configured on a specific custom type **MUST NOT** call other public methods on that same custom type instance. No exceptions. Public methods delegate all substantive work to the private utility types.
- **Separation of Concerns**: A source code file contains either all public methods (the `..._0001000.go` file) or all private utility methods. If a public method needs a helper, the private helper lives in its own dedicated utility struct type source code file.

---

## 13. Verification After Creating, Modifying or Deleting Any Source Code

### `go vet`

Always run `go vet` on any source code file modifications and report any errors in an after-action report to the user.

### `gofmt`

You MUST run `gofmt -w` after creating, modifying or deleting any source code, including test files. Afterward, you MUST run `gofmt -l` on all source code and report any defects in an after-action report to the user.