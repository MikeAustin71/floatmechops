[TOC]



# Big Float Zero and Infinity

Courtesy of Google Hydrogen



## Best Way to set a ***big.Float*** Value to Zero

### use Go's **zero value**

In Go, the best way to create a new `big.Float` set to zero is simply to use Go's **zero value**:

```go
f := new(big.Float) // *big.Float representing +0.0
```

You can also declare a value variable (and pass `&f` to methods, since `big.Float` operations take pointers):

```go
var f big.Float // represents +0.0
```

### Why this is better than `big.NewFloat(0)`
According to the `math/big` documentation, the uninitialized zero value of a `big.Float` is ready to use and represents `+0.0` exactly, with precision `0` and rounding mode `ToNearestEven`.

The precision difference matters:
* **`new(big.Float)` (precision `0`):** Because precision is unset (`0`), the first arithmetic operation that uses `f` as its result receiver (for example, `f.Add(f, x)`) automatically adopts the larger precision of its operands.
* **`big.NewFloat(0)` (precision `53`):** Calling `big.NewFloat(0)` is equivalent to `new(big.Float).SetFloat64(0)`, which locks `f`'s precision to **53 bits** (standard `float64` precision). If you later add a higher-precision `big.Float` (say, 256-bit) into `f`, `math/big` will silently round the result down to 53 bits.

### Other common variations
* **Zero with a specific precision upfront:** If you know the exact bit precision you want before doing arithmetic, chain `SetPrec`:
  ```go
  f := new(big.Float).SetPrec(256) // +0.0 with 256 bits of precision
  ```
* **Resetting an existing `big.Float` to zero:** If `f` already holds a value and you want to reset it to `+0.0` while preserving its existing precision and rounding mode, call:
  ```go
  f.SetInt64(0) // or f.SetFloat64(0)
  ```
  *(Note: if `f`'s precision was `0`, `SetInt64(0)` sets it to `64` and `SetFloat64(0)` sets it to `53`.)*
* **Checking for zero:** Rather than allocating `big.NewFloat(0)` just for `f.Cmp(big.NewFloat(0)) == 0`, use `f.Sign() == 0`.



## Setting Invalid ***big.Float***

If I wanted to set big.Float to an invalid value which could be evaluated as invalid by calling methods, how would I do that. I would prefer not to set the big.Float to a nil pointer. Perhaps a better approach is to set it to Infinity. 

------

Because `math/big.Float` deliberately **does not support `NaN`**—any operation that would produce an IEEE 754 `NaN` panics with `big.ErrNaN` instead—**Infinity (`±Inf`) is the only built-in non-finite sentinel value** available directly on a `big.Float`.

### How to use Infinity as an invalid value
You can set a `big.Float` to infinity with `SetInf` and check it with `IsInf`:

```go
// Initialize as +Inf (pass true for -Inf)
f := new(big.Float).SetInf(false)

// Reset an existing big.Float to +Inf
f.SetInf(false)

// Check whether it is +Inf or -Inf
if f.IsInf() {
    // handle invalid state
}
```
*(Using `new(big.Float).SetInf(false)` is slightly nicer than `big.NewFloat(math.Inf(1))` because it leaves the precision at `0` rather than locking it to `53`.)*

---

### What I think of using Infinity
Using `Inf` is a **reasonable pragmatism** if you are locked into passing a plain `*big.Float` (for example, to satisfy an existing interface or avoid `nil`-pointer panics when calling `.IsInf()` or `.String()`), **provided infinity is impossible as a real value in your domain**.

However, it comes with some sharp edges compared to IEEE 754 `NaN`:

1. **It can accidentally mask real math errors (or be produced by them):**
   Dividing by zero (`Quo(x, zero)`) or overflowing `MaxExp` also produces `±Inf`. Once you use `Inf` as "invalid," you can no longer distinguish an uninitialized/invalid input from a legitimate overflow or divide-by-zero.
2. **Dangerous behavior if an unchecked `Inf` enters arithmetic:**
   Unlike `NaN` (which quietly propagates through formulas), `Inf` either **silently becomes a valid number** or **panics**:
   * **Silent corruption:** Dividing any finite number by your sentinel (`z.Quo(x, inf)`) silently evaluates to **`0`**. Comparisons (`x.Cmp(y)`) also treat `-Inf < finite < +Inf` instead of failing.
   * **Unexpected `ErrNaN` panics:** Calling `Mul(zero, inf)`, `Sub(inf, inf)`, `Add(+inf, -inf)`, `Quo(inf, inf)`, or `Sqrt(-inf)` will panic with `big.ErrNaN`.
3. **Serialization quirks:**
   `String()` and `MarshalText()` emit `"+Inf"` or `"-Inf"`, which can surprise downstream JSON encoders, SQL drivers, or parsers expecting finite numbers.

---

### Better alternatives (if you control the type)

If your main goal is *"I want to call a method to check validity without risking a `nil`-pointer panic,"* a small wrapper struct—similar to Go's `database/sql.NullFloat64`—is usually much cleaner and safer:

```go
type ValidFloat struct {
	val   big.Float
	valid bool
}

func (v *ValidFloat) IsValid() bool {
	return v != nil && v.valid
}

func (v *ValidFloat) Set(x *big.Float) *ValidFloat {
	v.val.Set(x)
	v.valid = true
	return v
}

func (v *ValidFloat) Invalidate() {
	v.valid = false
}

func (v *ValidFloat) Float() (*big.Float, bool) {
	if !v.IsValid() {
		return nil, false
	}
	return &v.val, true
}
```
*(Pass `*ValidFloat` around rather than copying `ValidFloat` by value after initialization, since `math/big` does not support shallow copying of non-zero `big.Float` structs.)*

**Why this pattern tends to work better:**
* **Invalid by default:** The zero value (`new(ValidFloat)` or `var v ValidFloat`) is automatically invalid (`valid == false`) without needing an explicit setter.
* **No value collision:** Real `+Inf` or `-Inf` results remain distinct from "invalid/unset."
* **Harder to misuse:** Callers must unwrap `.Float()` (or check `.IsValid()`) before doing arithmetic, preventing an invalid sentinel from silently turning into `0` or causing an `ErrNaN` panic.

### Summary
* **Use `SetInf` / `IsInf`** if you must use a raw `*big.Float`, infinity is never a valid value in your domain, and you check `IsInf()` at every boundary before doing arithmetic.
* **Use a wrapper struct (or return `(*big.Float, bool)` / `(*big.Float, error)`)** if you own the API—it avoids `nil` panics on method calls *and* prevents `Inf` arithmetic surprises.