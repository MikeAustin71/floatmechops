# Google AI Studio Series On New NumericSignType Architecture



# Go Question No. 9

I'm getting a **'race'** condition on one test in my ***go*** project. The race condition is related to  TestOrderedMutex_FreshPairABBA which is running tests on custom types **`orderedFloatMechMutex`** and **`lockOpsFloatMechMutex`**.  

Can you determine the cause of this **'race'** condition and recommend a solution to this problem? 

### Output from CLI on Test: go test -race -count=10 -timeout=30s

```bash
 PS D:\GoProjects\MikeAustin71\floatmechops\floatmech> go test -race -count=10 -timeout=30s
==================
WARNING: DATA RACE
Read at 0x00c001704028 by goroutine 1997:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1.2()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:76 +0x304

Previous write at 0x00c001704028 by goroutine 1996:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1.1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:49 +0x324

Goroutine 1997 (running) created at:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:53 +0x5d4

Goroutine 1996 (finished) created at:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:27 +0x3b2
==================
==================
WARNING: DATA RACE
Read at 0x00c0017040a8 by goroutine 2000:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1.1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:49 +0x30e

Previous write at 0x00c0017040a8 by goroutine 2001:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1.2()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:76 +0x319

Goroutine 2000 (running) created at:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:27 +0x3b2

Goroutine 2001 (finished) created at:
  github.com/MikeAustin71/floatmechops/floatmech.TestOrderedMutex_FreshPairABBA.func1()
      D:/GoProjects/MikeAustin71/floatmechops/floatmech/zzzt_orderedFloatMechMutex_0002000_test.go:53 +0x5d4
==================
--- FAIL: TestOrderedMutex_FreshPairABBA (0.05s)
    testing.go:1867: race detected during execution of test
FAIL
exit status 1
FAIL    github.com/MikeAustin71/floatmechops/floatmech  2.029s 

```



### Test File: orderedFloatMechMutex_0002000.go

```go
// orderedFloatMechMutex_0002000.go
package floatmech

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// 3. Hammers the exact AB-BA scenario on freshly zero-valued mutexes
// so lazy ID creation and opposing lock orders collide every iteration.
func TestOrderedMutex_FreshPairABBA(t *testing.T) {
	const iterations = 5000

	done := make(chan struct{})
	go func() {
		defer close(done)

		for i := 0; i < iterations; i++ {
			var a, b orderedFloatMechMutex
			var sharedA, sharedB int

			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(2)

			go func() {
				defer wg.Done()
				<-start
				lockOps := new(lockOpsFloatMechMutex)
				err := lockOps.lockOrderedFloatMechMutexPair(&a, &b)

				if err != nil {
					sharedA = -1
					fmt.Printf("error in lockOrderedFloatMechMutexPair: %s\n", err)
					return
				}

				sharedA++

				err = lockOps.unlockOrderedFloatMechMutexPair(&a, &b)

				if err != nil {
					sharedB = -1
					fmt.Printf("error in unlockOrderedFloatMechMutexPair: %s\n", err)
					return
				}

				sharedB++

			}()

			go func() {
				defer wg.Done()
				<-start

				lockOps := new(lockOpsFloatMechMutex)

				err := lockOps.lockOrderedFloatMechMutexPair(&b, &a)

				if err != nil {
					fmt.Printf("error in lockOrderedFloatMechMutexPair: %s\n", err)
					sharedA = -1
					<-done
				} else {
					sharedA++
				}

				err = lockOps.unlockOrderedFloatMechMutexPair(&b, &a)

				if err != nil {
					fmt.Printf("error in unlockOrderedFloatMechMutexPair: %s\n", err)
					sharedB = -1
					<-done
				} else {
					sharedB++
				}

			}()

			close(start)
			wg.Wait()

			if sharedA != 2 || sharedB != 2 {
				t.Errorf("iteration %d: expected (2, 2), got (%d, %d)", i, sharedA, sharedB)
				return
			}
		}
	}()

	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()

	select {
	case <-done:
	case <-timer.C:
		t.Fatal("timed out during AB-BA stress test (possible deadlock)")
	}
}

```

### Source Code File: orderedFloatMechMutex_0001000.go

```go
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

// Lock acquires the underlying sync.Mutex.
func (om *orderedFloatMechMutex) Lock() {
	om.mu.Lock()
}

// Unlock releases the underlying sync.Mutex.
func (om *orderedFloatMechMutex) Unlock() {
	om.mu.Unlock()
}

// lockID returns the permanent, unique, non-zero lock-ordering
// identifier for this orderedFloatMechMutex.  Zero-initialized instances
// are atomically assigned an ID on first call.
func (om *orderedFloatMechMutex) lockID() uint64 {

	if id := om.id.Load(); id != 0 {
		return id
	}

	newID := nextOrderedFloatMechMutexID.Add(1)

	if om.id.CompareAndSwap(0, newID) {
		return newID
	}

	return om.id.Load()
}

```



### Source Code File: orderedFloatMechMutex_0002000.go

```go
package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

// lockOpsFloatMechMutex encapsulates methods designed to lock and
// unlock mutexes contained in orderedFloatMechMutex objects.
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



# Google Hydrogen Response No. 9

**Good news: your production code (`orderedFloatMechMutex_0001000.go` and `orderedFloatMechMutex_0002000.go`) has no data race.** (Nice improvement adding explicit `nil` checks and error returns to `lockOpsFloatMechMutex`, too.)

The race is **entirely inside the test function `TestOrderedMutex_FreshPairABBA` itself**.

---

### Root cause in the test

Look closely at lines 42–49 (Goroutine 1) and lines 67–76 (Goroutine 2) in your test file:

```go
sharedA++

err = lockOps.unlockOrderedFloatMechMutexPair(&a, &b) // <-- locks released here!
...
sharedB++                                              // <-- line 49: WRITTEN UNLOCKED!
```

and in Goroutine 2:

```go
sharedA++

err = lockOps.unlockOrderedFloatMechMutexPair(&b, &a) // <-- locks released here!
...
sharedB++                                              // <-- line 76: WRITTEN UNLOCKED!
```

Both goroutines increment `sharedB` **after** calling `unlockOrderedFloatMechMutexPair`. Because neither mutex is held anymore at lines 49 and 76, both goroutines read and write `sharedB` concurrently, which triggers the exact `DATA RACE` report at lines 49 and 76.

*(Two secondary bugs in the test's `if err != nil` branches are also worth fixing while you're in there: writing `sharedA = -1` without a lock would race if only one goroutine errored, and Goroutine 2's `<-done` would deadlock forever on error because `done` isn't closed until `wg.Wait()` finishes—plus Goroutine 2 wouldn't return before calling `unlockOrderedFloatMechMutexPair`.)*

---

### Fixed `TestOrderedMutex_FreshPairABBA`

Move `sharedB++` **inside** the locked critical section (before `unlockOrderedFloatMechMutexPair`), and return cleanly if an error ever occurs:

```go
func TestOrderedMutex_FreshPairABBA(t *testing.T) {
	const iterations = 5000

	done := make(chan struct{})
	failCh := make(chan error, 1)

	reportFailure := func(err error) {
		select {
		case failCh <- err:
		default:
		}
	}

	go func() {
		defer close(done)

		for i := 0; i < iterations; i++ {
			var a, b orderedFloatMechMutex
			var sharedA, sharedB int

			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(2)

			go func() {
				defer wg.Done()
				<-start

				lockOps := new(lockOpsFloatMechMutex)
				if err := lockOps.lockOrderedFloatMechMutexPair(&a, &b); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 1 lock error: %w", i, err))
					return
				}

				sharedA++
				sharedB++

				if err := lockOps.unlockOrderedFloatMechMutexPair(&a, &b); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 1 unlock error: %w", i, err))
					return
				}
			}()

			go func() {
				defer wg.Done()
				<-start

				lockOps := new(lockOpsFloatMechMutex)
				if err := lockOps.lockOrderedFloatMechMutexPair(&b, &a); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 2 lock error: %w", i, err))
					return
				}

				sharedA++
				sharedB++

				if err := lockOps.unlockOrderedFloatMechMutexPair(&b, &a); err != nil {
					reportFailure(fmt.Errorf("iteration %d goroutine 2 unlock error: %w", i, err))
					return
				}
			}()

			close(start)
			wg.Wait()

			select {
			case err := <-failCh:
				reportFailure(err)
				return
			default:
			}

			if sharedA != 2 || sharedB != 2 {
				reportFailure(fmt.Errorf("iteration %d: expected (2, 2), got (%d, %d)", i, sharedA, sharedB))
				return
			}
		}
	}()

	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()

	select {
	case <-done:
	case <-timer.C:
		t.Fatal("timed out during AB-BA stress test (possible deadlock)")
	}

	select {
	case err := <-failCh:
		t.Fatal(err)
	default:
	}
}
```

With `sharedB++` moved before `unlockOrderedFloatMechMutexPair`, `go test -race -count=10 -timeout=30s` should pass cleanly.

# Google Response No 10

Good new doesn't always show up, but when it does, IT IS TRULY APPRECIATED! You were right. That fixed it. 

```
PS D:\GoProjects\MikeAustin71\floatmechops\floatmech> go test -race -count=10 -timeout=30s
PASS
ok      github.com/MikeAustin71/floatmechops/floatmech  3.128s
PS D:\GoProjects\MikeAustin71\floatmechops\floatmech>
```

Moving forward with implementation and testing. THANK YOU!!!!