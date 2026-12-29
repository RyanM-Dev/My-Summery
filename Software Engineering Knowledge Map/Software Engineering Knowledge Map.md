# Software Engineering Knowledge Map

**First review · 2026-12-02**

## 🧭 Software Engineering Knowledge Map

**Platform engineering comes first** · Learner decision, 2026-12-02.

🟢 Working · 🟡 Familiar · ⚪ Unassessed · 🔵 Strong · ○ New to me. See [[#Read the levels]] for the evidence behind each level.

```mermaid
mindmap
  root((Software engineering))
    🛠️ Platform engineering
      🐧 Runtime foundations
        🟢 Choose systemd operations
        🟡 Resolve symbolic links
        🟡 Shell scripting basics
        🟡 Explain Kubernetes components
        🟡 Set up local Kubernetes
      🚀 Delivery and operations
        🟡 Git to CI to container image
        🟡 SSH access and firewall exposure
        ⚪ Diagnose network reachability
        ⚪ Recover a failed rollout
      🧰 Developer self-service
        ⚪ Create a reusable service template
        ⚪ Provision a repeatable environment
        ⚪ Validate onboarding with a developer
    💻 Go and services
      🟡 Trace a gRPC request
      🟡 Configure a Go MQTT client
      🟡 Cancel a blocked goroutine
    📡 Messaging and IoT
      🟡 Publish and observe device messages
      🟡 Validate incoming messages
      ⚪ Handle redelivery after reconnect
    🗃️ Data systems
      🟢 Distinguish OLTP and OLAP workloads
      🟡 Query a relational database
      🟡 Read latency percentiles
      🟡 Explain scalability trade-offs
      🟡 Explain fault tolerance
      🟡 Explain maintainability
      ⚪ Diagnose a slow query
    🧪 Quality and collaboration
      🟡 Run a Go service check
      ⚪ Design a regression test
      ⚪ Agree acceptance criteria
```

Your recorded foundation is Go backend development with gRPC, relational databases, Docker, Git and CI/CD. The clearest practical evidence is in your Go/MQTT project. Your Linux tracker also records specific questions you answered independently about systemd and shell history. Shell scripting is an explicit development goal. Kafka and the document model are areas your study profile asks to introduce from the beginning. [[Linux/The Software Developer’s Guide to Linux/AI Prompt - SDGL#👤 Learner profile|Linux profile]] · [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA#👤 Learner profile|DDIA profile]]

## Goals and order

| Track | Outcome | Current evidence of direction |
| --- | --- | --- |
| **1 · Platform engineering** | 🤖 Give a developer a repeatable way to build, deploy and check a service. | First priority confirmed by the learner on 2026-12-02. |
| Supporting track · DevOps | Deploy, troubleshoot and recover a service independently. Reinforce Linux and delivery skills through operational work and complete a local project before leaving Kubernetes. | [[DevOps/DevOps Study Plan\|DevOps study plan]] · [[Linux/The Software Developer’s Guide to Linux/README#🐚 Shell Scripting Track\|Linux scripting track]] |
| Go backend and IoT | Take a device message from the broker through validation into observable backend state. | [MQTT practice tracker][mqtt], lessons 4–6 |
| Data systems | Explain operational and analytical workloads and use their different requirements to reason about data design. | [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA reading and recall]] |

Linux and Kubernetes support the platform goal. Backend and data systems remain active tracks with independent resume points.

## Read the levels

⚪ **Unassessed** · available evidence leaves the task open. ○ **New to me** · recorded as new by the learner. 🟡 **Familiar** · studied, explained in part, or performed with guidance. 🟢 **Working** · independently applied to a representative case. 🔵 **Strong** · independently adapted or diagnosed across multiple cases. A professional background can be established while the evidence for a specific advanced task is still open.

## Skill evidence

The target column gives proposed working depth for the linked goal. **Open** means its required depth still needs a decision. A check in the last column is a suggested way to assess the skill.

### 🤖 Platform engineering tasks to assess

The Linux and delivery rows below record your current foundation. These three tasks assess whether another developer can use what you build.

| Skill | Current | Proposed target | Evidence needed / next check |
| --- | --- | --- | --- |
| Create a reusable service template | ⚪ Unassessed | Working | Start a second service from the same template and run its build and health check. |
| Provision a repeatable environment | ⚪ Unassessed | Working | Recreate a disposable environment from versioned configuration and verify the service starts. |
| Validate onboarding with a developer | ⚪ Unassessed | Working | Observe a developer following the instructions. Record where they needed help and verify one improvement. |

### Programming and backend services

| Skill | Current | 🤖 Target | Evidence | 🤖 Next check |
| --- | --- | --- | --- | --- |
| Configure a Go client and establish an MQTT 5 connection | 🟡 Familiar, tested course implementation | Backend · working | Nov 14 · learner reported testing typed configuration and connection, lessons 2–3. [Practice tracker][mqtt] | Change the broker address and distinguish a configuration error from a connection failure. |
| Choose a key and representation for a device lookup | ⚪ Unassessed | Backend · working | Nov 26 · device-view store implemented, rationale unrecorded. [Practice tracker][mqtt] | Explain key choice, lookup cost and ownership of the stored value. |
| Stop a goroutine when its caller cancels | 🟡 Familiar, reading | Backend · working | Dec 8 · read through printed p. 120, including cancellation during blocked sends and receives in the or-done pattern. [[Go/Concurrency in Go/README\|Reading checkpoint]]. MQTT lesson 7 is pending. | Show how a blocked receive or send exits. |
| Trace a synchronous service request across a gRPC boundary | 🟡 Familiar, recorded background | Backend · working | [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA#👤 Learner profile\|Profile]] identifies synchronous gRPC services as established experience. | Trace the reference client → Order → payment adapter → Payment. Identify who owns the deadline and where the caller sees an error. [[Go/gRPC Microservices in Go - Refactored/README\|Project]] |
| Validate inbound device messages and dispatch accepted input | 🟡 Familiar, implementation in progress | Backend · working | Nov 26 · contracts and validation in place, store and service implemented. Receive-loop wiring and broker demonstration pending. [Practice tracker][mqtt] | Send one valid message and one invalid message. Explain which can change the device view. |

### Data, distributed systems and messaging

| Skill | Current | 🤖 Target | Evidence | 🤖 Next check |
| --- | --- | --- | --- | --- |
| Query a relational database | 🟡 Familiar, recorded background | Data · working | [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA#👤 Learner profile\|Profile]] records PostgreSQL and MySQL experience. | Walk through a query you wrote and explain its joins. |
| Model a sale and its device relationship | ⚪ Unassessed | Data · working | Specific schema decision open. | Show the key and constraint that preserve the relationship. |
| Diagnose a slow query using its execution plan | ⚪ Unassessed | Data · open | No attributable plan analysis located in the reviewed records. | Compare estimated and actual rows for one query. |
| Interpret response-time percentiles and tail latency | 🟡 Familiar, reading | Data / operations · working | Dec 19 · learner confirmed reading all of DDIA Ch.2, including percentile computation, performance metrics, and tail latency. Application unassessed. [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA session 11]] | Explain why p99 can matter when a request calls several backend services. |
| Identify appropriate load metrics and explain scaling trade-offs | 🟡 Familiar, reading | Data · working | Dec 19 · reported completing DDIA Ch.2, including scalability and resource trade-offs. [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA session 11]] | Compare scaling up and scaling out for a growing vending fleet. |
| Explain fault tolerance and correlated failures | 🟡 Familiar, reading | Data / operations · working | Dec 19 · confirmed Ch.2 complete, including hardware and software faults and redundancy. [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA session 11]] | Explain why replicated instances may fail on the same input. |
| Reason about operability, simplicity, and evolvability | 🟡 Familiar, reading | Data / operations · working | Dec 19 · reported reading maintainability through the chapter summary. [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA session 11]] | Explain how a service design supports operations and later changes. |
| Distinguish an operational write from an analytical query | 🟢 Working for this comparison | Data · working | Nov 21 · three valid OLTP/OLAP differences in recall. Bulk ETL writes and latency versus throughput needed clarification. [[System Design/Designing Data-Intensive Applications/README#🗓️ Session Log\|DDIA recall]] | Explain why a dashboard scan can interfere with checkout traffic. |
| Publish and observe a simulated device message | 🟡 Familiar, tested practice | IoT · working | Nov 15 · learner tested publish/subscribe and the simulator with personal edits. [Practice tracker][mqtt] | Change the subscription and predict which device messages arrive. |
| Handle redelivery after a device reconnects | ⚪ Unassessed | IoT · working | Recovery experiments are later lessons. [Practice tracker][mqtt] | Explain the guarantee first, then demonstrate whether processing the same event twice repeats a side effect. |
| Choose Kafka offset-commit behavior or a replication policy | ⚪ Unassessed | Data · open | [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA#👤 Learner profile\|Profile]] records the Kafka material as unstudied. | Explain what can repeat if a consumer exits after writing a result and before committing. |

### Linux, networks and delivery

| Skill | Current | 🤖 Target | Evidence | 🤖 Next check |
| --- | --- | --- | --- | --- |
| Choose whether to reload, restart, enable or start a service | 🟢 Working for the conceptual decision | Linux · working | Nov 17 recall, logged Nov 18 · distinguished all four operations and host versus container PID 1. [[Linux/The Software Developer’s Guide to Linux/README#🗓️ Session Log\|SDGL log]] | Choose an operation after a config edit and another for boot persistence. |
| Inspect file ownership and set an exact mode | 🟡 Familiar | Linux · working | Dec 29 · Independently recalled `ls -l`. On retry recalled comma-separated symbolic assignments with `=`. The exact permission values need review. [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-29 — Kubernetes and Linux recall\|Recall record]] | Set and verify `rw-r-----` using symbolic permissions on a practice file. |
| Explain how a symbolic link resolves | 🟡 Familiar | Linux · working | Nov 19 · investigated a relative target. Dec 3 explain-back · described using a stable config pathname and predicted that a hard link survives removal of the original name. [[Linux/The Software Developer’s Guide to Linux/README#🗓️ Session Log\|SDGL log]] Also reported finishing *Linking Files*, covering inodes and both link types. [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#Date not reported — CompTIA Linking Files completed\|CompTIA study record]] | Predict what happens after moving the link to another directory. |
| Write a robust shell entrypoint | 🟡 Familiar with scripting basics | DevOps · working | [[Linux/The Software Developer’s Guide to Linux/AI Prompt - SDGL#👤 Learner profile\|Explicit self-assessment]] and shell practice goal. | Pass an argument containing spaces and preserve the child process exit status. |
| Explain the roles of Kubernetes components | 🟡 Familiar | DevOps · working | Dec 24 · Identified scheduler, Service and per-node coverage. On retry identified StatefulSet, Secret and ConfigMap and distinguished separate storage. Dec 29 · Named kubectl and kubelet independently. Named the container runtime on retry. PV/PVC still need review. [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-29 — Kubernetes and Linux recall\|Recall record]] [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-24 — Kubernetes recall\|Recall record]]. | Explain how a replacement Pod gets its data back and who starts its containers. |
| Start and inspect a local Kubernetes cluster | 🟡 Familiar | DevOps · working | Dec 24 · Restarted Minikube, installed standalone kubectl with guidance and verified kvm-lab Ready and client v1.37.0. [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-24 — Kubernetes recall\|Practice record]]. | Inspect system Pods and explain their status. |
| Isolate a DNS, socket or port-exposure problem | ⚪ Unassessed for diagnosis | Linux · working | [[Linux/The Software Developer’s Guide to Linux/README#✅ What You Already Know\|Tracker]] lists DNS, ports and firewall concepts. | Show the observation that distinguishes name resolution from TCP reachability. |
| Deliver a change through Git, CI and a container build | 🟡 Familiar, recorded background | DevOps · working | [[Linux/The Software Developer’s Guide to Linux/AI Prompt - SDGL#👤 Learner profile\|Profile]] records all three. Jenkins episodes 106–108 and AWS were deferred. [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions\|Study record]] | Trace a real commit → CI run → image → deployment. Identify the stages you operated. |
| Recover a failed rollout using logs and health signals | ⚪ Unassessed | DevOps · working | Independent rollout and recovery example open. | Show which signal justified rollback and how you checked recovery. |

### Quality, security and collaboration

| Skill | Current | 🤖 Target | Evidence | 🤖 Next check |
| --- | --- | --- | --- | --- |
| Run a Go service check and interpret its result | 🟡 Familiar, tested course practice | Backend · working | Nov 14–15 · learner reported testing lessons 0–4. Nov 26 · lesson 5 checks passed, broker demo outstanding. [Practice tracker][mqtt] | Explain which behavior the passing check exercises and what still needs the broker. |
| Design a regression test or use a profile to locate a bottleneck | ⚪ Unassessed for both | Backend · open | Lesson 6 test files exist. Authorship, test-design rationale and profiling evidence are open. [Practice tracker][mqtt] | Bring one failing-before/passing-after test or a profile that changed a diagnosis. |
| Explain SSH key access and firewall exposure | 🟡 Familiar | DevOps · working | Nov 17 · learner reported studying server-administration notes 1–3. [[Linux/The Software Developer’s Guide to Linux/README#🗓️ Session Log\|SDGL log]] | Explain how to verify effective access in a disposable environment. |
| Review a design and agree acceptance criteria with a colleague | ⚪ Unassessed | Backend · open | An attributable review decision is still needed. | Describe one requirement you clarified, the change requested, and how the team verified it. |

## 🤖 What to Learn — Platform Engineering

1. **Now — trace one service delivery.** Use a Go service you know. Follow its commit through CI to a built image and a running workload. Record the command, file or job at each step and identify one manual step a platform could remove.
2. **Next — make that step reusable.** Put the repeated configuration or command in a small service template. A second sample service should build and pass its health check using the same workflow.
3. **Later — test the developer experience.** Have a developer try the documented path in a disposable environment. Use the first point where they need help to improve the template or instructions.

### Resume points for supporting tracks

1. **DevOps — Kubernetes.** Follow the current phase in the [[DevOps/DevOps Study Plan|DevOps study plan]].
2. **Backend — one end-to-end Go message.** Resume MQTT lesson 6, step 4. Connect the receive loop to the device-view service. Done when an accepted message updates the expected device and you can explain what happened. Track the outstanding lesson 5 broker demonstration separately. [Practice tracker][mqtt]
3. **Data systems — Chapter 3.** Resume DDIA at printed p. 69 (PDF p. 93), in The Object-Relational Mismatch. The Chapter 2 reference is saved and its recall answers are deferred. Chapter 1 reading and recall remain deferred. [[System Design/Designing Data-Intensive Applications/README|DDIA tracker]]
4. **Go concurrency — Katherine Cox-Buday, *Concurrency in Go*.** As of 2026-12-08, chapters 1–3 are read and chapter 4 is read through printed p. 120 [PDF 134], at the opening of tee. **Still to read:** the rest of chapter 4, chapters 5–6 and Appendix A. Resume at printed p. 121 [PDF 135]. [[Go/Concurrency in Go/README|Book tracker]] · [[Go/Concurrency in Go/Go Concurrency Handbook Sprints|Whole-book reference sprints]]

[mqtt]: <../../../Code/robot-market/mqtt-5-learning/PROGRESS.md>
