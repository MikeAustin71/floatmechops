# Locking the `copySource` Mutex in `DecimalFloat.CopyIn()`

**Subject:** `DecimalFloat.CopyIn()` — `floatmech/decimalFloat_0001000.go`
**Scope:** Whether `CopyIn` should acquire the *source* object's mutex (`copySource.mu`) while reading `copySource`'s fields.
**Verdict (TL;DR):** **Yes — lock the source.** The current implementation holds the host lock but reads the source's `big.Float` with the source unlocked, which is a data race for any caller that shares a `DecimalFloat` across goroutines. The main drawback (deadlock risk) is real but small and fully mitigable.

---

## 1. What the current code does (and the race it has)

`DecimalFloat` carries a `sync.Mutex` that guards the whole struct (`decimalFloat_0001000.go:23`):

```go
type DecimalFloat struct {
    mu                     sync.Mutex
    val                    *big.Float
    targetFractionalDigits uint
    prec                   uint
    mode                   big.RoundingMode
}
```

Every other accessor locks the object before touching `val`:

| Method | Locks self | Reads `val` |
|---|---|---|
| `IsValid()` | `df.mu.Lock()` (L36) | yes — `df.val != nil` |
| `String()` | `df.mu.Lock()` (L620) | yes — `df.val.Text(...)` |
| `CopyIn()` | **only** `df.mu.Lock()` (L98) | **reads `copySource.val` with `copySource.mu` NOT held (L124)** |

The critical line:

```go
// decimalFloat_0001000.go:124  (source unlocked)
df.val = new(big.Float).SetPrec(copySource.prec)
          .SetMode(copySource.val.Mode()).Set(copySource.val)
```

### The concrete race

`big.Float` is **not** thread-safe, and `String()` and `CopyIn()` are both *read-only* with respect to a given object. A read–read race is not a Go violation by itself, **but** the two reads are not synchronized with each other, and `CopyIn` is not covered by the source object's lock. Two goroutines sharing one source `DecimalFloat`:

```go
src, _ := new(DecimalFloat).NewFromFloatNumStr("62.7957", 8, big.ToNearestAway)

go func() { for { _ = src.String() } }()        // holds src.mu, reads src.val
go func() { for { host.CopyIn(src) } }()        // does NOT hold src.mu, reads src.val
```

`-race` will flag unsynchronized access to the same `big.Float` word: `String` reads it under `src.mu`, `CopyIn` reads it without it. So the source object's lock is **not** a total order over all reads of `src.val`, which is exactly the invariant a `sync.Mutex` is supposed to provide. The current code is safe only if the *caller* promises never to use a `DecimalFloat` from two goroutines at once — a promise the library does not state and cannot enforce.

> Note: a single goroutine reading `big.Float` with no concurrent writer is fine (happens-before via program order). The problem is **concurrent** readers/writers across goroutines, where only the mutex provides the ordering.

---

## 2. Pros of locking `copySource`

| # | Benefit | Why it matters here |
|---|---|---|
| P1 | **Removes the data race** (P1 is the headline) | Makes *all* library reads of `df.val` happen under `df.mu`. Closes the race in §1 without burdening callers. |
| P2 | **Uniform locking discipline** | Currently `CopyIn` is the one method that reads a `big.Float` without its owner's lock. Locking the source makes the API consistent: *"never read `df.val` unless you hold `df.mu`."* |
| P3 | **Consistent snapshot** | `prec`, `val`, `mode`, `targetFractionalDigits` are read as a single coherent state, so the host never sees a half-updated source. |
| P4 | **Caller ergonomics** | Callers can safely share a `DecimalFloat` across goroutines and rely on the library for correctness — the normal expectation for a value type that exposes a mutex. |
| P5 | **Cheap** | A mutex acquire/release is ~20ns uncontended; the `Set`/copy work dominates. Negligible on its own. |

---

## 3. Cons of locking `copySource`

| # | Cost / Risk | Severity | Mitigation |
|---|---|---|---|
| C1 | **Deadlock if `copySource == df` (self-copy)** — acquiring `df.mu` twice on a non-reentrant `sync.Mutex` hangs. | **High** (but a caller bug) | Detect and reject self-copy up front (see §4). |
| C2 | **Deadlock / lock-order inversion** if a caller holds one `DecimalFloat` lock and calls `CopyIn` on another while another goroutine does it in the opposite order. | **Medium** | Enforce a single documented order: **source lock first, then host lock.** |
| C3 | **Two locks held at once** widens the window in which both objects are unavailable to others; the `new(big.Float)` allocation happens inside the critical section. | **Low–Medium** | Keep the critical section minimal; the copy is already O(precision). |
| C4 | **More lock traffic** (one extra acquire/release per copy). | **Low** | Negligible (P5); and it enables the RWMutex upgrade in C5. |
| C5 | **`sync.Mutex` is writer-exclusive** — many concurrent readers of a *shared* source will serialize even though none of them write. | **Medium** (only if sources are hot) | Switch `mu` to `sync.RWMutex` and use `RLock` in the pure readers (`String`, `IsValid`, `CopyIn`-source-side). |

C1 and C2 are the reasons "just lock it" is not a free win — they must be handled deliberately.

---

## 4. Deadlock analysis (the part that must be designed, not assumed)

`sync.Mutex` is **not** reentrant.

**Scenario A — self-copy (C1).**
```go
host.CopyIn(host)
```
`CopyIn` already holds `host.mu` (it is the receiver's lock, L98). Acquiring `copySource.mu` == `host.mu` again → **hang**.

**Scenario B — order inversion (C2).**
```go
go A: lock(srcX); host.CopyIn(srcX)      // order: srcX → host
go B: lock(srcY); srcX.CopyIn(srcY)      // order: srcY → srcX  (different objects)
```
With an inconsistent global order, A and B can each hold one lock and wait for the other → **deadlock.**

**Fix for both:** pick one canonical order and never violate it. Because `CopyIn` *defines* source→host direction, the natural order is **source first, host second**, and **forbid** the receiver and source being the same object.

---

## 5. Recommended design

1. **Lock the source.** Acquire `copySource.mu` **before** `df.mu`, keep the read of `copySource.*` inside that lock, then release.
2. **Reject self-copy** with a fast, allocation-free check *before* taking any lock (avoids C1 and needs no lock to test).
3. **Document** the `source-then-host` lock order and the self-copy prohibition in the `CopyIn` doc comment.
4. **(Recommended) Upgrade `mu` to `sync.RWMutex`** and use `RLock` in the pure readers — `String()`, `IsValid()`, and the source-side of `CopyIn`. This keeps C2/C3 bounded and removes C5, letting many goroutines read a shared source in parallel. `Lock()`/`Unlock()` already used elsewhere remain valid calls on an `RWMutex`, so this is backward-compatible.

Suggested shape (source-side of `CopyIn`):

```go
func (df *DecimalFloat) CopyIn(copySource *DecimalFloat) error {
    if df == nil { return errNilReceiver }            // existing (L75)
    if copySource == nil { return errNilSource }      // existing (L102)

    // C1 mitigation: no shared-object aliasing.
    if copySource == df { return errSelfCopy }        // NEW

    // C2 mitigation: fixed order — source first, host second.
    copySource.mu.RLock()
    srcVal    := new(big.Float).SetPrec(copySource.prec)
                       .SetMode(copySource.val.Mode()).Set(copySource.val)
    srcPrec   := copySource.prec
    srcMode   := copySource.mode
    srcFrac   := copySource.targetFractionalDigits
    copySource.mu.RUnlock()                            // release source ASAP

    df.mu.Lock()
    defer df.mu.Unlock()

    if df.val == nil { return errHostNilVal }         // keep existing guard
    df.val = srcVal
    df.prec = srcPrec
    df.mode = srcMode
    df.targetFractionalDigits = srcFrac
    return nil
}
```

Key points: the `big.Float` **copy is made while holding the source lock** (a safe snapshot), but the *host* mutation happens after the source lock is released, so the two locks are never held for the full copy+assign window — this directly shrinks C3 and reduces the chance of C2.

---

## 6. Testing / verification

- Add a `-race` regression test that runs `String()` and `CopyIn(src)` on a **shared** `src` concurrently; this **fails under `-race` on the current code** and passes after the change. (See `zzzt_decimalFloat_0001020_test.go` for the existing `CopyIn` suite.)
- Add a self-copy test asserting `host.CopyIn(host)` returns an error and does **not** hang (use a goroutine + timeout so a regression to a deadlock is caught as a failure, not a hang).
- Add a two-object cross-copy test under `-race` to exercise the `source→host` ordering.

---

## 7. Verdict

Locking the source turns a latent, caller-dependent correctness hazard into a library-guaranteed one at negligible cost, at the price of two small, well-understood hazards (self-copy deadlock, lock order) that are trivially removed by (a) rejecting self-copy and (b) fixing the lock order. **Recommend locking `copySource`, in `source → host` order, with self-copy rejected, and promote `mu` to `sync.RWMutex` so shared sources stay readable in parallel.**
