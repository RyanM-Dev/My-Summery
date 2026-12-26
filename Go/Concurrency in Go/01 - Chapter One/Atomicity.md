# ⚛️ Atomicity

📘 Merged into [[Go/Go Concurrency Handbook/2. Data Races, Atomicity and Progress|Data Races, Atomicity and Progress]]


**Atomicity** means an operation appears indivisible to the other participants observing it. An atomic operation can run alongside unrelated work.

---

## 📌 Context Defines Atomicity

- Whether an operation is atomic **depends on the scope** you're working in.
    
- This dependency can **help or hurt** you depending on the situation.
    
- So, the **first step** in thinking about atomicity is always: **Define the context**.
    

---

## 🧪 Example: `i++` — Is it Atomic?

Even though `i++` looks atomic, it's actually made up of **three operations**:

1. Retrieve the value of `i`
    
2. Increment it
    
3. Store the new value back in `i`
    

- With **exclusive ownership**, an ordinary increment is safe because no other goroutine can access the same variable concurrently.
- With **shared mutable state**, overlapping unordered accesses can cause a data race. Go gives an ordinary increment no atomic read-modify-write guarantee.
- 🤖 For an independent shared counter, use a typed atomic such as `atomic.Int64.Add(1)`. Keep a compound invariant under one lock acquisition or one owner turn.

---

## 🚦 Why Atomicity Matters

A single atomic operation can protect one update. A decision made across several operations can still interleave with another caller. See the [Go memory model](https://go.dev/ref/mem) and [typed atomic operations](https://pkg.go.dev/sync/atomic).

---

🧠 **Bottom Line** · Define which actions must appear indivisible and who can observe them.
