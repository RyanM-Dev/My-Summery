# Software Engineering Knowledge Map — Temporary Sprint Plan

**All nine map-building sprints are complete.** On 2026-12-02 the learner chose platform engineering first. Resume at [[Software Engineering Knowledge Map/Software Engineering Knowledge Map#🤖 What to Learn — Platform Engineering|the platform engineering plan]].

Use this checklist while building the first map. Keep lasting assessments in the map and dated evidence in the owning study or project record. Follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map|the map prompt]] for ratings and updates.

## 🤖 Proposed sprints

Start with the learner’s goals. The order of the domain sprints below is provisional. Move the domain that matters most to the front after Sprint 1.

| Done | Sprint | Topics and starting sources | Finish line |
| --- | --- | --- | --- |
| ☑ | 1 · Goals and scope | Review the learner’s stated goals and active study plans. Use the [[Linux/The Software Developer’s Guide to Linux/README#📖 What to Learn\|SDGL staged plan]] as a model for connecting a prerequisite to an outcome. | Open the map with the learner’s goals, the tasks each goal requires, and any undecided priorities. Agree which domain comes first. |
| ☑ | 2 · Programming and Go | Data structures, algorithmic cost, error handling, interfaces, concurrency and cancellation. Start with [[Go/Learning Go/README\|Learning Go]] and [[Go/Concurrency in Go/README\|Concurrency in Go]]. | Map concrete tasks such as choosing a data structure or stopping a goroutine. Link the learner’s work wherever a rating is assigned. |
| ☑ | 3 · Backend services and design | HTTP and gRPC contracts, validation, service boundaries, dependencies and design trade-offs. Start with [[Go/gRPC Microservices in Go - Refactored/README\|the gRPC project]]. | Trace one relevant request through a service. Record which parts the learner can implement, explain or diagnose. |
| ☑ | 4 · Data and storage | SQL, schema design, joins, transactions, indexes, query plans, caching and search where relevant. Start with the [[Database/Postgresql/AI Prompt - PostgreSQL\|PostgreSQL]] and [[Database/Mysql/AI Prompt - MySQL\|MySQL]] prompts. | Give query writing, data modeling and performance diagnosis separate entries wherever the evidence differs. |
| ☑ | 5 · Distributed systems, messaging and IoT | Replication, consistency, delivery guarantees, retries, idempotency and device reconnects. Consult [[System Design/Designing Data-Intensive Applications/README\|DDIA]], [[Brokers/Kafka/Kafka The Definitive Guide/README\|Kafka]] and [[Brokers/MQTT/AI Prompt - mqtt\|MQTT]]. | Use a failure scenario relevant to a goal. Assess explaining the guarantee and handling the failure in code separately. |
| ☑ | 6 · Linux and networking | Shell, processes, services, permissions, filesystems, DNS, sockets and network troubleshooting. Start with the [[Linux/The Software Developer’s Guide to Linux/README#🧭 DevOps Linux Map\|DevOps Linux map]] and follow its session evidence. | Reconcile goal-relevant tasks with the source record. Preserve distinctions such as configuring a service versus diagnosing why it failed. |
| ☑ | 7 · Delivery, infrastructure and operations | Git workflows, Docker, CI/CD, Kubernetes, provisioning, observability and incident response. Start with the [[DevOps/NaNa/AI Prompt - NANA DevOps\|Nana course]] and [[Git/AI Prompt - Git\|Git]] prompts. | Follow one change from commit through deployment and recovery. Mark the stages the learner has performed and where evidence remains open. |
| ☑ | 8 · Quality, security and collaboration | Test design, debugging, profiling, authentication, authorization, secrets handling, code review, requirements and communicating design decisions. Use learner-authored tests, fixes, reviews or project accounts. | Map the relevant tasks to specific examples. Link an existing skill row wherever an earlier sprint already assessed it. |
| ☑ | 9 · Review and learning plan | Review domain coverage against the goals, merge duplicate rows, and reconcile conflicting evidence. | Publish the Mermaid overview, strengths, priority gaps and Now / Next / Later plan. Verify the links and give the first learning action an observable success condition. |

## Running one sprint

1. Open the first agreed pending sprint and read the linked sources. Pick the tasks that matter to an active goal and include documented strengths found along the way.
2. Draft the skill rows from available evidence. A proposed topic above is a candidate for assessment. Missing evidence stays **unassessed**. Ask for one concrete example if it would change a priority or rating.
3. Save the sprint’s result in the map. Check its finish line, mark the row complete, and update **Next session** with the next sprint or the exact point to resume. Stop there until the learner starts the next sprint.

After Sprint 9, use the map prompt for ongoing maintenance. This checklist can be archived when the learner is ready.
