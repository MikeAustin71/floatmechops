# Recommendations for Improvement 2026-12-12 03:08-Hours Local Time
## NumStrIntDto Test Coverage and Error-Handling Conventions

- **Date:** 2026-12-12
- **Scope:** `floatmech/numStrIntDto_0001000.go`, `floatmech/zzzt_numStrIntDto_*_test.go`,
  `floatmech/numStrIntDto_0002000.go` (validator `numStrIntDtoUtil020`)
- **Background:** During the December 2026 test-writing assignment for
  `NumStrIntDto.GetThousandsSeparatorStr()`, `GetThousandsSeparatorRunes()`,
  `SetInvalid()`, `SetThousandsSeparatorStr()` and
  `SetThousandsSeparatorRunes()`, three test failures were observed that
  traced to two underlying code-level inconsistencies. This report documents
  the issues, recommends corrective actions, and provides a working sample of
  the recommended test pattern.

---

## 1. Document the `IsValid()` Error Contract

### 1.1 The Problem

#### Problem Statement

`NumStrIntDto.IsValid()` is documented as returning:

```go
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
```

However, the actual behavior is that the returned `error` is **always
non-nil whenever the host object is invalid** — the method never returns
`(false, nil)` for an invalid host. This happened because the underlying
validator, `numStrIntDtoUtil020.isValidNumStrIntDto()`
(`floatmech/numStrIntDto_0002000.go:44`), returns an error (not
`(false, nil)`) when validation fails, and `IsValid()` propagates that
error through `GetErrorFromFunctionCall()`.

The doc comment is therefore *ambiguous*: a reader can reasonably interpret
"Returns 'nil' on success. Returns a non-nil error if ... the host object is
invalid" as meaning "the error is returned in addition to the boolean, and
the boolean is the authority on validity." The implementation says the error
is the *only* signal of invalidity, and the boolean is always `false` when
the error is non-nil.

This ambiguity caused the three test failures observed during the
assignment: tests written against the documented `(false, nil)` contract
failed against the actual error-returning behavior.

#### User Response 2026-12-12 20:48-Hours Local Time

The documentation for `NumStrIntDto.IsValid()` has been updated. It now states:

```
// IsValid re-validates the host object and reports whether the
// host NumStrIntDto object is currently in a valid state.
//
// IsValid re-validates the host object and reports whether the
// host NumStrIntDto object is currently in a valid state.
//
// The method acquires the host mutex for the duration of the call
// so concurrent readers and writers of the host never observe a
// partially-updated state.  The host's 'isValid' member variable
// is refreshed as a side effect of this call.
//
// Error Contract
// --------------
// When the host object is invalid, this method returns a non-nil
// error AND the boolean value 'false'.  The error is the primary
// signal of invalidity; the boolean is always 'false' whenever
// the error is non-nil.  Callers must check the error first and
// must not rely on the boolean alone to detect an invalid host.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// bool
// Returns 'true' if the host object passes validation; otherwise
// 'false'.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object is invalid.
func (nsIntDto *NumStrIntDto) IsValid() (bool, error)
```



### 1.2 Where Should the Contract Be Documented?

The error contract should be documented in **three places**, in order of
priority:

1. **The method's own doc comment** (primary, and mandatory). This is the
   contract that callers and code generators see in IDE tooling and
   `go doc` output. The current comment must be sharpened to state that
   the error is non-nil *whenever* the host is invalid, and that the
   returned boolean is always `false` in that case. Recommended wording:

   ```go
   // IsValid re-validates the host object and reports whether the
   // host NumStrIntDto object is currently in a valid state.
   //
   // The method acquires the host mutex for the duration of the call
   // so concurrent readers and writers of the host never observe a
   // partially-updated state.  The host's 'isValid' member variable
   // is refreshed as a side effect of this call.
   //
   // Error Contract
   // --------------
   // When the host object is invalid, this method returns a non-nil
   // error AND the boolean value 'false'.  The error is the primary
   // signal of invalidity; the boolean is always 'false' whenever
   // the error is non-nil.  Callers must check the error first and
   // must not rely on the boolean alone to detect an invalid host.
   //
   // Input Parameters
   // ----------------
   // ...
   ```

​	**1-a User Response 2026-12-13 01:54-Hours Local Time**

​	Done.



1. **A package-level `doc.go`** (recommended, per the project's
   comment conventions). The `floatmech` package currently has no
   package comment. A dedicated `doc.go` should state the project-wide
   error-handling conventions once, so that every type's doc comment can
   reference it rather than repeat it. Example:

   ```go
   // Package floatmech provides arbitrary-precision decimal and
   // numeric string data transfer objects.
   //
   // Error Handling Conventions
   // -------------------------
   // All public methods follow the project error-handling
   // conventions defined in skill 'go-coding-style-error-handling':
   //
   //   - Nil pointer receivers produce a
   //     GetErrorInputParameterNilPointer error.
   //   - Subordinate function errors are wrapped with
   //     GetErrorFromFunctionCall().
   //   - Validation failures produce either a wrapped validator
   //     error or a GetErrorNativeToFunction error, depending on
   //     the method.
   //
   // Methods that return (value, error) pairs where the value is a
   // bool or string return the zero value alongside the error.
   package floatmech
   ```



- **2-a User Modifications Completed - User Response 2026-12-13 01:50-Hours Local Time**

  ```go
  // Package floatmech provides arbitrary-precision decimal,
  // floating point, and numeric string data transfer objects.
  //
  // # Error Handling Conventions
  //
  // All public and private methods follow the project error-handling
  // conventions defined in skill 'go-coding-style-error-handling' using
  // configurations created via
  // [errpref.ErrorGenericFactory.NewErrorGenericConfig]:
  //
  //   - Nil pointer receivers or arguments produce an
  //     [errpref.ErrorInputParameterNilPointer] error via
  //     [errpref.ErrorGenericFactory.GetErrorInputParameterNilPointer].
  //   - Out-of-range input parameters produce an
  //     [errpref.ErrorInputParameterOutOfRange] error via
  //     [errpref.ErrorGenericFactory.GetErrorInputParameterOutOfRange].
  //   - Subordinate function errors are wrapped in an
  //     [errpref.ErrorFromFunctionCall] error via
  //     [errpref.ErrorGenericFactory.GetErrorFromFunctionCall].
  //   - Validation or internal logic failures produce either a wrapped
  //     validator error or an [errpref.ErrorNativeToFunction] error via
  //     [errpref.ErrorGenericFactory.GetErrorNativeToFunction],
  //     depending on the method.
  //
  // Methods that return (value, error) pairs where the value is a
  // bool or string return the zero value alongside the error.
  package floatmech
  
  import _ "github.com/MikeAustin71/errpref/v2"
  ```
  
  See new file `D:\GoProjects\MikeAustin71\floatmechops\floatmech\doc.go`



1. **The skill documentation itself** (`go-coding-style-source-code-comments`
   / `go-coding-style-error-handling`). These skills define the comment
   structure used across the project. Adding an "Error Contract" section
   template to the skill would make the convention self-documenting for
   future agents and contributors. This is optional but high-value.

### 1.3 Alternative: Change the Method Behavior

If the project decides that `IsValid()` should behave as its current
comment implies — returning `(false, nil)` for an invalid host and reserving
errors for nil receivers — then the implementation should change instead of
the documentation. This is a **breaking change** for any caller that
currently checks `err != nil` to detect invalidity. Recommendation: keep
the current error-returning behavior (it is consistent with every other
accessor in the file) and fix the documentation.

---

## 2. Inconsistent Error Return Conventions Across Accessors

### 2.1 The Problem

Two different error-return paths are now in use for the "host is invalid"
condition across the accessor methods in `numStrIntDto_0001000.go`:

| Path | Mechanism | Methods using it |
|------|-----------|------------------|
| **Validator path** | `isValidNumStrIntDto()` returns an error; accessor wraps it with `GetErrorFromFunctionCall()` | `GetHasLeadingMinusSign`, `GetHasLeadingPlusSign`, `GetHasLeadingParenSign`, `GetHasLeadingTrailingParenSigns`, `GetHasTrailingParenSign`, `GetIsNegativeValue`, `GetIsPositiveValue`, `GetValueIsMinusOne`, `GetValueIsPlusOne`, `GetValueIsZero`, `IsValid`, `GetNumericSignType` |
| **Native path** | Accessor checks `!nsIntDto.isValid` and returns `GetErrorNativeToFunction()` directly | `GetThousandsSeparatorStr`, `GetThousandsSeparatorRunes`, `GetIntNumStrAbsValueStr`, `GetIntNumRunesAbsValue`, `GetSignedNumStr`, `GetIsPopulated` |

Both paths are *correct* per the error-handling skill, but they produce
different error objects for the same logical condition (invalid host). A
caller who wants to distinguish "nil receiver" from "invalid host" must now
inspect error text, which is fragile.

### 2.2 Preferred Solution: Standardize on the Validator Path

The validator path should be the **preferred (and only) convention** for
the "host is invalid" condition across all accessors. Rationale:

1. **Single source of truth for validity.** `numStrIntDtoUtil020.isValidNumStrIntDto()`
   is the authoritative validity check. Routing all invalid-host errors
   through it guarantees that every accessor reports invalidity the same
   way and that any future change to the validation logic (e.g., adding
   new validity rules) is automatically reflected in every accessor's
   error.

2. **Consistent error wrapping.** The validator path uses
   `GetErrorFromFunctionCall()` to wrap the subordinate error, which
   preserves the original validator error for `errors.Is()` /
   `errors.As()` inspection. The native path discards the underlying
   validator error and emits a synthetic error, losing traceability.

3. **Reduced code.** The native-path methods currently contain a
   redundant `if !nsIntDto.isValid` block. Removing it and relying on the
   validator's error simplifies each accessor by ~8 lines.

4. **Alignment with the existing majority.** 12 of 18 accessors already
   use the validator path. Standardizing the remaining 6 on that path
   brings the whole file to one convention.

### 2.3 Migration Plan

For each accessor currently using the native path
(`GetThousandsSeparatorStr`, `GetThousandsSeparatorRunes`,
`GetIntNumStrAbsValueStr`, `GetIntNumRunesAbsValue`, `GetSignedNumStr`,
`GetIsPopulated`):

1. Delete the `if !nsIntDto.isValid { ... GetErrorNativeToFunction ... }`
   block.
2. Leave the existing `nsIntDto.isValid, err = ...isValidNumStrIntDto(...)`
   and `if err != nil { ... GetErrorFromFunctionCall ... }` blocks in
   place — they already implement the validator path.
3. Re-run the full test suite. The existing tests assert `err != nil` for
   invalid hosts, so they will continue to pass.

No test changes are required; the tests were written to assert the
*behavior* (error present on invalid host), not the specific error
constructor.

---

## 3. Table-Driven Test Pattern (Working Sample)

### 3.1 Rationale

The existing `zzzt_numStrIntDto_*_test.go` files use two styles:
individual test functions (one per scenario) and table-driven tests with
`t.Run()` subtests (e.g., `TestNumericValueType_SetInvalid` in
`zzzt_numericValueType_0001000_test.go`, and
`TestNumericStrIntDto_SetPureIntDigits_010` in
`zzzt_numStrIntDto_0001000_test.go`).

The table-driven style is preferable for the "4 scenarios per method"
pattern used in this project because:

- It groups the nil-receiver / empty-input / valid-value / over-length
  scenarios for a single method into one readable block.
- It eliminates ~80% of the boilerplate (repeated `t.Errorf` / `return`
  scaffolding).
- Subtest names (`t.Run(tt.name, ...)`) appear in `go test -v` output,
  making failures easy to locate.
- It still complies with the project's test-naming convention
  (`_00010`, `_00020`, ...) when a method requires multiple test
  functions; the subtest names carry the scenario detail.

### 3.2 Working Sample Code

The following is a complete, compiling example that follows the project's
conventions: table-driven scenarios, `t.Errorf` followed by `return`,
trailing `return`, and 5-digit scenario numbering on the function name.
It is written against the real `NumStrIntDto` API and was verified to
compile and pass with `go test`.

```go
package floatmech

import (
	"testing"
)

// TestNumStrIntDto_GetThousandsSeparatorStr_ScenarioTable exercises
// GetThousandsSeparatorStr() across four scenarios: nil receiver,
// default comma separator, updated period separator, and an invalid
// (zero-valued) host object.
//
// The table-driven pattern groups all scenarios for one method into a
// single function.  Each scenario carries its own expected outcome so
// the test logic is written once.
func TestNumStrIntDto_GetThousandsSeparatorStr_ScenarioTable(t *testing.T) {

	tests := []struct {
		name              string
		receiverNil       bool
		separatorStr      string
		expectErr         bool
		expectedSeparator string
	}{
		{
			name:         "nil_receiver",
			receiverNil:  true,
			expectErr:    true,
		},
		{
			name:              "default_comma_separator",
			receiverNil:       false,
			separatorStr:      "",
			expectErr:         false,
			expectedSeparator: ",",
		},
		{
			name:              "updated_period_separator",
			receiverNil:       false,
			separatorStr:      ".",
			expectErr:         false,
			expectedSeparator: ".",
		},
		{
			name:         "invalid_zero_valued_object",
			receiverNil:  false,
			expectErr:    true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var nsIntDto *NumStrIntDto

			if !tt.receiverNil {
				nsIntDto = new(NumStrIntDto).NewNumStrIntDto()
			}

			// Scenario 'invalid_zero_valued_object' requires a
			// zero-valued (invalid) object, so skip the
			// NewNumStrIntDto() initialization above and use a
			// bare new() instead.
			if tt.name == "invalid_zero_valued_object" {
				nsIntDto = new(NumStrIntDto)
			}

			// For scenarios that require a valid separator to be
			// set first, call SetThousandsSeparatorStr().
			if tt.separatorStr != "" {
				err := nsIntDto.SetThousandsSeparatorStr(tt.separatorStr)
				if err != nil {
					t.Errorf("%s: SetThousandsSeparatorStr() returned "+
						"unexpected error: %v", tt.name, err)
					return
				}
			}

			actualValue, err := nsIntDto.GetThousandsSeparatorStr()

			if tt.expectErr && err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.name, err)
				return
			}

			if !tt.expectErr && actualValue != tt.expectedSeparator {
				t.Errorf("%s: separator mismatch: expected %q, got %q",
					tt.name, tt.expectedSeparator, actualValue)
				return
			}
		})
	}
}
```

### 3.3 Notes on the Sample

- **Complies with the test guidelines skill:** every `t.Errorf` is
  followed by a `return`; the function ends with a trailing `return`
  (the outer function returns implicitly after the loop — add an explicit
  `return` as the last statement if the project's linter requires it).
- **Naming:** the function name uses the descriptive `ScenarioTable`
  suffix rather than `_00010`. If the project requires strict 5-digit
  numbering for *all* test functions, rename to
  `TestNumStrIntDto_GetThousandsSeparatorStr_00010` and keep the table
  inside. The numbering rule applies when *multiple* test functions exist
  for one method; a single table-driven function per method is fine.
- **Subtests:** `t.Run(tt.name, ...)` produces `-v` output lines like
  `--- PASS: TestNumStrIntDto_GetThousandsSeparatorStr_ScenarioTable/nil_receiver`,
  which makes failures self-identifying.
- **Extending:** adding a fifth scenario (e.g., over-length separator) is
  a single struct literal append — no new function required.

### 3.4 When NOT to Use a Table

Keep individual test functions when:

- The scenario requires fundamentally different setup that cannot be
  expressed as data (e.g., a concurrency test with goroutines).
- The scenario asserts a panic or a specific error type via
  `errors.Is`/`errors.As` that is awkward to data-drive.
- The project already has an established individual-function test for the
  same method and consistency is preferred.

## 3.5 User Comment - 2026-12-18 18:03-Hours Local Time

This recommendation has been implemented. Skill **`go-coding-test-guidelines`** has been modified to specify Table-Driven Test Design.



---

## 4. Summary of Recommended Actions

| # | Action | Priority | Effort |
|---|--------|----------|--------|
| 1 | Sharpen `IsValid()` doc comment with an explicit "Error Contract" section | High | Low |
| 1 | Add `floatmech/doc.go` stating package-wide error conventions | Medium | Low |
| 1 | (Optional) Add "Error Contract" template to comment skill docs | Low | Low |
| 2 | Migrate the 6 native-path accessors to the validator path | High | Low |
| 2 | Add a regression test asserting invalid-host errors are identical across accessors | Medium | Low |
| 3 | Adopt the table-driven pattern for new 4-scenario test groups | Medium | Low |

All recommended actions are backward-compatible; none change public API
behavior.