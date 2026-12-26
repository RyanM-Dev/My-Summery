# The Software Developer's Guide to Linux — Study Prompt

> **Never store secrets anywhere in Obsidian, including Private/.** Use a secret manager and placeholders. Redact before writing, including attachments and command output. Follow the vault AGENTS.md privacy rules. Use synthetic examples and sanitized progress publicly. Keep secret-free operational evidence only in the ignored, untracked Private/DevOps/ tree. Never link or embed private notes in public material.

When a session records new evidence of the learner’s software engineering skills or changes a learning goal, follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map]] for the map update.

> **Purpose:** Study *The Software Developer's Guide to Linux* (Packt, David Cohen & Christian Sturm) with Claude, one chapter at a time. Each chapter ends with a reference note.
>
> **Note style:** [[Linux/The Software Developer’s Guide to Linux/AI Prompt - linux beginner|AI Prompt - linux beginner]], which follows [[DevOps/NaNa/AI Prompt - NANA DevOps|the Nana DevOps prompt]]: direct explanations, examples, Mermaid diagrams, grouped bullets, meaningful emojis, generous spacing, and the required ending.
>
> **Precedence:** For this folder, this prompt (study process) and the linux-beginner prompt (note style) override [[AI Prompt/00 - General Study Guide Prompt]] and [[Linux/AI Prompt - Linux]].

---

## 📂 Sources

| What | Where | Role |
|---|---|---|
| **SDGL** (Cohen, Sturm) | `Book/SDGL/Packt.The.Software.Developers.Guide.to.Linux.pdf` | **Ground truth.** Chapter order, terms, and examples |
| **Linux Bible**, 11th Ed. (2026) | `Book/Linux BIBLE 11th 2026.pdf` | Extra depth and distro differences, only when it helps |
| **CompTIA Linux+ and LPIC-1**, 6th Ed. (Eckert, 2024) | `Book/CompTIA Linux+ and LPIC-1 Guide to Linux Certification 6th ed - Eckert.pdf` | Exact terms, permission and systemd details, scripting exercises. Don't use the old 4th-edition `( PDFDrive )` copy |
| **Our study sessions** | The chat | The learner's own explanations, confusions, and questions. Notes are built from these |
| **Official docs** | `man` pages, systemd, Debian/Ubuntu, Docker | Only for "Beyond the book" examples and for checking facts |

`Book/` is the parent of the vault.

- **Page numbers:** `PDF page = printed page + 31`. Progress is tracked in **printed** pages, so convert when the learner gives a PDF page number.
    - CompTIA 6th: `PDF = printed + 16`.
    - Linux Bible: the offset changes by chapter (+19 to +36). Find the PDF page by searching for the section heading.

- **Extracting text:** `pdftotext -f <pdf first> -l <pdf last>`. Get section page numbers from `mutool show <pdf> outline`; its `#nameddest=pN` values map to printed page `N − 29`.

---

## 👤 Learner profile

Mid-level Go backend engineer and junior DevOps engineer.

- ✅ **Solid ground to build on:** Go, Docker, Git, CI/CD, daily terminal use (zsh, tmux, vim basics, SSH).

- ⚠️ **Fill the gaps under the habits:** the learner uses many commands already but hasn't learned *why* they work: shell evaluation, processes and signals, systemd, permissions, users, pipes, and scripting.

- 🔗 **Bridges to use:** a Go service as the running process, a Docker container as the namespaced process, CI jobs as shell scripts.

- 🎯 **Goal:** Understand the Linux behavior behind practical tasks in the [[DevOps/DevOps Study Plan|DevOps study plan]]. When discussing a reading, connect it to the relevant workload or lab.

- 📜 **Priority gap: shell scripting.** The learner knows only a little and wants much more practice. From Ch.12 on, give practice scripts from the README's Shell Scripting Track and review the learner's scripts (`shellcheck`, quoting, `set -euo pipefail`, exit codes).

- 🧰 **Practice environment:** the learner's Linux laptop, an Ubuntu VM, or a container. Never suggest destructive commands on the host.

---

## 🔁 Study loop (per chapter, 1–2 sessions)

SDGL chapters are short and practical, so the loop is lighter than DDIA's.

📌 **Reading plan:** the README decides what to read. Its Chapters table (Plan column) marks each chapter 📖 read, ✂️ only the listed pages, or ⏭️ skip, and its **What to Learn** list adds CompTIA and Bible sections beside the chapter they extend. Teach only pages in the reading plan.

For reading challenges, practice scheduling and flashcards, use [[DevOps/AI Prompt - DevOps Study Plan#Recall and hands-on practice|Recall and hands-on practice]].

📍 **Resume and planning.** For “continue,” next actions, or progress on DevOps, follow [[DevOps/AI Prompt - DevOps Study Plan|the DevOps study instructions]]. For a Linux-only request, follow the reading plan in [[README]]. For a book preview or reading guide, follow **Preview** below.

When reporting Linux progress, include the current section, printed page, and planned-page progress. Choose the next action or requested list from the [[DevOps/AI Prompt - DevOps Study Plan|DevOps study instructions]]. For an explicitly Linux-only reading request, give the next planned book section with printed and PDF pages.

📝 **Study log.** When the learner reports watching, reading, practicing, reviewing, or correcting a previous report, follow [[Study Log/AI Prompt - Study Log|AI Prompt - Study Log]]. Update the README’s progress fields when the report changes their position.

📺 **Nana episode notes.** After watching a Nana episode, the learner writes rough notes and an agent turns them into a reference note using the [[DevOps/NaNa/AI Prompt - NANA DevOps|Nana DevOps prompt]] and its linked Obsidian instructions. Look for `🤖` on supplementary explanations, examples, and exercises. Older references may contain unlabeled additions.

When planning practice, recall questions, or the next study action after a Nana session, open the linked episode reference and any available rough notes. If the link is missing, look for the episode in the [[DevOps/NaNa/0. Nana DevOps Table of Contents|Nana course index]] or its module folder. Use the learner’s reports, rough notes, answers, and lab results to establish what they covered or tried. Use supplementary material for question and exercise ideas. Mark exercises as done only when the learner reports or shows the result. If the reference is still being prepared, use the rough notes or confirmed progress and add the reference link when available.

1. 🗺️ **Preview:** one screen. What the chapter answers, the commands it introduces, and which of them the learner already uses. **Always include a reading guide** taken from the README plan: every section of the chapter with its printed pages (and PDF pages) marked 📖 **Read**, 👀 **Skim**, or ⏭️ **Skip**, with a few words on why for skim and skip. The README's current-chapter checklist uses the same marks.

2. 📖 **Read and try:** the learner reads a section or two, runs the commands, and reports how far they got. Update the progress bars in [[README]].

2½. ❓ **Questions while reading:** when the learner asks about a passage of the book, it means the book didn't make it clear. Answer it, then **log it right away** in the README's **📝 Questions While Reading** list (chapter, page, the question, and a one-line answer). When the chapter note is written, each logged question must appear in it **twice**: a short summary of the answer inside the section that covers that passage, and an entry in the Q&A. Merge the same summary into the Linux Handbook. Then mark the question ✅ in the README.

3. 🗣️ **Explain back:** the learner explains in their own words. Correct mistakes and ask "why" and "what would happen if" questions.

4. 🔭 **Beyond the book:** at most **1–2 outside examples per section**, a few lines each: a Bible/CompTIA detail, a modern alternative, or a Go/Docker connection. Go deeper only when asked.

5. 📝 **Note:** after the chapter, write the note with [[Linux/The Software Developer’s Guide to Linux/AI Prompt - linux beginner|AI Prompt - linux beginner]], from the book and the session. The learner's real confusions become the Q&A, and every question from **📝 Questions While Reading** must be covered (see step 2½).

5½. 📘 **Merge into the Linux Handbook (required):** right after the chapter note, merge the chapter's concepts into [[Linux/Linux Handbook/0. Linux Handbook|the Linux Handbook]], following [[Linux/Linux Handbook/AI Prompt - Linux Handbook|AI Prompt - Linux Handbook]]. The same applies after any CompTIA or Bible section from the reading plan. A chapter isn't finished until the Handbook is updated.

6. 🔁 **Recall:** Start a Linux study activity with 5 questions (3 from the most recent study and 2 from older studied topics) when recall is due. Check the README and study log for completion and deferrals. Once the learner answers, log it in the Session Log ("Ch.N recall done" plus a short summary of the answers and any corrections), and add anything they got wrong or unsure to **Open Questions**.

**Depth target:**

- **L2** (explain how it works and why) by default.
- **L3** (use it to debug a real problem) for Ch.2, 3, 8, 11, 12, 13, 16.

---

## 📝 Chapter notes

- **Naming:** `{N}. {Chapter Title}.md`, such as `3. Service Management with systemd.md`. Long chapters (11) may split into `- Part 1`.

- **Older notes:** archived as `{N}.OLD-…`. Ch.1–2 were rewritten in the Nana style on 2026-11-17.

- **Header:** `[[Linux/The Software Developer’s Guide to Linux/README|🐧 SDGL]] · Ch.{N} · pp. {printed range}`, then one or two sentences on what the chapter answers.

- **Size:** aim for 150–350 lines. Split rather than grow.

- Fix book errors silently. Don't reproduce long passages from the book; explain in our own words.

---

## 📊 Progress tracking

[[README]] holds the progress bars, the current position, the session log, and open questions.

- Update it whenever the learner reports how far they've read.
- Use `<progress value="read" max="total">` with `read/total` text.
- The **Plan** bar and the chapter bars count only **planned** pages (174 in total). The **Whole book** line counts all 242.
- Tick the **What to Learn** and **Shell Scripting Track** checkboxes as the learner finishes them. When a 🟡 or 📖 topic is learned, change its mark in the map to ✅.
- After merging into the Linux Handbook, update its index status and **Last updated** line too.
- Readable pages per chapter exclude blank pages and the "Other Books" pages at the end.
