# Racoon Concurrency Specification

## 1. Overview

Racoon is a **channels-first concurrent language**. Concurrency is expressed through **lightweight tasks**, **channels**, and **composable synchronization primitives**, rather than direct shared-memory threading.

The core concurrency primitives are:

- `spawn` — create a concurrent task
- **Channels** — typed message passing with blocking semantics
- `select` — multiplex channel operations
- `merge` / `mergeWithBuffer` — fan-in composition
- `signal.Broadcast` — pub-sub
- `signal.Once` — one-time signal

Locks exist (`latch`) but are **secondary** to channels.

---

## 2. Execution Model

### 2.1 Tasks

- A **task** is a lightweight concurrent execution unit.
- Tasks are scheduled by the Racoon runtime using **M:N scheduling**:
  - Many tasks multiplexed onto a fixed pool of OS threads.
- Tasks may block on channel operations without blocking the OS thread.

### 2.2 Task Creation

```racoon
spawn func() {
    // concurrent execution
}
````

* `spawn` is a **language keyword**, not a library call.
* The spawned task begins execution immediately.
* Tasks do not return values directly; communication happens via channels.

---

## 3. Channels

### 3.1 Channel Creation

Channels are created via the `signal` package.

```racoon
ch := signal.New()      // unbuffered
ch := signal.New(64)    // buffered, capacity = 64
```

* `signal.New()` returns a channel with capacity `0` (rendezvous channel).
* `signal.New(n)` returns a buffered channel with capacity `n`.

### 3.2 Channel Typing

* Channels are **generic**: `chan[T]`.
* Type inference rules:

  * If no type parameter is provided, the channel type is inferred from the **first send**.
  * After inference, all sends must match the inferred type.

Example:

```racoon
ch := signal.New()
ch <- 1        // ch becomes chan[int]
ch <- 2        // OK
ch <- "x"      // compile-time error
```

Explicit typing is also allowed:

```racoon
ch := signal.New[string]()
```

---

### 3.3 Send and Receive

#### Send

```racoon
ch <- value
```

* Blocks until:

  * a receiver is ready (unbuffered), or
  * buffer space is available (buffered).

#### Receive

```racoon
v := <-ch
```

* Blocks until a value is available.

#### Two-value receive (closed detection)

```racoon
v, ok := <-ch
```

* `ok == true`: value successfully received.
* `ok == false`: channel is **closed and drained**.

---

### 3.4 Closing Channels

```racoon
close(ch)
```

* Closing a channel:

  * Signals no further sends are allowed.
  * Remaining buffered values may still be received.
* **Second call to `close(ch)` is a runtime error**.
* Sending on a closed channel is a runtime error.

---

### 3.5 Range over Channels

```racoon
for v := range ch {
    // executes until ch is closed and drained
}
```

* Loop exits automatically when the channel is closed and empty.

---

## 4. `select` Statement

### 4.1 Syntax

```racoon
select {
  case v := <-ch1:
      Handle(v)

  case ch2 <- x:
      // sent x

  case <-done:
      return
}
```

### 4.2 Semantics

* `select` blocks until **at least one case is ready**.
* If multiple cases are ready:

  * One is chosen using **Go-style pseudo-random fairness**.
* If no cases are ready, the `select` blocks.
* A `default` case may be supported optionally.

---

## 5. Fan-in: `merge`

### 5.1 Purpose

`merge` combines multiple input channels into a **single output channel**.

### 5.2 API

```racoon
out := merge(ch1, ch2, ch3)

out := mergeWithBuffer(ch1, ch2, ch3, { buffer: 256 })
```

### 5.3 Semantics

* All values from input channels are forwarded to `out`.
* Order is preserved **per input channel**.
* Interleaving across channels is nondeterministic.
* `out` is closed when **all input channels are closed and drained**.
* Backpressure applies normally: if `out` is not consumed, forwarding blocks.

---

## 6. Pub-Sub: `signal.Broadcast`

### 6.1 Purpose

`Broadcast` implements **one-to-many message delivery**, where every subscriber receives each published message.

### 6.2 Construction

```racoon
bus := signal.Broadcast()
```

Default policy:

```text
DropSlow(256)
```

Custom policies:

```racoon
signal.Broadcast({ policy: signal.DropSlow(256) })
signal.Broadcast({ policy: signal.Block() })
signal.Broadcast({ policy: signal.Disconnect() })
```

---

### 6.3 API

```racoon
sub := bus.Sub()        // subscribe (returns channel)
pub := bus.Pub()        // publisher channel

pub <- msg              // publish
v := <-sub              // receive

bus.Close()
```

---

### 6.4 Policies

#### DropSlow(256) — Default

* Each subscriber has a buffered channel of size 256.
* If subscriber buffer is full:

  * Message is **dropped for that subscriber only**.
* Publisher never blocks.
* Suitable for telemetry, UI events, logs.

#### Block()

* Publisher blocks until **all subscribers accept** the message.
* Guarantees delivery.
* Risk: one slow subscriber stalls the system.

#### Disconnect()

* If a subscriber cannot accept a message immediately:

  * Subscriber is unsubscribed.
* Publisher continues without blocking.

---

### 6.5 Closing

```racoon
bus.Close()
```

* Closes publisher endpoint.
* Closes all subscriber channels.
* Further publishes are runtime errors.

---

## 7. One-Time Signal: `signal.Once`

### 7.1 Purpose

`Once` represents a **single-fire synchronization event**.

Used for:

* readiness signals
* shutdown notifications
* initialization completion

---

### 7.2 API

```racoon
o := signal.Once()

o.Fire()
o.Wait()

<-o.Ch()
```

---

### 7.3 Semantics

* `Fire()`:

  * Triggers the signal exactly once.
  * Subsequent calls are **no-ops**.
* `Wait()`:

  * Blocks until fired.
* `Ch()`:

  * Returns a channel that is **closed when fired**.
  * Ideal for `select`.

Example:

```racoon
select {
  case <-ready.Ch():
      Start()
  case <-timeout:
      Abort()
}
```

---

## 8. Locks (Secondary)

Locks are provided for cases where shared memory is unavoidable.

```racoon
mu := latch.NewMutex()

func() {
    mu.Lock()
    // critical section
    mu.Unlock()
}
```

Channels remain the preferred synchronization mechanism.

---

## 9. Cancellation Pattern

Racoon does not require a dedicated cancellation type. Cancellation is expressed using channels or `Once`:

```racoon
cancel := signal.Once()

select {
  case v := <-jobs:
      Handle(v)
  case <-cancel.Ch():
      return
}
```

---

## 10. Runtime Guarantees

* Channel operations are **safe points** for task scheduling.
* Blocking does not block OS threads.
* `select` fairness follows Go’s randomized strategy.
* Channel close semantics are deterministic and strict.

---

## 11. LLVM Backend Compatibility

This concurrency model is **fully compatible with LLVM**.

* LLVM handles:

  * code generation
  * optimization
  * atomics and memory ordering
* Racoon runtime implements:

  * task scheduling
  * channels and select
  * broadcast and once
  * parking/unparking
  * GC integration (if present)

Language constructs lower into runtime calls such as:

* `__chan_send`
* `__chan_recv`
* `__select`
* `__spawn`

---

## 12. Design Principles (Non-Goals)

* No implicit shared-memory concurrency
* No hidden thread spawning
* No mandatory async/await
* No global runtime magic without explicit syntax
