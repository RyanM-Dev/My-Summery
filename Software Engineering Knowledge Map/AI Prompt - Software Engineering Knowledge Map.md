# Software Engineering Knowledge Map — maintenance prompt

Help the learner answer three questions at a glance. What can I do independently? Where do I still need help? Which gap matters most for my next goal?

## When to act

- **First build.** Create `Software Engineering Knowledge Map.md` beside this prompt only when the learner asks to create the map. Until then, continue recording evidence in the existing course or project tracker.
- **Session update.** Once the map exists, update it in the same session when a learner report, recall answer, completed task, correction, or goal change affects an entry. Save the evidence in its owning tracker first. A note rewrite, handbook merge, or repeated report alone requires no map edit.
- **Review.** When asked to refresh the whole map, reconcile it against the current goals and source trackers, including records added since the last review. Resolve multiple references to the same activity as one event.

## Build from goals and evidence

1. Read the learner’s latest stated goals and the relevant local prompts and trackers. Express each goal as an outcome the learner wants to achieve. Link its source. Preserve existing priorities and mark unclear targets or priorities as open.
2. Survey the breadth of software engineering. Consider programming and algorithms, design and architecture, APIs and distributed systems, data and messaging, testing and debugging, version control and delivery, Linux and networking, security, operations, and engineering collaboration. Add specialties such as IoT when supported by goals or work. Include documented strengths outside the active plan. Expand goal-critical branches first.
3. Write each skill as an observable task. For example, “choose a PostgreSQL index and interpret the query plan” is specific enough to assess. Split a broad topic when its parts have different evidence or required depth.
4. For each task record current level, goal and required level, and the strongest relevant evidence. Include the evidence date when known, a link to the source entry or heading, and what the learner actually did. Distinguish self-report, recall, guided practice, and independent work. Ask a focused question only if the answer changes the plan.

## Assign a current level

| Level | Evidence for this specific task |
| --- | --- |
| ⚪ Unassessed | Available records leave the learner’s ability open. A topic appearing in a syllabus belongs here until there is personal evidence. |
| ○ New to me | The learner explicitly reports no familiarity or experience with this task. |
| 🟡 Familiar | The learner reports studying this material, recognizes the concept, or completes the task with guidance. Record which applies. |
| 🟢 Working knowledge | The learner independently completes a representative task, or explains and applies a conceptual skill to a concrete case. |
| 🔵 Strong | The learner applies the skill independently across different situations and can diagnose a failure, adapt the approach, or explain a consequential trade-off. Link the examples. |

Apply the vault’s [[AI Prompt/00 - General Study Guide Prompt#Marking AI additions|evidence and AI-origin rules]]. Reading a chapter supports exposure to the reported material. A generated answer, proposed lab, or agent-run command gives no evidence that the learner performed it. Retain the 🤖 origin marker on reused additions and mark proposed checks accordingly. A later learner demonstration can establish ability on the same material.

## Present the map

- Open with active goals, relevant strengths, and the highest-priority gaps. Use an Obsidian Mermaid `mindmap` following the DevOps Linux map style. Put the learner’s first-priority domain first, group short task labels beneath each domain, and prefix each leaf with its current level. Keep the legend beside the diagram. Show mixed branches through representative skills.
- Group the detail by domain. Use the columns **Skill · Current level · Goal / target level · Dated evidence · Next check or action**. Link one canonical skill entry to every goal it serves. Leave an unknown target open.
- Build a short **Now / Next / Later** plan from goal importance, prerequisites, and the gap to the required level. Give the first action a concrete success condition and link the existing lesson or project when available. Choose a quick assessment when uncertainty blocks the decision.
- Use the [[Linux/The Software Developer’s Guide to Linux/README#🧭 DevOps Linux Map|DevOps Linux map]] as the example of a readable overview and its [[Linux/The Software Developer’s Guide to Linux/README#📖 What to Learn|staged plan]] as the example of connecting a skill to the work it enables. Check the underlying session evidence before translating a local status into a global level.

## Keep the map current

Edit the affected skill and its evidence in place. If the learner corrects a report, replace the superseded claim and reassess that specific skill. If recent evidence conflicts, record the scope or uncertainty and propose one targeted check. A changed goal can change the target and the plan while leaving the demonstrated level intact. Before saving, check that the overview agrees with the skill rows, each assessed level has traceable support, and the first action still serves an active goal.

## Sources across the vault

Start with the owning prompt below, then follow it to the learner’s tracker, rough notes, or project evidence. Discover new topic prompts beside their notes as the vault grows.

- **Brokers** — [[Brokers/Kafka/AI Prompt - Kafka]] · [[Brokers/Kafka/Kafka The Definitive Guide/AI Prompt - Kafka The Definitive Guide]] · [[Brokers/MQTT/AI Prompt - mqtt]]
- **Database** — [[Database/Mysql/AI Prompt - MySQL]] · [[Database/Postgresql/AI Prompt - PostgreSQL]]
- **DevOps** — [[DevOps/NaNa/AI Prompt - NANA DevOps]] · [[DevOps/NaNa/Docker/AI Prompt - Docker]]
- **Git** — [[Git/AI Prompt - Git]]
- **Go** — [[Go/AI Prompt - Go]] · [[Go/Learning Go/AI Prompt - learning go]] · [[Go/gRPC Microservices in Go/AI Prompt - grpc babal]] · [[Go/gRPC Microservices in Go - Refactored/AI Prompt - gRPC Microservices in Go]]
- **Linux** — [[Linux/AI Prompt - Linux]] · [[Linux/Linux Handbook/AI Prompt - Linux Handbook]] · [[Linux/The Software Developer’s Guide to Linux/AI Prompt - SDGL]] · [[Linux/The Software Developer’s Guide to Linux/AI Prompt - linux beginner]] · [[Linux/The Software Developer’s Guide to Linux/Study Log/AI Prompt - Study Log]]
- **System Design** — [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA notes]] · [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA]]
