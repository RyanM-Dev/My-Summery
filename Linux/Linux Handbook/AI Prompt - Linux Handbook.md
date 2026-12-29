# Linux Handbook — Maintenance and Note Prompt

> **Never store secrets anywhere in Obsidian, including Private/.** Use a secret manager and placeholders. Redact before writing, including attachments and command output. Follow the vault AGENTS.md privacy rules. Use synthetic examples and sanitized progress publicly. Keep secret-free operational evidence only in the ignored, untracked Private/DevOps/ tree. Never link or embed private notes in public material.

When a session records new evidence of the learner’s software engineering skills or changes a learning goal, follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map]] for the map update.

> **Purpose:** Keep **one unified Linux reference** in `Linux/Linux Handbook/`. It merges every Linux concept the learner has studied, from any source (SDGL, the Nana course, Server Administration, the books), into numbered notes ordered from beginner to advanced.
>
> **Style:** Follow [[DevOps/NaNa/AI Prompt - NANA DevOps|AI Prompt - NANA DevOps]] in full: direct explanations, examples, Mermaid diagrams, grouped bullets, meaningful emojis, generous spacing, collapsed Q&A, and the required ending.
>
> **Precedence:** For this folder, this prompt (structure and maintenance) and the Nana prompt (style) override [[AI Prompt/00 - General Study Guide Prompt]] and [[Linux/AI Prompt - Linux]].

---

## 💡 Teach unfamiliar concepts through a problem

When a definition alone would leave a beginner wondering why a concept exists, open the visible explanation with a concrete goal. Show what goes wrong with the familiar approach, then introduce the concept in plain language. Walk through one change and show exactly why the outcome changes. Keep the essential example visible. Put optional variations and uncommon exceptions in drawers.

**💻 Explain first, then show the CLI.** Preserve the story’s teaching order when adding commands. Establish the problem, define each new concept in plain language and explain what the reader expects to happen before showing the command that uses it. For example, show Monday’s file and the limits of a one-time `chmod` fix before introducing `umask`. Define the mask before displaying its value. Explain why `027` works before setting it. When a task uses the terminal, keep the essential commands and their output visible at the step where they matter. Show the initial state, make one change and verify it. Use separate Bash and text fences. Explain unfamiliar flags and output fields, point to the exact value that changed and connect it to the reader’s goal. State assumptions such as a fresh file or a specific shell. For silent commands, show the follow-up check. Keep extended experiments in optional drawers.

For example, introduce `umask` through a nightly report. Monday’s `chmod` fixes one file. Tuesday’s new file brings the problem back. Explain how the job’s mask prevents unwanted permissions at creation, then trace the owner, group and others from the requested mode to the actual result. Choose a natural scenario for each topic and vary the opening wording.

---

## 🎨 Colored Mermaid diagrams

**Pattern C · Minimal colored borders.** Use transparent node fills, muted 1 px outlines and theme-controlled text and arrows. Blue marks steps, amber marks checks, green marks success and red marks failure. Keep labels meaningful without color.

Use the classes below for flowcharts. For other diagram types, use supported outline styling and retain theme defaults where individual borders cannot be styled. Check legibility in both light and dark Obsidian themes.

```mermaid
flowchart TD
    A["Read request"] --> B{"Selected permission set includes r?"}
    B -->|Yes| C["Read check passes"]
    B -->|No| D["Read check fails"]
    classDef step fill:transparent,stroke:#7893AE,stroke-width:1px
    classDef check fill:transparent,stroke:#B09B70,stroke-width:1px
    classDef allowed fill:transparent,stroke:#739E83,stroke-width:1px
    classDef denied fill:transparent,stroke:#B48086,stroke-width:1px
    class A step
    class B check
    class C allowed
    class D denied
```

---

## 🎯 What the Handbook Is

- 📘 **The one place to learn and review Linux.** Course and book notes stay where they are as records of each source. The Handbook is the merged, cleaned-up version.

- ✅ **Studied concepts define the active curriculum.** A topic awaiting study stays in the index as 📖 *planned*. Mark supplementary examples, detail and exercises 🤖 and keep their study status tied to learner confirmation.

- 🧭 **Beginner → advanced.** The order is fixed in [[Linux/Linux Handbook/0. Linux Handbook|the index]]. Every note builds only on the notes before it.

---

## 🗂️ Fixed Curriculum

Numbers never change. A new topic goes into the existing note it belongs to, as a new section, or into its reserved number. Never renumber notes.

| # | Note | Part |
|---|---|---|
| 1 | The Shell and How Commands Run | 🐚 Shell basics |
| 2 | Files and Directories | 🐚 Shell basics |
| 3 | Editing Files with Vim | 🐚 Shell basics |
| 4 | Streams, Pipes, and Redirection | 🐚 Shell basics |
| 5 | Text Processing | 🐚 Shell basics |
| 6 | Environment Variables and Shell Startup | 🐚 Shell basics |
| 7 | Shell Scripting | 🐚 Shell basics |
| 8 | Users, Groups, and sudo | 👥 Access |
| 9 | Ownership and Permissions | 👥 Access |
| 10 | Processes and Signals | ⚙️ Running software |
| 11 | systemd, Services, and Timers | ⚙️ Running software |
| 12 | Software and Packages | ⚙️ Running software |
| 13 | Logs | ⚙️ Running software |
| 14 | IP Addressing and Routing | 🌐 Network and remote access |
| 15 | Ports, Sockets, and DNS | 🌐 Network and remote access |
| 16 | SSH Keys and Hardening | 🌐 Network and remote access |
| 17 | Firewalls and Network Exposure | 🌐 Network and remote access |
| 18 | HTTP and Load Balancing | 🌐 Network and remote access |
| 19 | Disks, Filesystems, and Mounts | 🖥️ Server operations |
| 20 | Performance and Resources | 🖥️ Server operations |
| 21 | Containers Under the Hood | 🖥️ Server operations |
| 22 | Security Hardening | 🖥️ Server operations |
| 23 | Auditing a Server | 🖥️ Server operations |

Where a concept goes when it's unclear:

- 🔤 `cut`, `sort`, `uniq`, `awk`, `sed`, `xargs`, regex → **5**. Streams, pipes and `grep` stay in **4**.
- 📜 Shell history, aliases, startup files, config layers (SDGL Ch.10) → **6**.
- 📜 `journalctl` basics stay in **11** until **13 Logs** exists; then move the log-reading parts to 13 and link back.
- 🔗 Links, inodes, `find`, `rsync` → **2**. Mounts, `df`, `du`, LVM → **19**.
- 🧱 cgroups and namespaces → **21**, with a short pointer from **10**.

---

## 🧱 Teaching Section Standard

Use the approved teaching depth and layout in [[Linux/Linux Handbook/9. Ownership and Permissions - Study Pilot|the Study Pilot]]. Apply the current color rules to its diagram patterns. Apply this pattern to each teaching section. Navigation, recap tables, References and interview review stand on their own.

1. 📖 **Teach the concept in the visible section.** Assume the learner could have forgotten the topic. Use a short concrete setup to explain the need, the rule Linux applies and the outcome. Walk through identity, lookup, selection, enforcement and output in the order relevant to the operation. Define unfamiliar jargon at first use. Decode unfamiliar flags, arguments, symbols, separators, paths, numeric values and relevant result fields. Explain how changing one condition changes the result. The section must be understandable with every drawer closed.

2. 💡 **Two to four worked DevOps examples.** Use closed `> [!example]- 💡 Real-World Examples 🤖` drawers. Show the actor, starting conditions, operation, expected result and reason. Include a realistic success and a failure or diagnostic variation. Use fictional infrastructure and label simulated output. Keep worked examples readable without executing anything.

3. 📚 **One substantial optional book detail.** Use `> [!info]- 📚 Book Detail 🤖 · Descriptive Title`. Paraphrase a verified passage from the relevant local edition. Explain a piece of the mechanism with annotated output, a calculation, a comparison or a worked trace. Change one condition and follow the new result to a DevOps decision. Cite printed pages with PDF page offsets in the drawer and References. For gaps, say what the book supports and cite the official manual or label the supplemental case. Keep skipped SDGL readings outside the active curriculum.

4. 🧪 **Two or three predictions.** Keep each question visible and give it an immediate and independent `> [!answer]- 📋 Reveal the Answer` drawer. Explain the decision and why it yields the observed result. Mix output, diagnosis and changes to a condition. Keep the existing interview questions in their own review section.

5. 🔨 **Visible starter and at least two closed practice drawers per note.** Use task-oriented titles and progress toward diagnosis. Set prerequisites, context and expected behavior. Make the task independently verifiable. Include output, reasoning and scoped cleanup as needed. Use a disposable VM for privileged exercises and live configuration changes, and use temporary paths, scratch namespaces or loopback fixtures where appropriate.

Use Obsidian-native callouts. Prefix every line in each drawer with `>`, including empty separators and code fences. Use meaningful emojis, generous vertical spacing, correct indentation and separate fenced command and output blocks. Preserve useful headings, links, diagrams, Q&A and quick-reference sections. Mark supplemental paragraphs, drawers and exercises 🤖 at the smallest appropriate unit.

### ✅ Review before publication

- Read visible text with drawers closed as a returning beginner. Check that the actual decision, evidence and outcome connect without an assumed intermediate step.
- Count examples, detail drawers and independent answer drawers per teaching section. Check each cited passage and page in its actual edition. Keep studied, planned and optional status based on the study record.
- Verify representative runnable commands in isolation. Record any privileges, service, network or VM prerequisites that prevented a run. Show placeholders as substitutions and keep Bash fences syntactically valid.
- Check every local heading link, reference, table, command fence, callout and diagram. Verify labels and meaning in light and dark themes. Review representative closed and expanded drawers separately in Obsidian Reading View and Live Preview where available. Record actual desktop checks separately from Markdown or Mermaid rendering checks.
- During a refactor, archive each original before its first edit with `old/{N}. {Title} - Original.md`, verify the bytes and record the checksum. Reuse an identical verified archive or choose a unique suffix for a different existing copy. Keep the original active path. Keep the archive, pilot and temporary tracker out of the active curriculum and progress counts.

---

## 📝 Note Template

**Filename:** `{N}. {Title}.md`, using the titles in the table above.

```markdown
# {emoji} {Title}

[[Linux/Linux Handbook/0. Linux Handbook|🐧 Linux Handbook]] · Part {n}: {part name} · ⬅️ [[{N-1}. …]] · ➡️ [[{N+1}. …]]

{One or two sentences: what this note answers.}

> [!toc]- 📑 Contents
> ...

...teaching sections using the visible explanation, optional examples and depth, and predictions...

### 🧪 Interview Q&A
## 🔨 Hands-On Practice
### 📋 Quick Reference
### 🧠 Things to Remember
### 💡 Pro Tips
### 🔗 Related Topics
## 📚 References
```

- ⬅️ ➡️ **Navigation** links to the previous and next **existing** notes. Skip planned numbers that have no file yet.

- 🔜 **Later topics:** at most one line per section, such as "🔜 Hard links and inodes: SDGL Ch.5, see [[Linux/Linux Handbook/0. Linux Handbook|planned]]". Never teach a topic the learner hasn't studied.

### 📚 References table

Every note ends with this table. It lists **every** source for the note's concepts, studied or not.

```markdown
| Source | Where | Status |
|---|---|---|
| 📝 Nana: [[DevOps/NaNa/Linux/4. Users and Groups\|Users and Groups]] | whole note | ✅ studied |
| 📕 SDGL Ch.7 | pp. 88–90 | 📖 planned · 🔁 mostly review: the UID model is already here |
| 📕 SDGL Ch.11 | pp. 127–149 | 📖 planned · 🔁 pipes are here · 🆕 `cut`, `awk`, `sed` → note 5 |
| 📗 CompTIA 6th Ch.10 | pp. 408–419 [PDF 424–435] | 🔭 optional |
| 📘 Linux Bible Ch.11 | pp. 247–259 [PDF 278–290] | 🔭 optional |
```

- **Status:** ✅ studied · 📖 planned in the [[Linux/The Software Developer’s Guide to Linux/README|SDGL README]] reading plan · 🔭 optional extra reading · ⏭️ skipped on purpose.

- **Every 📖 planned row carries a hint** saying what reading it will change:
    - 🔁 what the note **already covers** from another source (or "mostly review" when that's nearly all of it).
    - 🆕 the **new** material, and → **where it will go**: "here" or another note number, which may still be planned.
    - When the status becomes ✅, drop the hint: the content is in the note now.

- **Pages:** printed pages. Add the PDF page in brackets for CompTIA (`+16`) and the Linux Bible (offset changes by chapter, so look it up by heading).

---

## 🧬 Merging Rules

- 🧩 **One explanation per concept.** Take the clearest explanation from the sources, then add the details only the other sources have. Don't stack three versions of the same idea.

- 🧹 **Silently fix contradictions.** When sources disagree, give the modern answer (`command -v` over `which`, `ss` over `netstat`, `ip` over `ifconfig`).

- 🧪 Preserve the learner’s questions and reasoning. Fictionalize people, accounts, services and operational examples before reuse.

- 🔒 **The vault is public.** Keep `SERVER_IP`, `example.com` and `example.net` placeholders. Never add real addresses, hostnames or secrets.

- 📏 **Size:** keep the closed view easy to scan. Use drawers for useful depth and preserve the canonical note and its anchors. Split only when independent navigation helps and update the affected links.

- 🔗 **Source notes keep a pointer** to the Handbook note they were merged into (a `📘 Merged into` line under their header).

---

## 🔁 Update Workflow

**When:** every time the learner finishes studying something about Linux, from any source, and its source note is written. That includes an SDGL chapter, a Nana lesson, a Server Administration note, or a CompTIA or Bible section from the reading plan.

1. 🔎 **List the new concepts** the learner studied in this session.

   Use the learner's rough notes or study record to establish coverage. If a supplemental detail accompanies a studied concept into the Handbook, carry its `🤖` label into the merged passage. Count a supplemental topic toward study progress only when the learner confirms covering it.

2. 🗂️ **Find each concept's Handbook note** with the curriculum table above.

3. ✍️ **Merge.**
    - **Note exists:** add the new material to the right section, in learning order. Update Q&A, Quick Reference and Things to Remember only if the new material changes them.
    - **Note is still planned:** create it from the template. Pull in related material the learner already studied from other notes.

4. 📚 **Update the References table:** add the source, or change its status to ✅ studied.

5. 🧭 **Update [[Linux/Linux Handbook/0. Linux Handbook|the index]]:** the note's status, its "Merged from" sources, and the **Latest study merge** line.

6. 🗺️ **Update the [[Linux/The Software Developer’s Guide to Linux/README|SDGL README]] map:** turn the matching 🟡 or 📖 marks into ✅.

7. 📘 **Add the pointer** in the new source note: `📘 Merged into [[Linux/Linux Handbook/{N}. {Title}|{N}. {Title}]]`.

8. ✅ **Check:** follow the teaching review above. Verify local and incoming links, diagram rendering, status and ⬅️ ➡️ neighbors.

Output only finished Markdown in the notes, without a preamble or a change report.
