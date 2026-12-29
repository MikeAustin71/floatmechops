# Centralized Mutex Locking Management Plan

**Date:** 2026-12-29  
**Author:** Kilo Code Assistant  
**Status:** Implementation Plan  
**Target Go Version:** 1.27+

---

## Executive Summary

This plan proposes centralizing the mutex pair-locking and unlocking logic currently duplicated across multiple utility types in the `floatmech` package. By leveraging Go 1.27 generics, a single generic utility type will replace the parallel utility types (`numStrIntDtoUtil070`, `numStrNumSymbolDtoUtil070`, `numStrFloatDtoUtil070`, `numStrFracDtoUtil070`, etc.), reducing code duplication while improving maintainability and reducing potential for errors.

---

## Current State Analysis

### Existing Utility Types

The following utility types currently perform identical structural work:

1. **`numStrIntDtoUtil070`** - Located in `numStrIntDto_0007000.go`
   - Methods: `lockPairNumStrIntDtoTypes()`, `unlockPairNumStrIntDtoTypes()`
   
2. **`numStrNumSymbolDtoUtil030`** - Located in `numStrNumSymbolDto_0003000.go`
   - Methods: `lockPairNumStrNumSymbolDtoTypes()`, `unlockPairNumStrNumSymbolDtoTypes()`

3. **`numStrFloatDtoUtil070`** - Located in `numStrFloatDto_0007000.go`
   - Methods: `lockPairNumStrFloatDtoTypes()`, `unlockPairNumStrFloatDtoTypes()`

4. **`numStrFracDtoUtil070`** - Located in `numStrFracDto_0007000.go`
   - Methods: `lockPairNumStrFracDtoTypes()`, `unlockPairNumStrFracDtoTypes()`

### Common Pattern

All utility types follow an identical structural pattern:

```go
type dtoUtil070 struct{}

func (util070 *dtoUtil070) lockPairDtoTypes(a *DtoType, b *DtoType) error {
    // 1. Validate receiver is not nil
    // 2. Validate parameter 'a' is not nil
    // 3. Validate parameter 'b' is not nil
    // 4. Call lockOpsFloatMechMutex.lockOrderedFloatMechMutexPair(&a.mu, &b.mu)
    // 5. Handle errors with errpref
}

func (util070 *dtoUtil070) unlockPairDtoTypes(a *DtoType, b *DtoType) error {
    // 1. Validate receiver is not nil
    // 2. Validate parameter 'a' is not nil
    // 3. Validate parameter 'b' is not nil
    // 4. Call lockOpsFloatMechMutex.unlockOrderedFloatMechMutexPair(&a.mu, &b.mu)
    // 5. Handle errors with errpref
}
```

### Underlying Infrastructure

The foundation type **`lockOpsFloatMechMutex`** (located in `lockOpsFloatMechMutex_0001000.go`) already provides:
- `lockOrderedFloatMechMutexPair(a *orderedFloatMechMutex, b *orderedFloatMechMutex) error`
- `unlockOrderedFloatMechMutexPair(a *orderedFloatMechMutex, b *orderedFloatMechMutex) error`

These methods implement deadlock-free ordered locking using `lockID()` comparisons.

---

## Proposed Solution: Generic Mutex Pair Operations

### Architecture Overview

Create a single generic utility type that can handle any DTO type with an `orderedFloatMechMutex` field. This eliminates the need for type-specific wrapper types.

### Generic Type Design

#### 1. Type Constraint Definition

Define a constraint interface that captures the essential requirement: the type must have an `orderedFloatMechMutex` field named `mu`.

```go
// mutexLockedType defines a constraint for types that contain
// an orderedFloatMechMutex field for concurrent access control.
type mutexLockedType interface {
    ~struct{ mu orderedFloatMechMutex }
}
```

**Note:** Go's structural typing and type inference capabilities will allow this to work with any struct containing a `mu` field of type `orderedFloatMechMutex`.

#### 2. Generic Utility Type

```go
// mutexPairLockOps provides centralized generic mutex pair
// locking and unlocking operations for any type satisfying
// the mutexLockedType constraint.
//
// This generic utility replaces the need for type-specific
// utility types such as numStrIntDtoUtil070, 
// numStrNumSymbolDtoUtil030, etc.
type mutexPairLockOps[T any] struct{}

// lockPair acquires the mutexes of two objects in globally
// consistent lock order so deadlock conditions are eliminated.
//
// # Type Parameters
//
// T - Any struct type containing a field 'mu' of type
//     orderedFloatMechMutex
//
// # Input Parameters
//
// a *T
// Pointer to the first object whose mutex will be locked.
// This parameter must be a non-nil pointer.
//
// b *T
// Pointer to the second object whose mutex will be locked.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the lock operation fails.
func (m *mutexPairLockOps[T]) lockPair(a *T, b *T) error {
    errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
        "mutexPairLockOps_0001000.go",
        "mutexPairLockOps",
        "lockPair()")

    if m == nil {
        return errGenericCfg.GetErrorInputParameterNilPointer(
            "m", "", "", "",
            "Invalid method pointer receiver",
            "Error: Pointer receiver 'm' is 'nil'")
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

    // Extract mutex pointers from generic type using reflection
    aVal := reflect.ValueOf(a).Elem()
    bVal := reflect.ValueOf(b).Elem()
    
    aMuField := aVal.FieldByName("mu")
    bMuField := bVal.FieldByName("mu")
    
    if !aMuField.IsValid() || !bMuField.IsValid() {
        return errGenericCfg.GetErrorNativeToFunction(
            "a", "b", "", "",
            "Type constraint violation",
            "Error: Type T does not contain a 'mu' field of type orderedFloatMechMutex")
    }
    
    aMu := (*orderedFloatMechMutex)(unsafe.Pointer(aMuField.UnsafeAddr()))
    bMu := (*orderedFloatMechMutex)(unsafe.Pointer(bMuField.UnsafeAddr()))

    err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(aMu, bMu)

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

// unlockPair releases the mutexes acquired by lockPair()
// in the exact reverse order of acquisition.
//
// This helper must only be called after a successful call to
// lockPair() with the same two object pointers.
//
// # Type Parameters
//
// T - Any struct type containing a field 'mu' of type
//     orderedFloatMechMutex
//
// # Input Parameters
//
// a *T
// Pointer to the first object whose mutex will be unlocked.
// This parameter must be a non-nil pointer.
//
// b *T
// Pointer to the second object whose mutex will be unlocked.
// This parameter must be a non-nil pointer.
//
// # Return Parameters
//
// error
// Returns 'nil' on success.  Returns a non-nil error if the
// pointer receiver is nil, if either input object is a nil
// pointer, or if the unlock operation fails.
func (m *mutexPairLockOps[T]) unlockPair(a *T, b *T) error {
    errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
        "mutexPairLockOps_0001000.go",
        "mutexPairLockOps",
        "unlockPair()")

    if m == nil {
        return errGenericCfg.GetErrorInputParameterNilPointer(
            "m", "", "", "",
            "Invalid method pointer receiver",
            "Error: Pointer receiver 'm' is 'nil'")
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

    // Extract mutex pointers from generic type using reflection
    aVal := reflect.ValueOf(a).Elem()
    bVal := reflect.ValueOf(b).Elem()
    
    aMuField := aVal.FieldByName("mu")
    bMuField := bVal.FieldByName("mu")
    
    if !aMuField.IsValid() || !bMuField.IsValid() {
        return errGenericCfg.GetErrorNativeToFunction(
            "a", "b", "", "",
            "Type constraint violation",
            "Error: Type T does not contain a 'mu' field of type orderedFloatMechMutex")
    }
    
    aMu := (*orderedFloatMechMutex)(unsafe.Pointer(aMuField.UnsafeAddr()))
    bMu := (*orderedFloatMechMutex)(unsafe.Pointer(bMuField.UnsafeAddr()))

    err := new(lockOpsFloatMechMutex).unlockOrderedFloatMechMutexPair(aMu, bMu)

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

---

## Implementation Strategy

### Phase 1: Create Generic Utility Type

**File:** `mutexPairLockOps_0001000.go`

1. Create the generic type `mutexPairLockOps[T any]`
2. Implement `lockPair()` method
3. Implement `unlockPair()` method
4. Run `gofmt -w` on the new file
5. Run `go vet` to verify correctness

### Phase 2: Refactor Existing Utility Types

For each existing utility type, replace the implementation to delegate to the generic utility:

#### 2.1 Refactor `numStrIntDtoUtil070`

**File:** `numStrIntDto_0007000.go`

Replace:
```go
type numStrIntDtoUtil070 struct{}
```

With type alias:
```go
// numStrIntDtoUtil070 provides backward-compatible access to
// centralized mutex pair locking operations for NumStrIntDto.
type numStrIntDtoUtil070 = mutexPairLockOps[NumStrIntDto]
```

Update method calls:
```go
func (nsiDtoUtil070 *numStrIntDtoUtil070) lockPairNumStrIntDtoTypes(
    a *NumStrIntDto, b *NumStrIntDto) error {
    
    // Delegate to generic implementation
    err := nsiDtoUtil070.lockPair(a, b)
    
    // Wrap error with type-specific context if needed
    if err != nil {
        errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
            "numStrIntDto_0007000.go",
            "numStrIntDtoUtil070",
            "lockPairNumStrIntDtoTypes()")
        return errGenericCfg.GetErrorFromFunctionCall(
            "mutexPairLockOps",
            "lockPair()",
            "",
            "",
            err)
    }
    
    return nil
}
```

#### 2.2 Repeat for Other Utility Types

Apply the same refactoring pattern to:
- `numStrNumSymbolDtoUtil030`
- `numStrFloatDtoUtil070`
- `numStrFracDtoUtil070`
- Any other parallel utility types discovered

### Phase 3: Migration and Testing

1. **Compile-time verification:** Run `go build ./...` to ensure all type substitutions are valid
2. **Unit tests:** Run existing test suite to verify no regressions
3. **Race detector tests:** Run `go test -race` with various GOMAXPROCS settings
4. **Benchmarking:** Compare performance before and after refactoring
5. **Code review:** Verify that error messages remain clear and actionable

---

## Sample Code: Usage Examples

### Example 1: Lock Pair for NumStrIntDto

```go
// Before refactoring:
util070 := new(numStrIntDtoUtil070)
err := util070.lockPairNumStrIntDtoTypes(a, b)

// After refactoring:
util070 := new(numStrIntDtoUtil070) // Still works via type alias
err := util070.lockPair(a, b)        // Generic method name
```

### Example 2: Direct Use of Generic Type

```go
// For new code, use the generic type directly:
lockOps := new(mutexPairLockOps[NumStrIntDto])
err := lockOps.lockPair(a, b)
if err != nil {
    // Handle error
}
defer func() {
    unlockErr := lockOps.unlockPair(a, b)
    // Handle unlock error
}()
```

### Example 3: Working with Multiple Types

```go
// Single generic instance can handle any mutex-locked type:
intLockOps := new(mutexPairLockOps[NumStrIntDto])
fracLockOps := new(mutexPairLockOps[NumStrFracDto])
floatLockOps := new(mutexPairLockOps[NumStrFloatDto])

// Lock pairs for different types
err1 := intLockOps.lockPair(intA, intB)
err2 := fracLockOps.lockPair(fracA, fracB)
err3 := floatLockOps.lockPair(floatA, floatB)
```

---

## Risks and Mitigation Strategies

### Risk 1: Reflection Overhead

**Risk:** Using `reflect` to extract the `mu` field introduces runtime overhead that could impact high-frequency operations.

**Impact:** Potential performance degradation in lock-intensive code paths.

**Mitigation:**
1. **Benchmark before and after:** Measure the performance impact using `go test -bench`
2. **Inline caching:** Cache the field offset if the same type is used repeatedly
3. **Alternative approach:** If performance is critical, consider using a code generation approach instead of reflection
4. **Fallback strategy:** Retain type-specific wrappers as thin facades over the generic implementation

**Performance Consideration:**
```go
// Optimized version with field offset caching
type mutexPairLockOps[T any] struct {
    muFieldOffset sync.OnceValues[uintptr]
}

func (m *mutexPairLockOps[T]) getMuFieldOffset() uintptr {
    m.muFieldOffset.Do(func() {
        var zero T
        m.muFieldOffset = unsafe.Offsetof(zero.mu)
    })
    return m.muFieldOffset()
}
```

### Risk 2: Type Safety and Compile-Time Guarantees

**Risk:** The generic approach relies on runtime checks (via reflection) to verify that type T has a `mu` field. Errors may only surface at runtime rather than compile time.

**Impact:** Potential for late failure discovery and harder debugging.

**Mitigation:**
1. **Strong type constraints:** Define clear constraints and document requirements
2. **Comprehensive testing:** Add compile-time assertion tests for all supported types
3. **Clear error messages:** Ensure reflection errors provide actionable information
4. **Type constraint validation:** Add validation helpers that can be called at initialization

```go
// Compile-time type validation helper
func validateMutexLockedType[T any]() error {
    var zero T
    muField := reflect.ValueOf(&zero).Elem().FieldByName("mu")
    if !muField.IsValid() {
        return fmt.Errorf("type %T does not contain 'mu' field", zero)
    }
    muType := muField.Type()
    if muType != reflect.TypeOf(orderedFloatMechMutex{}) {
        return fmt.Errorf("'mu' field has type %T, expected orderedFloatMechMutex", muField.Interface())
    }
    return nil
}

// Usage in initialization or tests:
func init() {
    if err := validateMutexLockedType[NumStrIntDto](); err != nil {
        panic(err)
    }
}
```

### Risk 3: Backward Compatibility

**Risk:** Refactoring may break existing code that depends on specific method signatures or error messages.

**Impact:** Potential breaking changes for consumers of the package.

**Mitigation:**
1. **Type aliases:** Use Go type aliases to maintain backward-compatible type names
2. **Wrapper methods:** Retain type-specific method names as thin wrappers
3. **Deprecation warnings:** Mark old methods as deprecated with clear migration paths
4. **Gradual migration:** Allow both old and new APIs to coexist during transition period
5. **Semantic versioning:** Follow semantic versioning for any public API changes

### Risk 4: unsafe.Pointer Usage

**Risk:** Using `unsafe.Pointer` to extract field addresses introduces safety concerns and may violate Go's safety guarantees.

**Impact:** Potential for undefined behavior or security vulnerabilities.

**Mitigation:**
1. **Strict encapsulation:** Isolate all unsafe operations within the generic utility type
2. **Comprehensive testing:** Extensive testing with race detector and memory sanitizer
3. **Code review:** Require expert review of all unsafe.Pointer usage
4. **Documentation:** Clearly document the unsafe operations and their safety properties
5. **Alternative approaches:** Investigate pure-Go alternatives if performance permits

**Alternative: Interface-Based Approach (No unsafe)**

If unsafe.Pointer concerns outweigh performance benefits, consider this approach:

```go
// MutexProvider interface approach - no unsafe needed
type MutexProvider interface {
    getMutex() *orderedFloatMechMutex
}

type mutexPairLockOps[T MutexProvider] struct{}

func (m *mutexPairLockOps[T]) lockPair(a T, b T) error {
    // Extract mutex using interface method
    aMu := a.getMutex()
    bMu := b.getMutex()
    
    return new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(aMu, bMu)
}
```

This requires adding a `getMutex()` method to each DTO type but eliminates unsafe operations entirely.

### Risk 5: High-Volume Call Traffic

**Risk:** Centralized locking methods may be subjected to high-volume calls, creating contention or bottlenecks.

**Impact:** Potential performance degradation under heavy concurrent load.

**Mitigation:**
1. **Load testing:** Conduct comprehensive load testing with realistic traffic patterns
2. **Profiling:** Use `pprof` to identify hot spots and optimize
3. **Sharding:** If contention is severe, consider sharding lock operations by type or thread
4. **Monitoring:** Add metrics to track lock contention and performance
5. **Gradual rollout:** Deploy changes gradually with monitoring and rollback capability

**Performance Optimization Example:**
```go
// Pool of utility instances to reduce allocation overhead
var mutexPairLockOpsPool = sync.Pool{
    New: func() any {
        return new(mutexPairLockOps[any])
    },
}

func withLockPairOps[T any](a *T, b *T, fn func() error) error {
    ops := mutexPairLockOpsPool.Get().(*mutexPairLockOps[T])
    defer func() {
        mutexPairLockOpsPool.Put(ops)
    }()
    
    err := ops.lockPair(a, b)
    if err != nil {
        return err
    }
    defer ops.unlockPair(a, b)
    
    return fn()
}
```

---

## Operational Benefits

### 1. Reduced Code Duplication

**Current State:**
- 4+ parallel utility types performing identical operations
- ~600 lines of duplicated code (estimated)
- Maintenance burden: changes must be applied to all types

**After Refactoring:**
- 1 generic utility type serving all types
- ~150 lines of generic code + thin type aliases
- Maintenance burden: single point of change

**Quantified Benefit:**
- **Code reduction:** ~75% reduction in lock/unlock utility code
- **Maintenance effort:** Single implementation to test and maintain
- **Bug fix efficiency:** Fixes apply to all types simultaneously

### 2. Improved Consistency

**Current State:**
- Each utility type independently implements validation and error handling
- Potential for subtle inconsistencies in error messages or behavior
- Risk of divergent implementations over time

**After Refactoring:**
- Single implementation ensures consistent behavior across all types
- Uniform error messages and validation logic
- Guaranteed behavioral consistency

### 3. Enhanced Maintainability

**Current State:**
- Adding new DTO types requires creating new utility types
- Boilerplate code for each new type
- Risk of copy-paste errors

**After Refactoring:**
- Adding new DTO types requires zero additional lock utility code
- Type aliases provide backward compatibility with minimal effort
- Reduced risk of implementation errors

### 4. Better Type Safety (with constraints)

**Current State:**
- No compile-time enforcement that utility types match their DTO types
- Errors discovered at runtime or during testing

**After Refactoring:**
- Generic type constraints provide compile-time type checking
- Type-safe access to mutex fields
- Reduced runtime errors

### 5. Performance Characteristics

**Current State:**
- Direct field access (no reflection overhead)
- Optimal performance for lock operations

**After Refactoring:**
- Potential reflection overhead (mitigated through optimization)
- With proper optimization, performance should be comparable
- Reduced memory footprint from code deduplication

**Performance Testing Plan:**
```bash
# Benchmark before refactoring
go test -bench=LockUnlock -benchmem -count=10 > baseline.txt

# Benchmark after refactoring
go test -bench=LockUnlock -benchmem -count=10 > refactored.txt

# Compare results
# Look for < 5% performance degradation as acceptable threshold
```

---

## Implementation Timeline

### Week 1: Preparation and Generic Type Development

- [ ] Create `mutexPairLockOps_0001000.go` with generic implementation
- [ ] Run `gofmt -w` and `go vet`
- [ ] Create unit tests for generic type
- [ ] Run full test suite with race detector
- [ ] Performance baseline benchmarking

### Week 2: Refactoring and Migration

- [ ] Refactor `numStrIntDtoUtil070` to use type alias
- [ ] Refactor `numStrNumSymbolDtoUtil030` to use type alias
- [ ] Refactor `numStrFloatDtoUtil070` to use type alias
- [ ] Refactor `numStrFracDtoUtil070` to use type alias
- [ ] Update all call sites if necessary
- [ ] Run full test suite after each refactoring

### Week 3: Validation and Optimization

- [ ] Comprehensive performance testing
- [ ] Implement optimizations if needed (field offset caching, pooling)
- [ ] Code review and documentation
- [ ] Update after action reports
- [ ] Create migration guide for any breaking changes

### Week 4: Deployment and Monitoring

- [ ] Deploy to development environment
- [ ] Monitor performance and error rates
- [ ] Gather feedback from users
- [ ] Deploy to production (gradual rollout)
- [ ] Post-deployment monitoring and validation

---

## Testing Strategy

### 1. Unit Tests

Create comprehensive unit tests for the generic utility type:

**File:** `zzzt_mutexPairLockOps_0001000_test.go`

```go
package floatmech

import (
    "sync"
    "testing"
)

// Test mutex pair locking with different types
func TestMutexPairLockOps_NumStrIntDto(t *testing.T) {
    lockOps := new(mutexPairLockOps[NumStrIntDto])
    
    a := new(NumStrIntDto)
    b := new(NumStrIntDto)
    
    // Test lock/unlock cycle
    err := lockOps.lockPair(a, b)
    if err != nil {
        t.Fatalf("lockPair failed: %v", err)
    }
    
    err = lockOps.unlockPair(a, b)
    if err != nil {
        t.Fatalf("unlockPair failed: %v", err)
    }
}

// Test concurrent lock operations
func TestMutexPairLockOps_ConcurrentAccess(t *testing.T) {
    const numGoroutines = 100
    
    var wg sync.WaitGroup
    wg.Add(numGoroutines)
    
    for i := range numGoroutines {
        go func(idx int) {
            defer wg.Done()
            
            lockOps := new(mutexPairLockOps[NumStrIntDto])
            a := new(NumStrIntDto)
            b := new(NumStrIntDto)
            
            err := lockOps.lockPair(a, b)
            if err != nil {
                t.Errorf("Goroutine %d: lockPair failed: %v", idx, err)
                return
            }
            defer lockOps.unlockPair(a, b)
            
            // Perform some operation
            // ...
        }(i)
    }
    
    wg.Wait()
}

// Test nil pointer handling
func TestMutexPairLockOps_NilPointerHandling(t *testing.T) {
    lockOps := new(mutexPairLockOps[NumStrIntDto])
    
    // Test nil receiver
    var nilLockOps *mutexPairLockOps[NumStrIntDto]
    err := nilLockOps.lockPair(nil, nil)
    if err == nil {
        t.Error("Expected error for nil receiver")
    }
    
    // Test nil parameters
    a := new(NumStrIntDto)
    err = lockOps.lockPair(a, nil)
    if err == nil {
        t.Error("Expected error for nil parameter")
    }
}
```

### 2. Integration Tests

Verify that refactored utility types work correctly with existing code:

```go
// Test that refactored types maintain backward compatibility
func TestRefactoredTypes_BackwardCompatibility(t *testing.T) {
    // Test numStrIntDtoUtil070
    nsiUtil070 := new(numStrIntDtoUtil070)
    a := new(NumStrIntDto)
    b := new(NumStrIntDto)
    
    err := nsiUtil070.lockPairNumStrIntDtoTypes(a, b)
    if err != nil {
        t.Fatalf("lockPairNumStrIntDtoTypes failed: %v", err)
    }
    err = nsiUtil070.unlockPairNumStrIntDtoTypes(a, b)
    if err != nil {
        t.Fatalf("unlockPairNumStrIntDtoTypes failed: %v", err)
    }
    
    // Repeat for other refactored types...
}
```

### 3. Race Detector Tests

Run all tests with race detector enabled:

```bash
go test -race -count=10 -timeout=60s ./...
```

### 4. Performance Benchmarks

Create benchmarks to measure performance impact:

**File:** `zzzt_mutexPairLockOps_0002000_bench_test.go`

```go
func BenchmarkMutexPairLockOps_LockUnlock(b *testing.B) {
    lockOps := new(mutexPairLockOps[NumStrIntDto])
    a := new(NumStrIntDto)
    b := new(NumStrIntDto)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        err := lockOps.lockPair(a, b)
        if err != nil {
            b.Fatal(err)
        }
        err = lockOps.unlockPair(a, b)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## Alternative Approaches

### Alternative 1: Code Generation

Instead of runtime reflection, use code generation to create type-specific implementations:

```go
//go:generate go run gen_lock_ops.go -type=NumStrIntDto -type=NumStrFracDto

// Generated file: numStrIntDto_lockops_generated.go
//go:generate end

type numStrIntDtoUtil070 struct{}

func (u *numStrIntDtoUtil070) lockPair(a *NumStrIntDto, b *NumStrIntDto) error {
    return new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)
}
```

**Pros:**
- Zero runtime overhead
- Full compile-time type safety
- No unsafe operations

**Cons:**
- Requires code generation tooling
- Generated code must be maintained
- Less elegant than generics

### Alternative 2: Interface-Based Approach

Define an interface that all mutex-locked types must implement:

```go
type MutexLocked interface {
    getMutex() *orderedFloatMechMutex
}

type mutexPairLockOps[T MutexLocked] struct{}

func (m *mutexPairLockOps[T]) lockPair(a T, b T) error {
    aMu := a.getMutex()
    bMu := b.getMutex()
    return new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(aMu, bMu)
}
```

**Pros:**
- No reflection or unsafe operations
- Compile-time type safety
- Simple and clean

**Cons:**
- Requires adding methods to all DTO types
- Less flexible if field names vary
- Runtime type assertion needed

### Alternative 3: Hybrid Approach

Use generics with type-specific optimizations:

```go
type mutexPairLockOps[T any] struct {
    // Cache field offset per type
    muOffset atomic.Pointer[uintptr]
}

func (m *mutexPairLockOps[T]) getMuOffset() uintptr {
    if offset := m.muOffset.Load(); offset != nil {
        return *offset
    }
    
    var zero T
    offset := unsafe.Offsetof(zero.mu)
    m.muOffset.Store(&offset)
    return offset
}
```

**Pros:**
- Best of both worlds: generics + performance
- Type-safe with caching
- Minimal overhead

**Cons:**
- More complex implementation
- Still uses unsafe (but encapsulated)

---

## Decision Matrix

| Approach | Performance | Type Safety | Complexity | Maintainability | Recommendation |
|----------|-------------|-------------|------------|-----------------|----------------|
| Reflection-based generics | Medium | High | Low | High | **Recommended** |
| Code generation | High | High | Medium | Medium | Good alternative |
| Interface-based | High | High | Low | High | Good alternative |
| Hybrid (generics + caching) | High | High | Medium | Medium | Consider if performance critical |

**Primary Recommendation:** Reflection-based generics approach (main proposal)

**Fallback Option:** Interface-based approach if unsafe.Pointer concerns arise

---

## Success Criteria

### Technical Criteria

- [ ] Generic utility type implemented and tested
- [ ] All existing utility types refactored to use generic implementation
- [ ] Zero test failures in existing test suite
- [ ] Race detector tests pass with various GOMAXPROCS settings
- [ ] Performance within 5% of baseline (or improved)
- [ ] Code coverage maintained or improved

### Quality Criteria

- [ ] `gofmt -l .` reports zero files
- [ ] `go vet ./...` reports zero issues
- [ ] All public methods have comprehensive documentation
- [ ] Code reviewed by at least one other developer
- [ ] Performance benchmarks documented and reviewed

### Operational Criteria

- [ ] Zero regressions in production after deployment
- [ ] Error rates remain stable or improve
- [ ] Performance metrics show no degradation
- [ ] User feedback positive or neutral

---

## Rollback Plan

### Rollback Triggers

Rollback if any of the following occur:

1. Performance degradation > 10%
2. Test failures in production
3. Increased error rates
4. Critical bugs discovered

### Rollback Procedure

1. **Identify commit:** Locate the commit before refactoring
2. **Revert changes:** `git revert <commit-hash>`
3. **Test:** Run full test suite
4. **Deploy:** Deploy reverted version to production
5. **Monitor:** Watch for stability and performance

### Rollback Timeline

- **Detection:** Within 1 hour of deployment
- **Decision:** Within 2 hours of detection
- **Execution:** Within 4 hours of decision
- **Verification:** Within 8 hours of execution

---

## Post-Implementation Review

After successful implementation, conduct a post-implementation review to:

1. **Measure actual benefits:** Compare against projected benefits
2. **Document lessons learned:** Capture insights for future refactoring
3. **Update documentation:** Reflect new architecture in technical docs
4. **Share knowledge:** Present findings to development team
5. **Identify follow-up work:** Plan any additional optimizations or improvements

---

## Conclusion

The proposed generic mutex pair locking management approach offers significant benefits in terms of code reduction, maintainability, and consistency. While there are risks associated with reflection and unsafe operations, these can be effectively mitigated through careful implementation, comprehensive testing, and performance optimization.

The phased implementation approach allows for gradual migration with rollback capability, minimizing risk to production systems. Success criteria and testing strategies ensure that the refactoring maintains or improves system quality.

**Recommendation:** Proceed with the reflection-based generics approach as the primary implementation strategy, with the interface-based approach as a fallback option if needed.

---

## Appendix A: File Naming Convention Compliance

All new files will follow the project's file naming conventions:

- **Source file:** `mutexPairLockOps_0001000.go`
  - Base name: `mutexPairLockOps` (camelCase, first letter lowercase)
  - File number: `_0001000` (7 digits, top-level type)
  - Extension: `.go`

- **Test file:** `zzzt_mutexPairLockOps_0001000_test.go`
  - Prefix: `zzzt_` (test file marker)
  - Base name: `mutexPairLockOps`
  - File number: `_0001000`
  - Test label: `_test`
  - Extension: `.go`

- **Benchmark file:** `zzzt_mutexPairLockOps_0002000_bench_test.go`
  - Follows same convention as test files

---

## Appendix B: References

- Go 1.27 Generics Documentation
- Project Skill: `go-127-standards`
- Project Skill: `go-range-loops`
- Project Skill: `go-file-naming-conventions`
- Project Skill: `go-coding-style-temporary-files`
- After Action Report: `202612272200_AfterActionReport_NumStrNumSymbolDto_CloneCopyMethods.md`

---

**End of Plan Document**