# NumericValueType Call-Site Inventory

Date: 2026-12-22

This document records the complete call-site inventory for the legacy
`NumericValueType` value-type enumeration prior to refactoring it to the
canonical two-part enumeration architecture (see
`TechNotes\Enumerations\0050_Version_Draft_Enumeration_Skill.md`).

## 1. Naming Decisions

| Item | Old Name | New Name |
|---|---|---|
| Enumeration type | `NumericValueType` | `NumericValueTypeState` |
| Container struct type | *(none)* | `NumericValueType` |
| Enum field on container | *(none)* | `valueType` |
| Invalid-state constant | `InvalidNumericValueType` | `InvalidNumericValueTypeState` |
| String array | `NumericValueTypeNames` | `NumericValueTypeStateNames` |

The container struct retains the name `NumericValueType` so the exported
DTO field names (`numType *NumericValueType`) and existing pointer
signatures require no renaming.  The enumerated-state trio is:

- `NewNumericValueTypeFromState(valueType NumericValueTypeState)`
- `GetValueType() (NumericValueTypeState, error)`
- `SetValueType(valueType NumericValueTypeState)`

Per-constant is-getters / setters:

- `IsInteger()`, `SetInteger()`
- `IsFloatingPoint()`, `SetFloatingPoint()`
- `IsFractionPart()`, `SetFractionPart()`  (renamed from `IsFractionPartValue`)
- `IsScientificNotation()`, `SetScientificNotation()`
- `SetInvalidNumericValueType()`

## 2. Enum String Array Mismatch

`numericValueType_0001000.go` line 36 declares the last string-array
entry as `"ScientificNotation"` while the constant is
`ScientificNotationValue`.  The array entry will be corrected to
`"ScientificNotationValue"` so `String()` output matches the constant
name, mirroring `NumericSignStateNames`.

## 3. Call-Site Inventory (verified 2026-12-22)

### 3.1 Legacy enum source file (fully replaced)

- `floatmech\numericValueType_0001000.go` — entire file replaced by the
  seven-file family `numericValueType_0001000.go` …
  `numericValueType_0007000.go`.  Defects fixed during replacement:
  - `NewErrorGenericConfig` args in `AreEqual()` wrongly reference
    `"leadingNumericSignType_0001000.go"` / `"LeadingNumericSignType"`.
  - `CopyIn()` / `CopyOut()` use bare `errors.New(...)` instead of the
    ePref error conventions.
  - No mutex, no `isValid` flag; TODO lock placeholders in `AreEqual()`
    and `IsValidNoError()`.
  - No identical-pointer guards.

### 3.2 Value-returning signatures

- `floatmech\decimalFloat_0004000.go:39` —
  `validateFloatNumStr(...) (NumericValueType, error)` becomes
  `(NumericValueTypeState, error)`.
- `floatmech\decimalFloat_0004000.go:46` —
  `numValueType := NumericValueType(0)` becomes
  `numValueType := InvalidNumericValueTypeState`.
- `floatmech\decimalFloat_0004000.go:129` —
  `NumericValueType(ScientificNotationValue)` becomes
  `ScientificNotationValueState` (typed constant, no cast).
- `floatmech\decimalFloat_0004000.go:149` —
  `NumericValueType(FloatingPointValue)` becomes
  `FloatingPointValueState` (typed constant, no cast).
- `floatmech\decimalFloat_0004000.go:148` —
  `!numValueType.IsScientificNotation()` becomes an integer range /
  constant comparison against `ScientificNotationValueState` because the
  local variable is an enumeration value, not a container pointer.

### 3.3 Raw integer casts

All raw casts are confined to `decimalFloat_0004000.go` (lines 46, 129,
149) and are eliminated by the constant rename above.

### 3.4 DTO pointer fields (no field-name change)

- `floatmech\numStrFloatDto_0001000.go:15` — `numType` field; type
  automatically follows the container rename.
- `floatmech\numStrFracDto_0001000.go:24` — `numType` field.
- `floatmech\numStrIntDto_0001000.go:16` — `numType` field.

### 3.5 Constructor / reset sites

- `floatmech\numStrFloatDto_0004000.go:124` —
  `new(NumericValueType).NewNumericValueType()` →
  `new(NumericValueType).NewNumericValueType()` (unchanged call syntax;
  behavior changes: now returns an object in the invalid state).
- `floatmech\numStrFloatDto_0006000.go:18` — same pattern.
- `floatmech\numStrFracDto_0005000.go:63` and
  `numStrFracDto_0007000.go:184` —
  `new(NumericValueType)` followed by `SetFractionPart()` →
  use `new(NumericValueType).NewNumericValueType()` +
  `SetFractionPart()` so the mutex/isValid fields are initialized.
- `floatmech\numStrIntDto_0006000.go:61` — `new(NumericValueType)` +
  `SetInvalid()` → `new(NumericValueType).NewNumericValueType()` +
  `SetInvalidNumericValueType()`.
- `floatmech\numStrFracDto_0002000.go:179` and
  `numStrIntDto_0002000.go:135`, `numStrIntDto_0005000.go:205,325`,
  `numStrFloatDto_0003000.go:60,117,175`,
  `numStrFloatDto_0004000.go:32,46` — method-name updates only
  (`SetInvalid` → `SetInvalidNumericValueType`,
  `SetFractionPart`, `SetInteger`, `SetFloatingPoint` unchanged).

### 3.6 Validation sites

- `floatmech\numStrIntDto_0002000.go:94` —
  `nsiDto.numType == nil || !nsiDto.numType.IsValidNoError()` unchanged
  (method retained on the container).
- `floatmech\numStrFracDto_0002000.go:96` — same pattern, unchanged.

### 3.7 Copy / clone sites

- `floatmech\numStrIntDto_0003000.go:86` —
  `dest.numType.CopyIn(source.numType)` unchanged in syntax.
- `floatmech\numStrFracDto_0006000.go:111` —
  `dest.numType = source.numType.CloneNoError()` unchanged in syntax.
- `floatmech\numStrFloatDto_0001000.go:77` —
  `newNumStrFloatDto.numType = nsFloat.numType` is a shared-pointer
  aliasing bug (Clone() shares the `numType` and `numericSign` pointers
  between the original and the clone).  Fixed to use `CloneNoError()`
  during the refactor so clones are deep-copied like the sibling DTOs.

### 3.8 Accessor coverage gap

No `GetNumType()` / `GetValueType()` accessor exists on any DTO.  The
`NumericValueType` container's own trio (`GetValueType` /
`SetValueType`) is added as part of the refactor.  No DTO accessor is
added in this pass (out of scope; tracked for a later pass).

### 3.9 Test files

- No dedicated `zzzt_numericValueType_*_test.go` suite exists.  Create:
  - `zzzt_numericValueType_0001000_test.go` — enum `String()`,
    `AreEqual`, self-copy, trio, validity, clone/copy (mirror
    `zzzt_numericSignType_0001000_test.go`).
  - `zzzt_numericValueType_0003000_test.go` — concurrency scenarios
    under `-race` (mirror `zzzt_numericSignType_0003000_test.go`).
- `zzzt_roundingType_0001000_test.go` exists and uses value-type
  constants directly (`rt := ToPositiveInfVal`, `int(ToNearestEvenVal)`).
  It will be rewritten when `RoundingType` is refactored (subsequent
  task).

## 4. Refactor Execution Order

1. Replace `numericValueType_0001000.go` with the 7-file family.
2. Update `decimalFloat_0004000.go` signature and constant references.
3. Update `numStrFloatDto`, `numStrFracDto`, `numStrIntDto` sites per
   sections 3.5–3.7 (including the line-77 aliasing fix).
4. Add the new test suites.
5. Verify: `gofmt -l .`, `go vet ./...`, `go test -count=1 .`,
   `go test -race -count=1 .` (run from the `floatmech` directory).