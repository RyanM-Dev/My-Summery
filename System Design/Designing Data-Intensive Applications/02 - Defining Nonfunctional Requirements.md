[[System Design/Designing Data-Intensive Applications/README|📘 DDIA]] · Ch.2 · pp. 33–56

# 🎛️ Defining Nonfunctional Requirements

> [!toc]- 📑 Contents
>
> - [[#🎯 Functional and nonfunctional requirements]]
> - [[#📱 Case study — Social network home timelines]]
> - [[#⏱️ Describing performance]]
> - [[#🛡️ Reliability and fault tolerance]]
> - [[#📈 Scalability]]
> - [[#🛠️ Maintainability]]
> - [[#🧠 Chapter recall]]
> - [[#📋 Quick Reference]]
> - [[#🧠 Things to Remember]]
> - [[#💡 Pro Tips 🤖]]
> - [[#🔗 Related Topics]]

This chapter explains how to measure a system's behavior under load, keep it dependable when components fail, grow its capacity, and keep it understandable and adaptable over time.

## 🎯 Functional and nonfunctional requirements

Functional requirements describe what a system does. Nonfunctional requirements describe the qualities of that behavior and the system itself.

> [!example] 💳 Real-world example 🤖
>
> A vending service must accept a payment and trigger product delivery. Those are functional requirements. How quickly checkout responds, how reliably it handles failures, how many machines it supports, and how easily engineers can change it are quality requirements.

| Quality | Design question |
|---|---|
| Performance | How fast is a request, and how much work can the system process? |
| Reliability | Can the service continue providing correct results when things go wrong? |
| Scalability | How efficiently can we add capacity as demand grows? |
| Maintainability | How easily can the team operate, understand, and change the system? |

---

## 📱 Case study — Social network home timelines

*Printed pp. 34–36*

### 🗃️ Relational model and reading a timeline

The example models users, posts, and follow relationships. To load a person's home timeline, find the users they follow, retrieve their posts, and merge them by recency.

```mermaid
erDiagram
    USERS ||--o{ POSTS : authors
    USERS ||--o{ FOLLOWS : follower
    USERS ||--o{ FOLLOWS : followee
    USERS {
        int id PK
    }
    POSTS {
        int sender_id FK
        datetime timestamp
    }
    FOLLOWS {
        int follower_id FK
        int followee_id FK
    }
    style USERS fill:#DBEAFE,stroke:#2563EB,color:#0F172A
    style POSTS fill:#DCFCE7,stroke:#15803D,color:#0F172A
    style FOLLOWS fill:#EDE9FE,stroke:#7C3AED,color:#0F172A
```

This becomes expensive when millions of online users repeatedly request their timeline. In the book's illustrative workload:

- 📱 10 million connected users polling every 5 seconds → `10,000,000 / 5 = 2,000,000` timeline queries per second.

- 🔍 At 200 followed accounts per user → `2,000,000 × 200 = 400,000,000` per-account post lookups per second.

> [!info] 🔍 The cost of one timeline read
> One timeline request causes many internal lookups. The number and distribution of follow relationships matter as much as the total number of users.

### 📬 Materialization and fan-out

A **materialized view** stores the precomputed result of a query. When Alice publishes a post, the service can update the cached timelines of her followers. When one of them opens the app, the timeline is already prepared.

```mermaid
flowchart LR
    A["Alice publishes"] --> P["Store post"]
    P --> F["Find followers and enqueue updates"]
    F --> B["Bob's timeline"]
    F --> C["Carol's timeline"]
    F --> D["Dan's timeline"]
    B --> R["Bob opens app"]
    classDef action fill:#DBEAFE,stroke:#2563EB,color:#0F172A
    class A,F,R action
    classDef stored fill:#DCFCE7,stroke:#15803D,color:#0F172A
    class P,B,C,D stored
```

With about 5,800 new posts per second and an illustrative fan-out of 200, there are about `5,800 × 200 = 1,160,000` timeline writes each second. Reads become cheaper, but write amplification increases. A queue can absorb a spike in publication activity at the cost of delayed timeline updates.

| Approach | Read cost | Write cost | Trade-off |
|---|---|---|---|
| Build on read | Fetch and merge followed accounts' posts | Store the post | Expensive repeated reads |
| Materialize on write | Fetch a prepared timeline | Update followers' timelines | More writes and possible delivery lag |
| Hybrid | Read cached timeline and merge selected authors' posts | Fan-out for ordinary authors | Avoid enormous write fan-out for celebrities |

The hybrid approach matters because a single celebrity may have millions of followers, while typical users have far fewer. For users following huge numbers of accounts, the service can also choose to sample the flood of incoming posts if the product permits it.

---

## ⏱️ Describing performance

*Printed pp. 37–43*

### ⏳ Throughput, response time, and queueing

- 🚀 **Throughput** counts completed work per unit of time, such as requests per second or bytes per second.

- ⏱️ **Response time** measures the time from the client's request until the response arrives.

- ⚙️ **Service time** is the interval spent actively handling a request.

- ⏳ **Latency** in this chapter is time spent waiting, including network transit and queueing. In everyday engineering, latency often means end-to-end response time.

As a service approaches capacity, work starts waiting for a free resource. Beyond a certain point, a small increase in load can cause a large increase in response time.

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    rect rgba(59, 130, 246, 0.18)
        C->>S: Request (network delay)
    end
    rect rgba(245, 158, 11, 0.18)
        Note over S: Wait in queue
    end
    rect rgba(34, 197, 94, 0.18)
        Note over S: Process request (service time)
    end
    rect rgba(59, 130, 246, 0.18)
        S-->>C: Response (network delay)
    end
    Note over C: Total elapsed time = response time
```

> [!warning] 🚧 Head-of-line blocking
> **Head-of-line blocking** occurs when a slow request holds up later requests sharing a queue or resource. Client-side measurements capture the waiting time alongside actual processing.

### 🔁 Overload and metastable failures

When clients time out and retry too aggressively, retries can increase demand on an already overloaded service. The resulting feedback loop can keep it overloaded even after the initial traffic spike disappears.

```mermaid
flowchart LR
    A["More requests"] --> B["Longer queues"]
    B --> C["Timeouts"]
    C --> D["Client retries"]
    D --> A
    classDef action fill:#DBEAFE,stroke:#2563EB,color:#0F172A
    class A,D action
    classDef warning fill:#FEF3C7,stroke:#B45309,color:#0F172A
    class B warning
    classDef failure fill:#FEE2E2,stroke:#DC2626,color:#0F172A
    class C failure
```

| Technique | Purpose |
|---|---|
| Exponential backoff and jitter | Space retries farther apart and spread them across time |
| Circuit breaker | Temporarily stop calls to a failing dependency |
| Token bucket | Limit how quickly requests can be issued |
| Load shedding | Reject work before queues overwhelm the service |
| Backpressure | Signal producers to slow down |

### 📊 Mean, median, and tail latency

Request duration varies with scheduling, network retransmissions, garbage collection, disk access, and competition for limited resources. A distribution conveys more than one average.

| Metric | Interpretation |
|---|---|
| Mean | Sum of all durations divided by request count |
| p50 | Median, or a typical request duration |
| p95 | About 95% of requests finish within this time |
| p99 | About 99% finish within this time |
| p99.9 | Roughly one request in 1,000 exceeds this threshold |
| p99.99 | Roughly one request in 10,000 exceeds this threshold |

**Why Amazon stopped at p99.9:** as described in the chapter, very slow requests often affect valuable customers with substantial account data. Amazon found further optimization at p99.99 too costly for the extra benefit because extreme tail values can be influenced by rare and hard-to-control events.

### 🐢 User impact and tail amplification

Slow responses can change user behavior. The chapter cautions that empirical studies differ and that confounding factors, such as the content shown on a page, can distort conclusions about latency and conversion rates.

An operation that calls several backend services in parallel must wait for the slowest required result. That makes a rare slow call more visible in the end-to-end service.

> [!example] 🔭 Beyond the book 🤖 · Ten parallel calls
>
> If 10 independent backend calls each have a 1% chance of being slow, the probability of at least one slow call is `1 − 0.99^10 ≈ 9.56%`. Real calls may be correlated, so this calculation is an illustration of amplification under independence.

### 🎯 SLOs and SLAs

A **service level objective (SLO)** sets a measurable target, such as p99 response time below 1 second or at least 99.9% successful valid requests. A **service level agreement (SLA)** is a contract describing commitments and consequences for failing them.

### 🧮 Computing percentiles

For a small collection of observations, sort the values and locate the desired rank. For high-volume metrics, use a histogram or another mergeable percentile estimation structure.

> [!warning] 📊 Averaging percentiles
> Percentiles from different machines or time intervals cannot generally be averaged to obtain the overall percentile. They are rank statistics over different populations. Merge the underlying observations or matching histogram bucket counts, then calculate the percentile from the combined population.

> [!example] 🧮 Example 🤖 · Two servers with unequal traffic
>
> Server A handles 100 fast requests, all at 10 ms. Server B handles 1 request at 1,000 ms. Averaging the two p95 values gives 505 ms. In the combined set of 101 requests, p95 is 10 ms. The two servers contribute very different numbers of observations.

### 🧪 Interview Q&A

**Q1:** How does materializing a home timeline improve performance, and when is fan-out on read useful?

**Q2:** Why might a team optimize p99.9 without optimizing p99.99?

**Q3:** Why is averaging latency percentiles across machines incorrect?

**Q4 (🤖):** Why can a service stay overloaded after its original traffic spike has ended?

> [!answer]- 📋 Answers
>
> **A1:** Materialization shifts the work to publication time and lets reads use a prepared timeline. Authors with huge follower counts can be handled separately and their posts merged during reads to avoid millions of individual updates.
>
> **A2:** Extreme tail events can be disproportionately difficult to improve. The benefit must justify the cost, as illustrated by Amazon's choice in the chapter.
>
> **A3:** Each percentile comes from a distinct request population. Combine the raw observations or compatible histogram counts and determine the desired rank from the resulting distribution.
>
> **A4:** 🤖 Timeouts may trigger retries that produce extra traffic, maintain long queues, and cause additional timeouts. Backoff, admission limits, or load shedding can break the feedback loop.

---

## 🛡️ Reliability and fault tolerance

*Printed pp. 43–49*

### 🚦 Fault, failure, and fault tolerance

A **fault** occurs in one component. A **failure** occurs when the overall service ceases to meet its required behavior. The distinction depends on the system boundary.

```mermaid
flowchart TD
    F["One worker crashes"] --> R{"Can another worker resume the task?"}
    R -->|"Yes, with correct results"| T["Fault tolerated"]
    R -->|"No"| S["Service failure"]
    classDef warning fill:#FEF3C7,stroke:#B45309,color:#0F172A
    class F warning
    classDef action fill:#DBEAFE,stroke:#2563EB,color:#0F172A
    class R action
    classDef success fill:#DCFCE7,stroke:#15803D,color:#0F172A
    class T success
    classDef failure fill:#FEE2E2,stroke:#DC2626,color:#0F172A
    class S failure
```

> [!warning] ⚠️ Single point of failure
> A **single point of failure (SPOF)** is a component whose failure can bring down the required service. Fault tolerance has explicit limits, such as surviving the loss of one out of three nodes.

Fault injection and chaos engineering deliberately exercise failure-handling behavior. A timeline worker crash, for example, should be recoverable without losing or duplicating delivery effects. Security incidents and irreversible damage require especially strong prevention.

### 💾 Hardware faults and redundancy

Disk, power supply, memory, CPU, network, and entire datacenter faults can affect a system. Even rare component faults become routine across a sufficiently large fleet.

The disk statistics cited in the chapter distinguish two outcomes:

| Failure measurement | HDD | SSD |
|---|---|---|
| Annual whole-drive failure rate | Roughly 2–5% | Roughly 0.5–1% |
| Uncorrectable bit errors | Lower rate in the cited studies | Roughly one event per drive per year in the cited studies |

An SSD can have a lower whole-device failure rate and a higher rate of uncorrectable bit errors. These metrics measure different failure modes. The cited figures are from the studies discussed in the book.

**Redundancy** adds spare capacity or extra copies so that a fault in one component can be tolerated. RAID, dual power supplies, and replicated nodes are examples. Redundancy is most effective when faults are independent. Shared power, a shared rack, or a shared availability zone can create correlated faults.

Distributed redundancy can also make **rolling upgrades** possible: remove or restart one node while healthy nodes continue serving requests.

### 🐛 Software faults

Software faults are often correlated because replicas run the same code. A malformed input, a hidden assumption, a resource leak, or a faulty dependency can affect several instances together.

- 🪫 **Resource exhaustion** can consume memory, CPU, disk, or connection capacity.

- 🌊 **Cascading failure** occurs when one component's slowdown overloads others.

- 🧩 Unexpected interactions can appear only in the full deployed system.

> [!success] 🛡️ Limiting software failures
> Test assumptions, isolate failures, monitor production behavior, and avoid feedback loops. Replication alone cannot eliminate a fault common to every replica.

### 👥 Humans and reliability

Operators interact with complex systems and can make mistakes under pressure. Useful defenses include testing, gradual releases, quick rollback, monitoring, and clear interfaces. Blameless postmortems examine how a mistake became possible and identify improvements to the surrounding system and organization.

Reliability requirements depend on the consequences of failure. A brief interruption might be tolerable while permanent data loss or inaccurate financial records could have serious effects. The chapter's Horizon accounting example shows the harm that follows when software outputs are treated as infallible.

---

## 📈 Scalability

*Printed pp. 49–52*

Scalability describes how efficiently a system can cope with a particular kind of demand growth. Start with the actual workload and bottlenecks before investing in architectural changes.

### ⚖️ Understanding load

Useful parameters can include throughput, concurrent users, data volume, read-to-write ratio, cache hit rate, or the distribution of items per user. Two workloads with the same byte throughput can require very different architectures because request sizes and rates differ.

Ask two related questions:

1. If load increases while hardware remains fixed, how does performance change?
2. If load increases while performance targets remain fixed, how many additional resources are needed?

> [!info] 📈 Linear scalability
> **Linear scalability** means that doubling resources lets the system handle approximately twice the load at the same performance level. Coordination overhead and bottlenecks can make scaling less efficient, so cost may grow faster than load.

### 🖥️ Shared-memory, shared-disk, and shared-nothing architectures

| Model | Resources | Benefit | Limitation |
|---|---|---|---|
| Shared memory / scale up | One more powerful machine with shared RAM | Relatively simple coordination | Hardware cost and bottlenecks limit growth |
| Shared disk | Multiple compute nodes with shared disk storage | Compute nodes share data | Storage contention and locking overhead |
| Shared nothing / scale out | Independent nodes, each with CPU, RAM, and storage | Potential for efficient growth and geographic fault tolerance | Sharding and distributed coordination add complexity |

```mermaid
flowchart TB
    subgraph A["Shared memory"]
        CPU1["CPU cores"] --> RAM["Shared RAM and disk"]
    end
    subgraph B["Shared disk"]
        N1["Compute A"] --> D["Shared disk"]
        N2["Compute B"] --> D
    end
    subgraph C["Shared nothing"]
        X["Node A: CPU, RAM, disk"] <-->|"Network coordination"| Y["Node B: CPU, RAM, disk"]
    end
    classDef action fill:#DBEAFE,stroke:#2563EB,color:#0F172A
    class CPU1,N1,N2 action
    classDef stored fill:#DCFCE7,stroke:#15803D,color:#0F172A
    class RAM,D stored
    classDef combined fill:#EDE9FE,stroke:#7C3AED,color:#0F172A
    class X,Y combined
```

**Cloud-native separation of storage and compute:** some databases place storage behind a distributed service with a database-specific API. Multiple compute nodes can access that service. Unlike a generic shared filesystem or block device, the storage API can be designed around the database's coordination and persistence needs. The actual division of responsibilities varies by implementation.

### 🌱 Principles for scalability

An appropriate architecture depends on the application and its expected growth. Reconsider architectural choices as demand increases substantially. Independent components can scale separately, but their boundaries must reflect the work they perform and the data they need.

> [!success] 🌱 When simple scaling works
> A single database or manual scaling can be an appropriate choice for modest, predictable workloads. Autoscaling and sharding have costs in complexity and operational effort.

---

## 🛠️ Maintainability

*Printed pp. 52–56*

A long-lived system must survive changing requirements, dependencies, platforms, and teams. Much of its lifetime cost comes from operating and evolving it. The chapter groups this work into three qualities.

### 🔧 Operability

Operability makes routine operations straightforward and gives engineers a useful way to investigate exceptional cases.

- 🔭 Make system behavior observable and routine procedures predictable.

- 📚 Provide clear documentation, helpful defaults, and administrative overrides.

- 🛟 Support automatic recovery when appropriate and retain ways to intervene manually.

- 🖥️ Avoid dependence on individual machines when uninterrupted maintenance is required.

**Why good operations matter:** a capable operations team can detect faults, use workarounds, and recover from some software limitations. Well-designed software still depends on competent deployments, monitoring, maintenance and recovery processes.

> [!example] 🔭 Beyond the book 🤖 · MQTT reconnects
>
> A Go MQTT service that occasionally fails to reconnect can be monitored and temporarily recovered by an operator until its software is fixed. A service with automatic reconnect still depends on correct configuration, observability, and an effective incident response process.

> [!warning] 🧑‍🔧 Automation and manual control
> Automation reduces repetitive work. Exceptional cases can become harder to diagnose, making human expertise and manual controls valuable.

### 🧩 Simplicity

A system becomes easier to maintain when engineers can understand it and reason about changes. Complexity creates hidden assumptions, unpredictable interactions, and a higher risk of introducing faults.

**Essential complexity** comes from the problem domain. **Accidental complexity** comes from the selected tools or implementation approach. The boundary can shift as tools improve.

Abstraction helps hide implementation detail behind an understandable interface. SQL is an example: it allows developers to express queries while the database handles storage structures and coordination internally.

### 🔄 Evolvability

Evolvability is the ability of a system to adapt to new requirements. Loose coupling, understandable abstractions, refactoring, and testing make changes easier. Reversible choices reduce the risk of a change, while irreversible changes require more care.

### 🧪 Interview Q&A

**Q1:** Can SSDs fail less often as whole drives while having more uncorrectable bit errors?

**Q2:** What makes redundancy effective, and why can replicas fail together?

**Q3:** How does cloud-native shared storage differ from a traditional shared-disk architecture?

**Q4:** Why can a skilled operations team compensate for some software limitations, and why does software still need good operations?

> [!answer]- 📋 Answers
>
> **A1:** Yes. A whole-drive failure and an uncorrectable bit error are different measurements. The studies in the chapter report a lower annual device failure rate for SSDs alongside a higher uncorrectable error rate.
>
> **A2:** Extra components or copies keep the service available if one component fails. Independent failure domains help. Shared infrastructure or identical software defects can cause correlated faults across replicas.
>
> **A3:** The compute nodes use a specialized storage-service API built for the database rather than relying solely on a generic shared volume. This can change how storage and transaction work are coordinated and avoid traditional locking bottlenecks.
>
> **A4:** Good operations can detect problems, intervene, and maintain effective recovery procedures. Even robust software depends on healthy infrastructure, sound configuration, monitoring, and deployment practices.

## 🧠 Chapter recall

> [!todo] 🧠 Recall answers pending
> Reading is complete. The learner's three explain-back answers are deferred and are tracked in [[System Design/Designing Data-Intensive Applications/README#❓ Open Questions|Open Questions]]. Update this section and the relevant concepts when those answers arrive.

## 📋 Quick Reference

| Term | Meaning |
|---|---|
| 📬 **Fan-out** | One operation causing multiple downstream operations |
| 🗃️ **Materialization** | Store computed results for cheaper reads |
| 🚀 **Throughput** | Work processed per time unit |
| 🐢 **Tail latency** | Response times of the slowest fraction of requests |
| 🎯 **SLO / SLA** | Measurable service target / contractual commitments and consequences |
| 🛡️ **Fault tolerance** | Maintain required service despite specified component faults |
| 🧰 **Redundancy** | Extra components or copies to tolerate failures |
| 📈 **Scale up / out** | Increase one machine's resources / add independent machines |
| 🛠️ **Operability / simplicity / evolvability** | Ease of running, understanding, and changing a system |

## 🧠 Things to Remember

- 📊 A workload's shape determines its performance and scaling requirements.

- 📬 Moving computation from reads to writes changes where the system spends resources.

- ⏱️ Response-time distributions reveal slow requests hidden by averages.

- 🛡️ Redundancy depends on failure independence and the type of fault being tolerated.

- 👥 Reliability involves technology, operators, and organizational decisions.

- 🛠️ Long-term maintainability requires deliberate attention to operations, complexity, and change.

## 💡 Pro Tips 🤖

- 📈 Track workload and latency distributions together so you can relate a slowdown to demand.

- 🪣 Keep aggregation windows and histogram buckets compatible across service instances.

- 🧪 Test what a failover actually guarantees, including whether the work was lost or repeated.

- ↩️ Design changes with a practical rollback path when feasible.

## 🔗 Related Topics

- 📘 [[01 - Trade-Offs in Data Systems Architecture]] — deployment models and operational trade-offs.

- 🗓️ [[System Design/Designing Data-Intensive Applications/README|DDIA reading tracker]] — chapter checkpoints, reading questions, and deferred recall.
