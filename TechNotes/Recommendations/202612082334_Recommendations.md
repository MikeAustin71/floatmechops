# Recommendations Report

**Project:** floatmechops
**Date:** 2026-12-08
**Scope:** Error handling remediation of the `NumStrIntDto` file family
(`numStrIntDto_0001000.go` through `numStrIntDto_0005000.go`), including
latent bug fixes discovered during the rewrite.

---

## 1. Remediate Remaining Sibling Files with Identical Violations

The error handling violations corrected in the `NumStrIntDto` file family
are replicated, near-verbatim, in several sibling type families in the
`floatmech` package:

| File | Violations Observed |
| ---- | ------------------- |
| `numStrFracDto_0001000.go` | Raw `errors.New` / `fmt.Errorf`; discarded error via `_ =` in `NewNumStrFracDto()`; silently swallowed validation error in `Clone()` |
| `numStrFloatDto_0001000.go` | Raw `errors.New` / `fmt.Errorf` |
| `numStrFloatDto_0002000.go` | Raw `errors.New` / `fmt.Errorf` throughout normalization logic |
| `numStrFloatDto_0003000.go` | Raw `errors.New` / `fmt.Errorf` throughout |
| `fracStrElementFloatDto_0001000.go` | Raw `errors.New`, including `errors.New(fmt.Sprintf(...))` anti-pattern |
| `fracStrElementFloatDto_0002000.go` | Raw `errors.New` |
| `intStrElementFloatDto_0001000.go` | Raw `errors.New`, including `errors.New(fmt.Sprintf(...))` anti-pattern |
| `intStrElementFloatDto_0002000.go` | Raw `errors.New` |
| `numericSignType_0001000.go` | Raw `errors.New` in `CopyIn()` / `CopyOut()` |
| `numericValueType_0001000.go` | Raw `errors.New` in `CopyIn()` / `CopyOut()` |

### Recommended Action

Apply the same remediation pattern used for the `NumStrIntDto` family:

1. Initialize `ePref.ErrorGenericFactory` via `NewErrorGenericConfig()` at
   the top of every method that returns errors.
2. Replace all raw `errors.New()` / `fmt.Errorf()` calls with the
   appropriate factory method:
   - `GetErrorInputParameterNilPointer` for nil receivers/parameters.
   - `GetErrorInputParameterOutOfRange` for empty strings, empty rune
     slices, and over-length slices.
   - `GetErrorNativeToFunction` for internal logic failures.
   - `GetErrorFromFunctionCall` for wrapping subordinate errors.
3. Remove `errors.New(fmt.Sprintf(...))` constructs, which are flagged by
   `go vet`-adjacent linting as indirect formatting; use the factory's
   out-of-range or native-to-function methods instead.
4. Add structured source code comments per the `go-coding-style-source-code-comments`
   standard (type comments plus Input/Return Parameters sections, lines no
   longer than 70 characters).

**Effort estimate:** one task assignment per DTO family (roughly 3-5 files
each), following the exact template established in the completed
`numStrIntDto` remediation.

---

## 2. Clone() Semantics

### 2.1 Problem Statement

`Clone()` methods on the DTO types (`NumStrIntDto`, `NumStrFracDto`, and
their future siblings) have no error return value, yet internally invoke
validation utilities (`isValidNumStrIntDto()`, `isValidNumStrFracDto()`)
that can fail. The current design **silently discards** that failure:

```go
isValid, _ := new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

nsIntDto.isValid = isValid

if !nsIntDto.isValid {
    return newNumStrIntDto // returns a valid-but-empty clone; error is lost
}
```

This creates an ambiguous contract for callers:

- A returned clone may be a legitimate deep copy **or** an empty
  zero-valued object, with no way for the caller to distinguish the two
  cases.
- Callers who need to know whether the host was valid before cloning
  must redundantly call `IsValid()` separately, which acquires the host
  mutex a second time.
- The silent discard violates the project's core error handling rule that
  errors must never be discarded with the blank identifier.

### 2.2 Recommended Architecture: `Clone()` and `CloneOnError()`

Retain the existing `Clone()` signature (callers depend on it and the
nil-receiver-tolerant behavior is intentional), and introduce a companion
method `CloneOnError()` that surfaces the validation result. Both methods
share a single private implementation so the deep-copy logic exists exactly
once.

#### Method Signatures

```go
// Clone returns a deep copy of the host NumStrIntDto object.
//
// The method is nil receiver tolerant and never returns an error.
// When the host is nil or invalid, an empty, invalid-state
// object is returned.  Callers requiring the validation outcome
// should use CloneOnError() instead.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// A newly allocated deep copy of the host object, owned
// exclusively by the caller.
func (nsIntDto *NumStrIntDto) Clone() *NumStrIntDto

// CloneOnError returns a deep copy of the host NumStrIntDto object
// together with any error produced while re-validating the host
// before the copy.
//
// The method is nil receiver tolerant: calling it on a nil pointer
// receiver returns an empty object and a non-nil error rather than
// panicking.
//
// Input Parameters
// ----------------
//
// # None
//
// Return Parameters
// -----------------
//
// *NumStrIntDto
// A newly allocated deep copy of the host object, owned
// exclusively by the caller.  On error, returns an object in
// an invalid state.
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil or if the host object fails
// re-validation prior to the deep copy.
func (nsIntDto *NumStrIntDto) CloneOnError() (*NumStrIntDto, error)
```

#### Shared Private Implementation

Place the deep-copy body in one private utility method so the two public
methods cannot diverge:

```go
// cloneInto deep-copies the host object's member variables into the
// destination object provided by the caller.  The host mutex is
// acquired for the duration of the copy so concurrent readers and
// writers never observe a partially-copied state.
//
// Input Parameters
// ----------------
//
// dest *NumStrIntDto
// The caller-owned destination object receiving the deep copy.
// Must be a non-nil pointer.
//
// Return Parameters
// -----------------
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if the destination is nil, or if
// the host fails re-validation prior to the copy.
// Original function signature
//func (nsIntDto *NumStrIntDto) cloneInto(dest *NumStrIntDto) error
// User Suggested function signature
func (nsIntDto *NumStrIntDto) cloneInto(source *NumStrIntDto, dest *NumStrIntDto) error
```

`Clone()` becomes a thin wrapper that discards nothing silently but has
a defined contract:

```go
func (nsIntDto *NumStrIntDto) Clone() *NumStrIntDto {

    newNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

    // _ = nsIntDto.cloneInto(newNumStrIntDto) // deliberate, documented
    // User suggested change
    _ = nsIntDto.cloneInto(nsIntDto, newNumStrIntDto) // deliberate, documented

    return newNumStrIntDto
}
```

Note: the blank-identifier discard in `Clone()` is acceptable **only** when
(1) the method's documented contract explicitly states that failure yields
an empty invalid-state object, and (2) `CloneOnError()` exists as the
error-aware alternative. This mirrors the standard `CopyIn`/`CopyOut`
pattern already used elsewhere in the package.

`CloneOnError()` propagates everything:

```go
func (nsIntDto *NumStrIntDto) CloneOnError() (*NumStrIntDto, error) {

    errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
        "numStrIntDto_0001000.go",
        "NumStrIntDto",
        "CloneOnError()")

    newNumStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

    if nsIntDto == nil {
        return newNumStrIntDto, errGenericCfg.GetErrorInputParameterNilPointer(
            "nsIntDto", "", "", "",
            "Invalid method pointer receiver",
            "Error: Pointer receiver is 'nil'")
    }

    err := nsIntDto.cloneInto(newNumStrIntDto)

    if err != nil {
        return newNumStrIntDto, err
    }

    return newNumStrIntDto, nil
}
```

#### Architectural Rules

1. **Single source of truth.** All deep-copy logic lives in
   `cloneInto()`; public methods contain zero copy logic.
2. **Lock ordering is fixed.** The host mutex is always acquired first,
   followed by any destination mutex (which is caller-owned and
   uncontended at clone time). Never invert this order or lock cycles
   become possible.
3. **Nil-receiver tolerance is uniform.** Both `Clone()` and
   `CloneOnError()` return an empty valid-contract object for a nil
   receiver; only `CloneOnError()` reports the nil condition via error.
4. **File placement.** Add `cloneInto()` to the top-level file
   `numStrIntDto_0001000.go` alongside `Clone()`; no new file is
   required. If the private copy logic grows beyond approximately
   100 lines, extract it into a supporting utility file using the
   project's file naming convention, e.g.
   `numStrIntDto_0006000.go`, and follow the
   `go-project-structure` skill for placement.
5. **Test coverage.** Add tests in
   `floatmech/zzzt_numStrIntDto_0001000_test.go` covering:
   - `Clone()` on nil receiver returns a non-nil invalid-state object.
   - `Clone()` on valid host equals `CloneOnError()` output.
   - `CloneOnError()` on nil receiver returns non-nil error of the
     errpref nil-pointer type.
   - `CloneOnError()` on an invalid host returns a non-nil error.
   - Mutating the clone's rune slice does not affect the host
     (deep-copy verification).

#### Rollout

Apply the identical three-method pattern (`Clone`, `CloneOnError`,
`cloneInto`) to every DTO type exposing `Clone()`:
`NumStrIntDto`, `NumStrFracDto`, and any future `NumStrFloatDto` /
`DecimalFloat` clone surfaces. Doing so in a single pass keeps the public
API symmetrical across the package.

---

## 3. Normalize Line Endings and Add Formatting CI

`gofmt -l` currently flags the majority of package files, including the
remediated files, most likely because of CRLF line endings. Recommended
actions:

1. Run `gofmt -w` across the repository once, as a dedicated commit
   isolated from logic changes, so history remains bisectable.
2. Add a `.gitattributes` entry (e.g. `*.go text eol=lf`) to keep
   future checkouts consistent.
3. Add a CI step (or a local pre-commit hook) running
   `gofmt -l .` and `go vet ./...`, failing the build on any output.
4. Consider `go test ./...` in the same CI gate; the package currently
   passes.

---

## 4. Sweep for Dead Code and Redundant Validation

During the remediation of `numStrIntDto_0005000.go`, a duplicate
empty-string check and an unused length variable were removed. Equivalent
dead code exists in the float DTO parser chain
(`numStrFloatDto_0002000.go`, `numStrFloatDto_0003000.go`). Recommended
actions:

1. Grep for `goto` statements; each occurrence indicates an
   error-flow antipattern warranting the direct-return conversion used
   in the completed remediation.
2. Grep for `errors.New(fmt.Sprintf(` and replace with errpref factory
   calls.
3. Grep for `_ =` blank-identifier error discards; each must either be
   converted to explicit handling or justified in a source code comment
   (as done for the intentional discards in `Clone()` and
   `NewNumStrIntDto()`).
4. Verify slice allocations precede indexed writes (the
   `Clone()` out-of-range panic fixed during this task was of exactly
   this class).

---

## Summary Table

| # | Recommendation | Priority | Effort |
| - | -------------- | -------- | ------ |
| 1 | Remediate sibling DTO families for errpref conventions | High | 4-6 task assignments |
| 2 | Adopt `Clone()` / `CloneOnError()` / `cloneInto()` architecture | High | 1 task per DTO type |
| 3 | Normalize line endings; add gofmt/vet CI gate | Medium | 1 commit + CI config |
| 4 | Dead-code and antipattern sweep (`goto`, `_ =`, mis-sized slices) | Medium | 1-2 task assignments |