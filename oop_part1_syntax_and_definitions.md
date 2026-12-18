# OOP 360° — Part I: Syntax & Definitions (Deep Dive)

**Target Audience:** Software Engineering & Research Assistant Written Exam Prep (e.g., IUB RIoT Research Center)  
**Scope:** Exhaustive reference on OOP syntax, foundational terminology, type systems, visibility boundaries, object lifecycles, and exam-ready pitfalls.

---

## 1. Core Vocabulary & Mental Models

| Term | Precise Definition | Concrete Analogy / Example |
| :--- | :--- | :--- |
| **Class** | A blueprint or type specification defining state (fields/attributes), behavior (methods), and invariants. | A `TelemetrySample` schema defining `source_id`, `timestamp_ms`, and `value`. |
| **Object / Instance** | A runtime allocation of a class with its own identity, memory footprint, and current state. | A specific sensor reading created from `TelemetrySample`. |
| **Identity** | The ability to distinguish two instances even if their fields are identical (e.g., pointer/reference address, object ID). | Two distinct `MqttClient` connections with identical broker configs. |
| **State** | The snapshot of field values and internal buffers held by an object at time $t$. | Current `battery_pct` and pending packet queue in a rover controller. |
| **Behavior / Method** | Operations bound to a type that read state, mutate state, or trigger side effects. | `publish(sample)`, `calibrate()`, `snapshot()`. |
| **Invariant** | A condition that must hold before and after every public operation (except during transient internal steps). | `0.0 <= confidence <= 1.0` or `queue.size <= capacity`. |
| **Contract** | Preconditions, postconditions, exceptions, and concurrency guarantees agreed between caller and callee. | `stop()` must be idempotent and release sockets within 5s. |

---

## 2. Encapsulation vs. Information Hiding vs. Abstraction

These three terms are frequently conflated in written exams:

1. **Encapsulation (Packaging & Invariants):** Bundling data and the methods that operate on it into a single unit, ideally keeping state transitions behind controlled operations.
2. **Information Hiding (Access Control):** Restricting visibility (`private`, `protected`, internal modules) so external code cannot couple to internal representations.
3. **Abstraction (Essential Interface):** Exposing *what* something does while omitting *how* it works (interfaces, abstract base classes, ADTs).

### Subtle Exam Truths
* You can have **encapsulation without information hiding** (e.g., a record/struct bundling fields with no access restrictions).
* You can have **information hiding without full OOP** (e.g., C static module functions + opaque pointers).
* **Getters/setters ≠ encapsulation:** Exposing raw mutators for every field merely shifts invariant enforcement onto callers.

---

## 3. Syntax & Language Mechanics Across Paradigms

### Python (Dataclasses, Properties, Protocols)
```python
from dataclasses import dataclass, field
from typing import Protocol

@dataclass(frozen=True)
class TelemetrySample:
    source_id: str
    timestamp_ms: int
    value: float

    def __post_init__(self) -> None:
        if not self.source_id:
            raise ValueError("source_id must be non-empty")

class Collector(Protocol):
    def start(self) -> None: ...
    def stop(self) -> None: ...

class SensorBuffer:
    def __init__(self, capacity: int) -> None:
        if capacity <= 0:
            raise ValueError("capacity must be > 0")
        self._capacity = capacity
        self._items: list[TelemetrySample] = field(default_factory=list) if False else []

    def push(self, sample: TelemetrySample) -> None:
        if len(self._items) >= self._capacity:
            self._items.pop(0)
        self._items.append(sample)

    def snapshot(self) -> tuple[TelemetrySample, ...]:
        return tuple(self._items)
```

### Java (Records, Encapsulated State, Interfaces)
```java
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public final class SensorBuffer<T> {
    private final int capacity;
    private final List<T> items = new ArrayList<>();

    public SensorBuffer(int capacity) {
        if (capacity <= 0) throw new IllegalArgumentException("capacity must be > 0");
        this.capacity = capacity;
    }

    public synchronized void push(T item) {
        if (items.size() == capacity) items.remove(0);
        items.add(item);
    }

    public synchronized List<T> snapshot() {
        return Collections.unmodifiableList(new ArrayList<>(items));
    }
}
```

### C++ (RAII, `const`-Correctness, Deleted/Defaulted Special Members)
```cpp
#include <stdexcept>
#include <string>
#include <vector>

class SensorBuffer {
public:
    explicit SensorBuffer(std::size_t capacity) : capacity_(capacity) {
        if (capacity_ == 0) throw std::invalid_argument("capacity must be > 0");
    }

    void push(double reading) {
        if (data_.size() == capacity_) data_.erase(data_.begin());
        data_.push_back(reading);
    }

    const std::vector<double>& view() const noexcept { return data_; }

private:
    std::size_t capacity_;
    std::vector<double> data_;
};
```

---

## 4. Access Modifiers & Visibility Matrix

| Modifier / Mechanism | Same Class | Subclass (Same Pkg/Mod) | Subclass (Other Pkg/Mod) | External Caller | Primary Risk |
| :--- | :---: | :---: | :---: | :---: | :--- |
| `private` | Yes | No | No | No | Hard to test internals directly (use seams/ports). |
| Package-private / internal | Yes | Yes | No | No | Implicit module coupling if overused. |
| `protected` | Yes | Yes | Yes (varies) | No | Fragile base class; leaks hooks to subclasses. |
| `public` | Yes | Yes | Yes | Yes | Breaking API changes affect all consumers. |

---

## 5. Polymorphism Taxonomy

1. **Ad-hoc Polymorphism (Overloading / Operator Overloading):** Same name, distinct parameter signatures or operators resolved at compile time.
2. **Parametric Polymorphism (Generics / Templates):** Code parameterized by type variables (`List<T>`, `std::vector<T>`).
3. **Subtype / Inclusion Polymorphism (Dynamic Dispatch):** A base/interface reference invokes overridden implementations chosen at runtime via vtables or interface tables.
4. **Structural / Row Polymorphism (Duck Typing / Protocols):** Compatibility determined by required methods/attributes rather than explicit nominal inheritance.

---

## 6. Abstract Classes vs. Interfaces (Decision Guide)

| Criterion | Interface / Protocol | Abstract Class |
| :--- | :--- | :--- |
| **Primary role** | Behavioral capability / boundary contract | Shared state + partial template implementation |
| **State fields** | Generally none (or constants) | Instance fields & invariants allowed |
| **Multiple adoption** | Usually multiple | Usually single |
| **Constructors** | No | Yes (enforces base initialization) |
| **Default choice** | Start here for ports, mocks, plugins | Use only for cohesive families with shared mechanics |

---

## 7. Object Lifecycle & Constructors

* **Constructor invariants:** Fail fast on invalid arguments; never leave half-initialized objects requiring a separate `init()`.
* **Copy / clone semantics:** Distinguish value semantics (deep/immutable) from reference semantics (shared handles/sockets).
* **Destruction / cleanup:** Pair resource acquisition with deterministic teardown (`close()`, `try-with-resources`, context managers, RAII).

---

## 8. Common Written-Exam Traps & 3-Line Model Answers

1. **Why can't constructors be `virtual` in C++?**  
   Vtable setup happens during construction; before the derived constructor finishes, the object's dynamic type is not yet the derived class.
2. **Does `final` (Java) or `frozen=True` (Python) guarantee immutability?**  
   No—it locks the reference/binding, not deep mutability inside referenced lists, maps, or sockets.
3. **Why prefer composition over `extends` for reuse?**  
   Inheritance couples subclasses to parent internals and lifecycle hooks; composition delegates through narrow interfaces and stays swappable.
4. **When is a data-only class/record appropriate?**  
   At serialization, DTO, or immutable event boundaries where no multi-field invariants need enforcement.
