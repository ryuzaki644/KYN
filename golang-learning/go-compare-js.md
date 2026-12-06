# Pass by Value vs Pass by Reference: JavaScript vs Go

## The core idea

Strictly speaking, **both languages are pass by value**. The difference is *what* the value is:

| | What gets passed | Effect |
|---|---|---|
| **JS primitives** (number, string, boolean) | the value itself (copied) | function can't change the caller's variable |
| **JS objects / arrays** | a **reference** (the object's address) | function and caller share the **same object**. The proper name is *call by sharing* |
| **Go** (everything: structs, arrays, ints…) | a **copy** | to share, pass a **pointer** explicitly: `*T` (type) and `&x` (address) |

> **Is it really by reference?** If *reassigning* the parameter inside the function changed the caller's variable, it would be true pass by reference. In JS it does **not** (see example 3).

---

## JavaScript

### 1. Primitives are copied

```js
function addOne(n) {
  n = n + 1; // changes only the local copy
}
let count = 1;
addOne(count);
console.log(count); // 1 (unchanged)
```

### 2. Objects: the reference is copied, so the object is shared

```js
const u = { user: "Alice" };
function rename(user) {
  const b = user;  // b, user and u all point to the SAME object
  b.user = "Bob";  // mutating it is visible everywhere
}
rename(u);
console.log(u); // { user: 'Bob' }
```

### 3. Reassigning the parameter does NOT affect the caller

This proves JS isn't true pass by reference.

```js
const v = { user: "Alice" };
function replace(user) {
  user = { user: "Bob" }; // points the LOCAL variable at a new object
}
replace(v);
console.log(v); // { user: 'Alice' } (unchanged)
```

### 4. Proper usage: don't mutate what you were given; return a new object

This is the React/Redux style of immutable updates.

```js
function renamed(user, name) {
  return { ...user, user: name }; // shallow copy + change
}
const original = { user: "Alice", address: { city: "Pune" } };
const updated = renamed(original, "Bob");
console.log(original.user, "→", updated.user); // Alice → Bob
```

> ⚠️ `Object.assign(u, {})` does **not** copy, because it writes *into* `u` and returns `u`.
> The correct order is `Object.assign({}, u)`, or use the spread syntax `{ ...u }`.

**The catch with a shallow copy: nested objects are still shared**

```js
updated.address.city = "Mumbai";
console.log(original.address.city); // Mumbai (!)
```

**Deep copy** when you really need independent nested data:

```js
const deep = structuredClone(original);
deep.address.city = "Delhi";
console.log(original.address.city); // Mumbai (unchanged by deep)
```

---

## Go

`*User` in a **type** means "pointer to a User". `&b` in an **expression** means "the address of b".

```go
package main

import "fmt"

type User struct {
    Name string
}

// A. Value: the function gets a COPY of the struct.
func renameCopy(u User) {
    u.Name = "Bob" // changes only the copy
}

// B. Pointer: the function gets the ADDRESS, so it changes the original.
func renamePtr(u *User) {
    u.Name = "Bob" // Go follows the pointer automatically (no -> like C)
}

// C. Reassigning a pointer parameter doesn't affect the caller (same as JS example 3).
func replacePtr(u *User) {
    u = &User{Name: "Bob"} // local u now points somewhere else
}

// D. Proper usage (immutable style): take a value, return a new value.
func withName(u User, name string) User {
    u.Name = name // safe: u is already a copy
    return u
}

func main() {
    a := User{Name: "Alice"}
    renameCopy(a)
    fmt.Println("A. copy:", a.Name) // Alice

    b := User{Name: "Alice"}
    renamePtr(&b)
    fmt.Println("B. pointer:", b.Name) // Bob

    c := User{Name: "Alice"}
    replacePtr(&c)
    fmt.Println("C. reassign:", c.Name) // Alice

    d := User{Name: "Alice"}
    e := withName(d, "Bob")
    fmt.Println("D. immutable:", d.Name, "→", e.Name) // Alice → Bob
}
```

### Gotcha: slices and maps act like JS references

A slice or map value is a small header that holds a pointer to the underlying data, so copying it still shares the data:

```go
func setFirst(s []int) { s[0] = 99 }           // caller SEES this change
func addKey(m map[string]int) { m["x"] = 1 }   // caller SEES this change
```

But **arrays** (fixed size, e.g. `[3]int`) are copied completely, like structs.

And `append()` may allocate a new underlying array, so always return the slice and reassign the result:

```go
func push(s []int, v int) []int { return append(s, v) }

nums = push(nums, 4) // always reassign the result
```

---

## When to use a pointer in Go

**Use `*T` when:**
- the function must **modify** the caller's struct
- the struct is **large** (e.g. `http.Request`), to avoid copying it
- you need "no value": a pointer can be `nil` (Go's `null`)
- the type must be **one shared instance** (e.g. `*http.Server`, `*sql.DB`)

**Use a plain `T` when:**
- the struct is small and only read (e.g. our `Config`)
- you want protection from accidental changes (a copy can't change the original)

**Don't** use a pointer to a slice or map: they already share their data.

### Seen in KYN

```go
func healthz(w http.ResponseWriter, r *http.Request)
```
- `r` is `*http.Request`: a large struct, shared through the middleware chain
- `w` is an **interface**: it already refers to the real object, so no `*` is needed

```go
srv := &http.Server{...}
```
- one shared server, not copies
