# 🐧 TEMP · Linux Handbook Refactor Plan and Sprints

**Status** · Sprints 0–10 complete · Pattern C applied · 14 of 14 canonical topic notes refactored and verified · This temporary note tracks editorial work separately from learning progress.

[[Linux/Linux Handbook/0. Linux Handbook|📑 Handbook]] · [[Linux/Linux Handbook/9. Ownership and Permissions - Study Pilot|🔐 Study Pilot]] · [[Linux/Linux Handbook/AI Prompt - Linux Handbook|📘 Maintenance rules]]

## ▶️ GPT-6.2 Sol · Resume instructions

Read this plan, the linked maintenance prompt and applicable vault rules. Sprints 0–10 are complete. Consult the follow-up sprint checks and final verification rows for the handoff. References to earlier sprint numbers inside Sprint 8 identify the source notes.

Use the active note 9 umask lesson for explanation-first CLI examples and the maintenance prompt’s Pattern C for diagrams. Preserve the verified originals in `old/`. After each sprint, verify the edits, update its checklist and status, record evidence and remaining gaps, then continue automatically. Report completion and any unverified checks at the end.

## 🎯 What the reader needs

“I may have forgotten the entire topic. Teach me enough in the visible section to understand it again. When I have more time, let me choose whether to read real DevOps examples, study the underlying mechanism, predict an outcome or practice it myself.”

- ⚡ **Quick review** → With every drawer closed, explain the problem, the rule, the steps Linux takes and the result. Introduce the plain name first, such as **root access**, then explain the more precise term, such as a privileged process. Define jargon like *triplet* at first use.
- 🔎 **Deeper understanding** → A reader can open a single drawer independently. Give it a descriptive title that tells them what question it answers. Explain why the result follows and what would change it.
- 🛠️ **Practice** → Keep reading examples separate from exercises. Readers should understand a worked example without running anything. Give exercises a goal they can actually attempt and verify.

---

## 🧱 Repeat this pattern in each teaching section

1. 📖 **Visible explanation.** Start with a concrete need. Give a short example, translate it into plain English and explain every unfamiliar command, flag, separator, argument, value, path and relevant output column. Explain the decision in order. Connect each step to what the reader will observe. For later uses, explain the part that changed.

2. 💡 **Two to four worked DevOps examples.** Use closed `> [!example]-` drawers with descriptive titles. Group related examples or give distinct tasks their own drawers. Include the actor, starting state, operation, expected outcome and reason. Cover a routine success and a realistic failure. For complex topics add a variation and a diagnostic example. Show realistic commands or input and output where useful. Mark fictional output as illustrative.

3. 📚 **One substantial book-detail drawer.** Use `> [!info]-`. Choose a question worth exploring. Explain the mechanism with a worked case, annotated output, diagram or calculation. Change one condition, trace the new outcome, then explain the operational consequence. A two-line summary with a page number leaves the reader guessing. Use the depth of the models below. Keep extra detail optional.

4. 🧪 **Two or three predictions.** Keep questions visible. Give each its own `> [!answer]-` drawer immediately below it. Ask what happens, why something fails, or which change matters. Reveal the result, the specific rule and the intermediate reasoning. Explain why a tempting alternative fails. Keep the end-of-note interview questions distinct.

5. 🔨 **Hands-On Practice near the end.** Keep one short, safe starter visible. Preserve useful existing exercises and add at least two optional task-titled drawers, progressing from a variation to diagnosis. Give prerequisites, isolated setup, a goal, verification, expected observations, explanation and scoped cleanup. Make dependencies explicit. Use a disposable lab for privileged or network changes. Keep real credentials, live service changes and production paths out of runnable practice.

Apply the pattern to teaching units. Navigation, references, recap tables and interview answers do not need their own quizzes. For a section containing two independent concepts, check that each receives meaningful coverage.

### 🎨 Obsidian layout

Follow vault conventions, the shared general and teaching prompts, [[Linux/AI Prompt - Linux]], [[DevOps/NaNa/AI Prompt - NANA DevOps]] and the handbook prompt. Use the pilot’s headings, meaningful emojis, horizontal rules, blank lines, indentation and diagram layout. Follow [[Linux/Linux Handbook/AI Prompt - Linux Handbook#🎨 Colored Mermaid diagrams|the colored Mermaid rules]] for every diagram. Use Pattern C for new diagrams and migrate existing diagrams in Sprint 10. Keep commands and output in separate fenced blocks. Prefix every line inside a drawer with `>`, including empty separators and code fences. Label supplementary material 🤖 at the smallest appropriate unit.

> [!example]- 💡 🤖 A deployment can read settings but cannot replace them
>
> **Starting state** · The service gets `r-x` on the directory and `rw-` on its config.
>
> **Observed result** · Reading works. Creating a replacement beside the config fails because the directory lacks `w`. See the full save walkthrough below.

**🧪 Predict 🤖 · Would adding file write permission again fix this failure?**

> [!answer]- 📋 Reveal the reasoning
>
> No. The service already has file write permission. Creating a second name changes the directory, so Linux checks that directory’s `w` and `x`. Only `x` is present.

---

## ⭐ Teaching models from the pilot

### 👤 Visible explanation · Which Set Applies

For an ordinary process using the standard permission bits, Linux answers two questions in order. **Who are you in relation to this file?** Then, **does the set chosen for you allow this action?**

🤖 Each set of three characters is called a **triplet**. Read the nine characters as three separate rules.

1. 👤 **Owner** → If the process runs as the user who owns the file, use the first three characters. This rule includes owners who also belong to the file’s group.

2. 👥 **Group** → If someone else is accessing the file and the file’s group is one of their process’s groups, use the middle three.

3. 🌍 **Others** → Anyone who matched neither rule uses the last three.

🤖 The first match is a match **on identity**. Linux has already finished choosing by the time it looks for `r`, `w` or `x`. A missing permission means the action fails. Linux never adds the other sets together or tries another set after a denial. This lets a file specify a different rule for its owner even when the owner belongs to the group.

### 📚 Optional depth · Same file, three readers

> [!info]- 📚 Book Detail 🤖 · How a group member can have less access than an outsider
>
> Imagine a report owned by `maya` with group `audit`. Its mode is `604`. Each digit describes one class, so the three rules are `rw-`, `---` and `r--`.
>
> ```text
> Reader                 Owner   Group   Others
> Maya, also in audit    [rw-]    ---     r--
> Leo, in audit           rw-    [---]    r--
> Sam, outside audit      rw-     ---    [r--]
> ```
>
> The brackets show the only set used for each reader. Maya matches by user ID. Leo reaches the group check and matches by group ID. Sam reaches the last rule because neither ID check matched.
>
> 🧩 **What does a dash decide?** Each position has a fixed question. The first asks whether reading is allowed, the second writing, the third execution. For Leo, each answer is no. For Sam, the first answer is yes.
>
> 🔄 **Change one fact.** Suppose a new process for Sam now belongs to `audit`. The file has exactly the same mode, but Sam now matches the middle rule and loses read access. That surprising result follows from how Linux selects the class.
>
> 🔒 **Design implication.** If the report should be readable only by Maya and the audit team, use `640`. The middle `4` grants group read and the last `0` closes access to outsiders.
>
> 📗 **CompTIA 6th, p. 133**

### 📝 Corrected example · Trace the operation that fails

> [!info]- 📚 Book Detail 🤖 · Two editors save the same configuration
>
> 📝 **Why can one editor save a file while another gets “Permission denied”?**
>
> A deployment engineer named `maya` belongs to `ops`. She changes the timeout in `app.conf` from 30 to 60 seconds. Both editors run as Maya. Assume ordinary Linux permissions, a writable filesystem and searchable parent directories.
>
> ```text
> drwxr-x---  root  ops  /srv/app
> -rw-rw----  root  ops  /srv/app/app.conf
> ```
>
> 🔎 **Read the two lines separately.** Maya matches the group on both. On the folder she gets `r-x`, so she can list names and look up `app.conf`. On the file she gets `rw-`, so she can read and change the text. Both editors can open the file. The difference appears when she clicks **Save**.
>
> 1. ✅ **Editor A writes in place.** It opens the existing `app.conf` for writing and updates the contents. The same name still points to the same file. Maya has `w` on that file, so the change succeeds.
>
> 2. ❌ **Editor B prepares a replacement.** It tries to create `.app.conf.tmp` in `/srv/app`. The plan is to write the complete new version there, then rename it to `app.conf`. This keeps the old version available until the new one is ready.
>
>    Creating that temporary name changes the folder’s list of entries. Linux checks `x` to look up names and `w` to change that list. Maya has `x` but lacks `w` on the folder. The first step fails, before the editor can write the new text or rename anything. The original file stays intact.
>
> 🔄 **Change one fact.** Suppose the directory’s group permissions become `rwx`. Maya can now create the temporary file and rename it over the original under these assumptions. The name `app.conf` now points to the replacement file. Its owner and permissions may differ unless the editor preserves them.
>
> 🛠️ **What would you check on a server?** Run `ls -ld /srv/app /srv/app/app.conf` to see both permission sets. If a deployment tool reports that creating a temporary file failed, inspect the directory first. Adding more write access to `app.conf` cannot fix that step. Directory write also lets the group change other names there, so decide whether replacing files belongs to the deployment process or to every group member.
>
> 📗 **CompTIA 6th, p. 134, Table 4-4** · Directory permission mechanics. The editor scenario illustrates those rules.

### 🔍 Specific feedback to check during review

- [x] **Ownership syntax** → Explain `sudo chown -R app:app /srv/app` and `sudo chown -R 1000:1000 /srv/app/data`. Decode user, colon, group, UID, GID, host mappings, recursion and the difference between the whole application and its data. Show when a narrower change suffices. Root ownership alone cannot predict a failed write.
- [x] **Owner in a writable group** → Split `r--rw----` into `r-- | rw- | ---`. Compare the owner and a second group member. Show why the owner check ends class selection before Linux checks for write.
- [x] **Empty group rule** → For `rw----r--` explain why a matching group member is denied and an outsider can read. Replace vague directions like “underline the matching triplet” with an annotated result showing how to select it.
- [x] **Root access** → Say what root normally bypasses and where restricted privileges matter. State assumptions before predictions.
- [x] **Known filename versus listing** → Compare `cat /srv/exports/today.csv` with `ls /srv/exports` under directory `--x`. Explain every parent lookup, file read and why a wildcard needs discovery.
- [x] **Sticky bit** → Give Alice and Ben a shared root-owned folder. Show what Ben can create, edit, rename and delete before and after sticky is enabled. Explain the ownership exception where the rule first appears.
- [x] **Saving files** → Explain what the temporary file is for, what creates a directory entry, where the save stops, what remains on disk and what changes if only directory access changes. Use this same level of causal detail throughout the handbook.

---

## 📚 Sources and evidence

Use the existing study record and source notes for the core. For enrichment, consult the local PDFs in the parent `Book/` directory. Verify the printed page against the actual passage and cite it inside each detail drawer and in the References table.

- 📘 `Linux BIBLE 11th 2026.pdf` · Offsets vary by chapter. For permissions, printed pp. 103–107 correspond to PDF pp. 135–139.
- 📗 `CompTIA Linux+ and LPIC-1 Guide to Linux Certification 6th ed - Eckert.pdf` · Add 16 to printed pages. Use the sixth edition. For permissions start with pp. 129–143.
- 📕 Use studied SDGL passages only. Keep skipped material skipped. Distinguish the book’s underlying rule from an invented DevOps scenario. If the books cover only part of a topic, cite the supported portion and identify the additional source for the rest. Flag gaps instead of inventing pages.

Preserve progress, source status, references, existing links and note numbers. Keep supplementary topics optional. Never mark a learner as having read or practiced something based on an edit.

---

## 🗓️ Implementation sprints

Work in order. For each note, inventory its teaching sections, map existing content to the pattern, archive the original before editing the active note, run the checks below and record evidence here. Keep the pilot available for comparison. Resume at the first unchecked item.

### 🗄️ Archive each original before its first edit

1. Copy the original topic note byte for byte into `Linux/Linux Handbook/old/`. Append ` - Original` before `.md` to keep short Obsidian links unambiguous. For example, archive `9. Ownership and Permissions.md` as `old/9. Ownership and Permissions - Original.md`.
2. Verify the copy against the original before editing. Record the archive path and checksum in the sprint log. On resume, verify the recorded archive and keep it intact. If a different unrecorded copy already exists, preserve both with a unique suffix.
3. Keep the refactored note at its original path and filename. Exclude `old/` from the active inventory, bulk edits, index and study progress. Check that existing links open the active note.

### Sprint 0 · Establish the baseline

- [x] Read the prompts, compare the pilot and original, and inventory all 14 topic notes. Capture section names, examples, diagrams, exercises, source gaps and incoming links.
- [x] Record existing user edits. Map each section to a verified source and identify any missing teaching steps before rewriting.

### Sprint 1 · Permissions and identities

- [x] [[9. Ownership and Permissions]] · Merge the reviewed pilot improvements. Apply every specific feedback check above. Expand thin examples and answers throughout.
- [x] [[8. Users, Groups, and sudo]] · Trace a service account, group membership in a new session and the scope of one elevated command. Connect process identity to note 9.
- [x] Compare both notes using the same fictional service. Confirm the reader can predict an access decision from scratch.

### Sprint 2 · Shell, files and editing

- [x] [[1. The Shell and How Commands Run]] · Trace command lookup and a missing executable.
- [x] [[2. Files and Directories]] · Follow a path through a release tree. Compare an entry, its target and the effect of a rename.
- [x] [[3. Editing Files with Vim]] · Show modes, keystrokes, visible changes and recovery from an unwanted edit. Link the save example without assuming every editor uses the same strategy.

### Sprint 3 · Data flow and shell configuration

- [x] [[4. Streams, Pipes, and Redirection]] · Trace output and errors separately. Show file contents before and after replacement or append.
- [x] [[6. Environment Variables and Shell Startup]] · Compare a shell, child process and fresh session. Show which value each receives and why.

### Sprint 4 · Running software

- [x] [[10. Processes and Signals]] · Trace a worker’s identity, signal delivery and observed shutdown.
- [x] [[11. systemd, Services, and Timers]] · Follow a service failure through its configured user, startup settings and logs. Contrast a manual run with the service’s environment.

### Sprint 5 · Network foundations

- [x] [[14. IP Addressing and Routing]] · Walk through a destination and the selected route with annotated output.
- [x] [[15. Ports, Sockets, and DNS]] · Separate name lookup, listener address and port. Change one condition at a time.

### Sprint 6 · Remote access and server review

- [x] [[16. SSH Keys and Hardening]] · Trace a lab login from identity to file checks. Explain each path component.
- [x] [[17. Firewalls and Network Exposure]] · Explain how listener scope and a firewall rule affect reachability on a fictional host.
- [x] [[23. Auditing a Server]] · Combine read-only observations into a diagnosis. Explain what each observation establishes and what remains uncertain.

### Sprint 7 · Consistency and handoff

- [x] Update [[AI Prompt - Linux Handbook]] with the approved section pattern and review criteria. Check [[0. Linux Handbook]] and the README map for accurate links and coverage. Keep planned topics reserved.
- [x] Check every local heading link, reference, diagram and code fence. Test representative drawers in Obsidian Reading View and Live Preview where available. Record visual checks separately from Markdown checks.
- [x] Deliver a coverage summary, unresolved gaps and verification results. Keep this temporary plan and the pilot for the learner’s review.

---

## 🔄 Follow-up sprints · Explanation before commands

The original run covered 114 teaching sections across 14 notes. Keep the completed checks and archived originals. Continue from the active notes. The updated 🎭 umask section in [[9. Ownership and Permissions]] is the model for CLI placement. Preserve good explanations and insert commands where the reader understands their purpose.

### Sprint 8 · Fix the ten confirmed command-first openings

For each item below, introduce a concrete goal and the obstacle when useful. Explain new terms and the expected effect before the first command. Keep the essential CLI visible beside the relevant explanation. Separate command and output, decode unfamiliar arguments and fields, then verify the change or interpret the observation. Use illustrative output when a real environment is unavailable. Keep extra experiments in drawers.

- [x] Sprint 1 · [[8. Users, Groups, and sudo]] → Groups and Membership.
- [x] Sprint 2 · [[1. The Shell and How Commands Run]] → Getting Help.
- [x] Sprint 2 · [[2. Files and Directories]] → Looking Around and Moving · Creating, Copying, Moving, Deleting.
- [x] Sprint 2 · [[3. Editing Files with Vim]] → Open, Save, and Quit. Explain the active mode before showing keys.
- [x] Sprint 3 · [[6. Environment Variables and Shell Startup]] → Setting Variables with export · Viewing Variables.
- [x] Sprint 4 · [[10. Processes and Signals]] → Inspecting Processes.
- [x] Sprint 4 · [[11. systemd, Services, and Timers]] → Start, Stop, Restart, Reload. Explain service impact before each operation.
- [x] Sprint 5 · [[15. Ports, Sockets, and DNS]] → Reading ss.
- [x] Verify all ten openings in closed view. Record changed sections and checks here.

**Sprint 8 verification** · Complete

- Reworked ten visible sections across eight notes: 1 (1), 2 (2), 3 (1), 6 (2), 8 (1), 10 (1), 11 (1), 15 (1). Goals, terms and expected effects now precede the relevant commands. Separate illustrative outputs, operation-specific verification and mode/service impact are visible.
- Checked all ten closed explanations, retained their existing examples, book drawers, predictions and practice, and passed Bash syntax checks for the eight notes. Scratch Bash tests covered GNU help, file creation/copy/move/removal, Vim save and environment inheritance. Process listing worked. Socket inspection was initially blocked by the sandbox netlink restriction. A subsequent isolated loopback fixture passed listener and established-socket queries. Group changes and service operations require a disposable administrative VM and were reviewed without executing them.
- Verified all 17 recorded archive checksums. No learning status changed.

### Sprint 9 · Review the other 104 sections across Sprints 1–6

- [x] Review the remaining sections in the eight notes above, plus notes 4, 9, 14, 16, 17 and 23. Include subsections and mid-section commands. A prose opening alone cannot establish that the concept is explained before use.
- [x] For each teaching unit ask whether a beginner can understand the goal, the problem, the rule and the expected result before reading the relevant command. Repair gaps only. Preserve clear prose and avoid adding artificial commands to conceptual topics.
- [x] Check that essential examples are visible, silent changes have a verification step and real output is distinguished from illustrative output. Test safe examples in isolation. Record reviewed, changed and retained counts by note. Reconcile all 114 sections including Sprint 8.
- [x] Recheck links, callouts, code fences and archived originals. Carry forward any untested VM or live-runtime exercises separately.

**Sprint 9 verification** · Complete

Reviewed the other 104 teaching sections, including subsections and mid-section operations. Adjusted 49 sections and retained 55. Together with Sprint 8 this accounts for all 114 sections.

| Note | Total teaching sections | Sprint 8 changed | Sprint 9 reviewed | Sprint 9 changed | Sprint 9 retained |
|---|---:|---:|---:|---:|---:|
| 1 | 7 | 1 | 6 | 1 | 5 |
| 2 | 9 | 2 | 7 | 2 | 5 |
| 3 | 8 | 1 | 7 | 4 | 3 |
| 4 | 7 | 0 | 7 | 7 | 0 |
| 6 | 8 | 2 | 6 | 3 | 3 |
| 8 | 8 | 1 | 7 | 4 | 3 |
| 9 | 9 | 0 | 9 | 4 | 5 |
| 10 | 9 | 1 | 8 | 4 | 4 |
| 11 | 11 | 1 | 10 | 8 | 2 |
| 14 | 9 | 0 | 9 | 3 | 6 |
| 15 | 8 | 1 | 7 | 1 | 6 |
| 16 | 8 | 0 | 8 | 5 | 3 |
| 17 | 6 | 0 | 6 | 2 | 4 |
| 23 | 7 | 0 | 7 | 1 | 6 |
| **Total** | **114** | **10** | **104** | **49** | **55** |

- Kept essential operations visible with goals, prerequisite explanations, argument decoding, expected observations and verification steps. Retained all headings, example and book drawers, independent predictions and practice sections. No new study-source status or progress change.
- Checked all 114 sections, 114 source detail drawers, 229 independent prediction answers, 150 Bash fences and active topic wikilinks and heading targets. All existing References endings were preserved. Cross-checked 277 printed/PDF citation endpoints in the three local editions (273 printed numbers detected automatically; four chapter-opening pages checked against chapter text). Existing book-detail citations and earlier sprint passage checks remain in place.
- Scratch tests passed for find, grep, output replacement/append, separate stream descriptors, hard/symbolic links and deletion, chmod and umask, sourced environment, PATH lookup, process inspection and TERM. Earlier privileged account exercises, live systemd and container runtime exercises and disposable SSH/UFW exercises remain unrun. Netlink inspection was initially restricted in the sandbox. A subsequent isolated fixture passed socket, local route, interface and ICMP checks.
- Verified all 17 recorded archive checksums again. The active notes retain their canonical filenames and the pilot remains available.

### Sprint 10 · Mermaid styling · Pattern C · Minimal colored borders

- [x] Record Pattern C in the maintenance prompt with transparent fills, muted 1 px borders and theme-controlled text.
- [x] Apply the selected style across all 44 active diagrams, retaining meaningful labels. Verify light and dark rendering, then inspect representative diagrams in Obsidian. Record any unchecked views. Leave the archives untouched.

**Sprint 10 verification** · Complete

- Updated 44 diagrams across the index and all 14 active topic notes. The 38 flowcharts and one state diagram use transparent fills, muted semantic borders at 1 px and theme-controlled text/arrows. The five sequence diagrams use theme default participant and alternate-block styling with the prior tinted background groups removed. Every participant, message, branch condition and note remains in order. All content outside the Mermaid fences matches the Sprint 9 files byte for byte.
- Rendered all 44 diagrams in both Obsidian default themes (88 successful renders) with Obsidian 1.16.2's bundled Pele 1.13.0 renderer and app stylesheet. Computed styles confirmed transparent fills and 1 px strokes for the semantic palette. The minimum theme text contrast against the primary background was 6.69:1 in light mode and 8.13:1 in dark mode.
- Inspected representative flowcharts, the Vim state diagram and the SSH sequence diagram in desktop Obsidian using a separate scratch vault. Notes 1, 3, 9 and 16 passed in Reading View and Live Preview in both themes (16 view/theme combinations). Screenshots confirmed the diagram labels and borders were legible. Example, book-detail and prediction drawers in note 1 opened and collapsed in both views with content visible when expanded.
- Rechecked all 114 teaching sections, 228 worked examples, 114 detail drawers, 229 prediction answers, 150 Bash fences and active topic local heading links. The 14 index and README topic destinations still resolve. All 17 recorded archive checksums match. The Study Pilot and learning checkpoint are preserved.
- Remaining runtime verification gaps are the two privileged identity exercises, three live systemd/container runtime exercises and three disposable SSH/UFW exercises recorded in Sprints 1, 4 and 6. No live system configuration change was made during the follow-up sprints.

### Sprint 0 evidence

The 14 active topic files and the SDGL README map match the tracked baseline. The untracked Study Pilot and this plan were present before implementation. The archive directory was empty. Existing study and source statuses are the baseline for preservation.

Each row inventories the original teaching headings. Examples count existing example labels, code counts Bash and shell blocks, and links count distinct tracked public files linking to the note.

| Note | Teaching sections | Existing material |
|---|---|---|
| 1 | 🔁 The REPL · 🐚 Command Line vs. Shell · ✍️ Command Syntax · 🔎 How the Shell Finds a Command · 📏 POSIX · 📖 Getting Help · ⇥ Tab Completion | 0 example labels · 7 shell blocks · 2 diagrams · 3 numbered practice steps · 4 incoming files |
| 2 | 🌳 The Filesystem Tree · 📍 Absolute vs. Relative Paths · 🧭 Looking Around and Moving · 🔍 Finding and Reading Files · ✏️ Creating, Copying, Moving, Deleting · 📄 File contents and line endings · 🔗 File types, links, and inodes · 🔁 Syncing files with rsync · ⚙️ Devices, procfs, and FUSE | 0 example labels · 9 shell blocks · 3 diagrams · 4 numbered practice steps · 7 incoming files |
| 3 | 🎛️ Modes · 🚪 Open, Save, and Quit · 🧭 Movement · ✏️ Edit, Delete, and Undo · ✂️ Copy and Paste · 🔍 Search and Replace · 🧩 Visual Mode, Splits, and Shell Commands · ⚙️ A Basic `vimrc` | 1 example labels · 2 shell blocks · 1 diagrams · 6 numbered practice steps · 4 incoming files |
| 4 | 🌊 Standard Streams · 🔗 Pipes · 📖 Reading Long Output with `less` · 🔍 Searching Text with `grep` · ➡️ Redirecting Output to a File · 🗂️ Streams Are File Descriptors · 🌍 Real-World Patterns | 0 example labels · 15 shell blocks · 2 diagrams · 5 numbered practice steps · 5 incoming files |
| 6 | 🌱 What an Environment Variable Is · 📤 Setting Variables with `export` · 🔎 Viewing Variables · 💾 Startup Files: Making It Permanent · 🔄 `source` vs. Running a Script · 📜 Shell History · 🛣️ PATH · 🩺 Common Failures | 1 example labels · 12 shell blocks · 3 diagrams · 4 numbered practice steps · 9 incoming files |
| 8 | 👤 Users and Groups · 🔢 A User Is a Number · 📁 Where Accounts Are Stored · ➕ Creating Users · 👥 Groups and Membership · 🔄 `su` and `sudo` · 🛠️ Modifying and Deleting · 🖥️ Setting Up a Server's Accounts | 1 example labels · 10 shell blocks · 3 diagrams · 4 numbered practice steps · 8 incoming files |
| 9 | 🔎 Reading `ls -l` · 🧭 Which Set Applies · 🔤 What `r`, `w`, and `x` Mean · 👤 Changing Ownership · ✏️ `chmod` Symbolic Mode · 🔢 `chmod` Numeric Mode · 🛡️ umask and Special Bits · 🔑 Permissions That Programs Enforce · 🩺 Common Failures | 2 example labels · 8 shell blocks · 2 diagrams · 4 numbered practice steps · 8 incoming files |
| 10 | ⚙️ What a Process Is · 🧬 Process Attributes · 💻 Inspecting Processes · 📡 Signals · 🔫 `kill` and the Safe Stop Order · 🗂️ `/proc` and `lsof` · 🧬 Inheritance · 🐳 Processes in Containers · 🚑 Troubleshooting Pattern | 0 example labels · 10 shell blocks · 5 diagrams · 4 numbered practice steps · 13 incoming files |
| 11 | 🌱 init and systemd · 🧩 Units and Unit Files · 🩺 Reading `systemctl status` · ▶️ Start, Stop, Restart, Reload · ⏰ Enable and Disable · 📜 Reading Logs with `journalctl` · 🛠️ Running Your Own App as a Service · ✏️ Overriding a Package's Service · ⏲️ Timers Instead of cron · 🐳 Containers Don't Boot · 🩺 Common Failures | 1 example labels · 15 shell blocks · 6 diagrams · 5 numbered practice steps · 7 incoming files |
| 14 | 🗺️ The Big Picture · 📍 IP Addresses · 🏠 LAN, Switch, Router, WAN · 🧮 Subnets and CIDR · 🚪 Default Gateway · 🔁 NAT · 🖥️ Interfaces: One Door per Network · 💻 Commands · 🩺 Troubleshooting Bottom-Up | 1 example labels · 4 shell blocks · 4 diagrams · 4 numbered practice steps · 4 incoming files |
| 15 | 🔌 Ports · 🎯 The Bind Address · 🔗 Sockets: Local and Peer · 💻 Reading `ss` · 📛 DNS and Domain Names · 🔎 How DNS Resolution Works · ⏱️ TTL and Record Types · 🩺 Troubleshooting | 1 example labels · 5 shell blocks · 3 diagrams · 3 numbered practice steps · 7 incoming files |
| 16 | 🧱 `ssh` and `sshd` · 🔐 How Key Login Works · 🛠️ Setting Up Key Login · 🎯 Why SSH Is Attacked All Day · 🧩 How sshd Reads Its Config · 🔒 Keys Only, No Root · 🚧 Reducing the Noise with fail2ban · 🩺 Common Failures | 0 example labels · 13 shell blocks · 3 diagrams · 3 numbered practice steps · 8 incoming files |
| 17 | 🚪 Attack Surface · 🧱 What a Firewall Does · 📬 Port Forwarding · 🐳 Why Docker Bypasses ufw · 🛡️ Three Layers That Actually Work · 🔎 Auditing Exposure | 0 example labels · 8 shell blocks · 3 diagrams · 3 numbered practice steps · 7 incoming files |
| 23 | 🎯 What an Audit Is · 🧾 The Shape of a Finding · 🚦 Severity · 🗺️ Drawing the Doors · 🔎 What to Check · 🛠️ Safe Fix Order · 📋 Worked Example: A Fictional Lab | 3 example labels · 0 shell blocks · 3 diagrams · 3 numbered practice steps · 3 incoming files |

**Source and teaching checks for Sprints 1–2**

- **9** · Bible pp. 103–104 [PDF 135–136] for listing · CompTIA pp. 133–134 [149–150] for class selection and paths · pp. 130–132 [146–148] for ownership · pp. 134–137 [150–153] for chmod · pp. 138–142 [154–158] for creation and special modes · p. 134 for application path checks, with OpenSSH for policy. Expand narrow ownership, traversal, sticky and editor saves.
- **8** · CompTIA pp. 408–412 [424–428] for IDs, records and account roles · pp. 412–415 [428–431] for creation · pp. 418–419 [434–435] for groups · pp. 416–418 [432–434] for lifecycle · Bible p. 549 [573] for scope of root access. Explain live credentials versus account lookup, policy for one command and a service-owned data path.
- **1** · CompTIA pp. 51, 55–58 [67, 71–74] for interpreter and words · Bible pp. 60–61, 64–69, 73–74, 86–87 [93–94, 97–102, 106–107, 119–120] for shell, running, lookup, completion and help. Studied SDGL p. 6 supplies POSIX. Show lookup order and distinguish missing name from failure to execute.
- **2** · CompTIA pp. 72–77 [88–93] and pp. 116–117, 122–128 [132–133, 138–144] for tree, paths, files and links · Bible pp. 99–103, 107–109, 121–125, 320–322 [131–135, 139–141, 153–157, 349–351] for listings, file commands, find and rsync. Studied SDGL Ch.5 supplies line endings and FUSE. Trace a release entry to its target.
- **3** · Bible pp. 112–118 [144–150] and CompTIA pp. 94–97, 101 [110–113, 117] for modes, movement, editing, copy, search and Ex commands. Vim help supplies settings, splits and backup behavior where the books are brief. Show exact keys and resulting buffer or disk state.

The later sprints retain the sources listed in their notes as starting points. Verify each relevant passage and its printed page when that sprint is in scope.

---

### Sprint 1 archive and checks

- Reviewed 9 permissions sections and 8 identity sections. The two notes follow the same Atlas worker from live groups through pathname lookup, mode selection and the final permission check.
- Checked 34 worked examples, 17 sourced book drawers, 35 questions with individual answers and six exercises, including four added practice drawers.
- Ran all three unprivileged permission exercises and the identity starter. The two remaining identity exercises require a disposable Ubuntu VM with administrator access. The current lab could not create an isolated user namespace.
- Checked Markdown structure, fences, source-status rows and wikilinks. No Obsidian Reading View or Live Preview test was available.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/9. Ownership and Permissions - Original.md | fce3902eabf13e79353416730aeadcc3dcca0bf1bc1078999c8b6aa36bd4f560 |
| Linux/Linux Handbook/old/8. Users, Groups, and sudo - Original.md | 4e149991d432048939e4aafc0fe64b018b9c816cc163136182835176890f72eb |

---

### Sprint 2 archive and checks

- Reviewed 7 shell sections, 9 file sections and 8 Vim sections. Traced Bash command resolution, release entries through rename and replacement, and Vim keystrokes from buffer changes to disk. Checked all 48 worked examples, 24 sourced book drawers, 48 prediction answers and 11 exercises, including eight added practice drawers.
- Ran all 11 Sprint 2 exercises in a disposable scratch environment. Replayed Vim keystrokes in a temporary terminal and checked resulting files. Independently reproduced owner-class selection and the writable-file versus non-writable-parent save result from Sprint 1.
- Validated Markdown callout, table, fence and wikilink structure. Parsed and rendered all 11 diagrams across Sprints 1–2 to SVG with the engine bundled in the installed Obsidian package. Reading View and Live Preview were not exercised in the desktop app.
- Cross-checked the five active filenames, index links, SDGL map and original study-source status rows. Scope paused after Sprint 2 at the learner’s request.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/1. The Shell and How Commands Run - Original.md | 59b19c38da9e384bf3ba507ba5923aa77f4440570ca287c2e1d427a7885befca |
| Linux/Linux Handbook/old/2. Files and Directories - Original.md | 02a42d589c0c4b5497b7df129964a41ff683f11a70592e1c78bda435bc222198 |
| Linux/Linux Handbook/old/3. Editing Files with Vim - Original.md | 22d0925b45ccffa90dafd2cfd33e976aaa97f0fe2abec0766e0f347fb4d501fe |

---

### Sprint 3 archive and checks

- Reviewed 7 streams sections and 8 environment sections. Followed Atlas stdout and stderr separately, checked replacement and append, and compared the values seen by the parent shell, a child and a fresh launch.
- Checked 30 worked examples, 15 sourced book drawers, 30 independent prediction answers and six practical exercises, including four added practice drawers. All six exercises passed in scratch directories or scratch subshells.
- Checked Markdown, source statuses, heading links and navigation. The installed Obsidian engine rendered all five semantic-color diagrams with light and dark settings. The smallest explicit node-label contrast was 12.04:1. Desktop Reading View and Live Preview were outside this rendering check.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/4. Streams, Pipes, and Redirection - Original.md | 46bd233a0aa7d97981ed8817945f14ce6ff1255a4cdf89c077f239fb7a99cf8d |
| Linux/Linux Handbook/old/6. Environment Variables and Shell Startup - Original.md | 87ae92190b065b7fdc8cdb9d620925840cc0bb621886d93f3eb7d1912c1eb8f5 |

---

### Sprint 5 verification

- Reviewed 9 routing and 8 ports and DNS sections. Atlas traces the selected route, next hop, interface and source, then varies DNS, destination address and socket port independently.
- Checked 34 worked examples, 17 sourced book drawers, 34 independent predictions and six exercises, including four added practice drawers. Verified loopback route and ping, subnet math, listener scope, both established socket endpoints and DNS answer fields.
- Checked source statuses, heading links and Bash syntax. The Obsidian Mermaid engine rendered all seven diagrams in light and dark settings. Desktop views are tracked in Sprint 7.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/14. IP Addressing and Routing - Original.md | ca026a249d2c42fc16da445aa41ac50ee9ea3214c42396b8178633c8fb2be90b |
| Linux/Linux Handbook/old/15. Ports, Sockets, and DNS - Original.md | a28115a066b0f54603158d9f60c438cbd7ee9408cbabf7d0bc75285a554091d8 |

---

### Sprint 4 archive and checks

- Reviewed 9 process sections and 11 systemd sections. Followed Atlas’s effective identity, PID, signal handler and exit status, then compared a terminal launch with a managed launch and traced status and journal evidence to the first failing step.
- Checked 40 worked examples, 20 sourced book drawers, 40 independently revealed predictions and seven practical exercises, including five added practice drawers. The three standalone process exercises and systemd’s offline unit and calendar exercise passed. An independent Go test sent TERM to the test process and verified the example allowed an in-flight HTTP request to drain.
- The container PID exercise needs an isolated Docker VM. The two live systemd exercises need a disposable environment with a user manager and journal. These three exercises were not run.
- Checked Markdown, source statuses, heading links and navigation. The installed Obsidian engine rendered five process and six systemd diagrams in light and dark settings. The smallest explicit node-label contrast was 12.04:1. Desktop Reading View and Live Preview were outside this rendering check.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/10. Processes and Signals - Original.md | fba5d63ba4325653a5c8a470be2f94743f88670da0f004dafa9721e392c53b66 |
| Linux/Linux Handbook/old/11. systemd, Services, and Timers - Original.md | 7e39f835239e98d11428c028745e8f1a7e5b86abc94010b35d23b8fb8c7e8640 |

---

### Mermaid refresh · Handbook notes 0–2

- Refactored 6 diagrams in the index, The Shell and How Commands Run, and Files and Directories. Checked that every line outside the Mermaid fences matched the pre-refresh version.
- Applied the maintenance prompt’s semantic colors to steps, checks, successful outcomes and failures. Kept meaning in the node text and branch labels. Rendered all diagrams in two theme settings with Obsidian’s bundled engine and verified a minimum 12.04:1 label contrast on the explicit palette.
- Recorded the pre-refresh index and the current topic-note snapshots. The original pre-sprint archives remain independently verified.

| Pre-refresh archive | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/0. Linux Handbook - Original.md | c22a1cafad55ebd27774e49da288afd2e20a9a958fb457317121776c250e23b2 |
| Linux/Linux Handbook/old/1. The Shell and How Commands Run - Before Mermaid Refactor.md | 7a43ee2854cd35dd820eff4517009341bde90a1c3229fbfb0373a76d8c8814f3 |
| Linux/Linux Handbook/old/2. Files and Directories - Before Mermaid Refactor.md | 728fc0857bf305b2f90baa428eff79136647cdf0ac17ec1b3902c277856fe9cc |

---

### Sprint 6 verification

- Reviewed 8 SSH, 6 firewall and 7 server audit sections. Atlas traces account selection and key-file checks, bind and forwarding policy, and a read-only finding from observations to a scoped verification.
- Checked 42 worked examples, 21 sourced book drawers, 42 independent predictions and nine exercises, including six added practice drawers. Five local command blocks passed, and the firewall starter reuses the already verified loopback fixture. Two OpenSSH VM exercises and the two-VM UFW exercise were reviewed without applying live rules or changing a daemon.
- Checked Bash syntax, heading links and source statuses. The Obsidian Mermaid engine rendered all nine diagrams with light and dark settings. Desktop views are tracked in Sprint 7.

| Archive path | SHA-256 verified before editing |
|---|---|
| Linux/Linux Handbook/old/16. SSH Keys and Hardening - Original.md | ddae9f8196b7c65f5989ed16c13f980e295260842e3a30e8d1fb58e668b3b0a9 |
| Linux/Linux Handbook/old/17. Firewalls and Network Exposure - Original.md | bab6c66f84d35445cb45d870d80b9f95a7992a6a867f1ece114bd30cc5994410 |
| Linux/Linux Handbook/old/23. Auditing a Server - Original.md | 7da37d6b1f135483ec6059a119ed147fbd9bc0908bd23ab8ada6900c12c0399b |

---

### Sprint 7 verification

- Verified all 14 canonical active topic notes and their 14 pre-edit originals. Every original matches its recorded SHA-256 and the tracked baseline. The three separate index or diagram-refresh snapshots also match their recorded SHA-256 values.
- Sprints 5–6 refactored notes 14, 15, 16, 17 and 23 across 38 teaching sections, with 76 worked examples, 38 book-detail drawers, 76 independently revealed predictions and 15 practice exercises, including 10 optional drawers. The completed Handbook has 114 teaching sections, 228 worked examples, 114 book-detail drawers, 229 independent predictions and 45 practice exercises, including 31 optional drawers.
- Updated the maintenance prompt with the approved visible teaching, drawer, citation, exercise and verification rules. Added direct links from the SDGL README coverage map to all 14 active notes. Reviewed the index and its nine planned reservations against the notes and source statuses. Reconciled the tracker headline with the verified archives.
- Checked Markdown links and headings, navigation, references, tables, fences and Bash syntax. Corrected the shell placeholder in note 10, clarified the SSH and firewall review commands and answers, and applied the approved colors to six older diagrams in notes 3, 8 and 9. Obsidian’s Mermaid engine rendered all 44 active Handbook diagrams in light and dark settings. The smallest explicit palette contrast was 12.04:1.
- Separately tested the desktop app in a scratch vault. Notes 3, 14, 16 and 23 showed collapsed examples, depth and independently revealed predictions in Reading View. Representative book drawers opened in Live Preview, and the updated Vim state diagram rendered in Obsidian.
- Three Sprint 6 disposable-VM exercises were checked for instructions and expected outcomes without changing a live SSH daemon or firewall. Earlier sprint rows retain their VM and runtime verification gaps. This plan and the Study Pilot remain available for review.

---

## ✅ Definition of done for each sprint

- [x] **Closed view** · A returning beginner can explain the purpose, read the syntax and predict the result without opening a drawer.
- [x] **Expanded view** · Each teaching section has 2–4 explained examples, a sourced deep dive and 2–3 predictions with independent answers. Count by section so a strong section cannot hide a missing one.
- [x] **Reasoning** · Every surprising result identifies the exact decision, the evidence used and why another outcome was possible under different conditions.
- [x] **Practice** · Verify safe exercises in isolation as the intended user. Record untested prerequisites or environment-specific results honestly.
- [x] **Archive** · Confirm each refactored topic has a verified pre-edit copy in `old/` and that the active note retains its original path.
- [x] **Preservation** · Review the diff for lost material, broken links, duplicate sections, privacy, formatting and accidental study-status changes.

| Sprint | Notes checked | Sections covered / total | Practice and rendering checks | Gaps or next step |
|---|---|---|---|---|
| 0 | 14 inventoried | 114 mapped in the original inventory | Baseline only | Section-level source map recorded for Sprints 1–2 |
| 1 | 2 complete, 2 originals verified | 17 / 17 | 4 local exercises passed · Markdown and links checked | 2 privileged VM exercises and Obsidian rendering untested |
| 2 | 3 complete, 3 originals verified | 24 / 24 | 11 local exercises passed · Markdown and links checked · 6 diagrams rendered by Obsidian’s engine | Obsidian Reading View and Live Preview untested |
| 3 | 2 complete, 2 originals verified | 15 / 15 | 6 exercises passed · Markdown and links checked · 5 diagrams rendered in light and dark settings | Desktop Obsidian views untested |
| 4 | 2 complete, 2 originals verified | 20 / 20 | 4 exercises and a Go shutdown test passed · Markdown and links checked · 11 diagrams rendered in light and dark settings | 3 live-runtime exercises and desktop Obsidian views untested |
| 5 | 2 complete, 2 originals verified | 17 / 17 | 6 exercises passed · 7 diagrams rendered in light and dark | Desktop Obsidian views tracked in Sprint 7 |
| 6 | 3 complete, 3 originals verified | 21 / 21 | 6 exercise checks passed · 9 diagrams rendered in light and dark | 3 disposable-VM exercises unrun |
| 7 | 14 active notes and 14 originals verified | 114 / 114 | 44 diagrams rendered in light and dark · 4 representative notes checked in both Obsidian views | VM and live-runtime exercise gaps recorded in Sprints 1, 4 and 6 |
| 8 | 8 active notes · 17 archive checksums verified | 10 / 10 | Safe scratch CLI checks passed · loopback socket check passed on subsequent isolated run | Administrative group/service operations reviewed without applying live changes |
| 9 | 14 active notes · 17 archive checksums verified | 104 / 104 (49 changed, 55 retained) | 150 Bash fences · 277 citation endpoints · scratch CLI and loopback checks | Earlier VM and live-runtime exercise gaps retained |
| 10 | Index and 14 active topic notes · 17 archive checksums verified | 44 / 44 diagrams | 88 renders · 16 desktop view/theme checks · 6 drawer interaction checks | Prior runtime exercise gaps carried forward; editorial and rendering work complete |

**Final verification** · Sprints 0–10 complete. All 114 canonical teaching sections have been reviewed in the follow-up pass (59 changed, 55 retained). All 44 active diagrams now follow Pattern C. The original source-status rows, progress map, pilot and recorded archives are intact.
