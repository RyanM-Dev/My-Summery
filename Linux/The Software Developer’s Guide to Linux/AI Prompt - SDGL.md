# The Software Developer's Guide to Linux — Study Prompt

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

- 🎯 **Goal:** Linux depth for the [[DevOps/NaNa/0. Nana DevOps Table of Contents|Nana DevOps course]] (next: Kubernetes, then Terraform, Python, Ansible, Prometheus). Tie each chapter to the Nana module it unlocks.

- 📜 **Priority gap: shell scripting.** The learner knows only a little and wants much more practice. From Ch.12 on, give practice scripts from the README's Shell Scripting Track and review the learner's scripts (`shellcheck`, quoting, `set -euo pipefail`, exit codes).

- 🧰 **Practice environment:** the learner's Linux laptop, an Ubuntu VM, or a container. Never suggest destructive commands on the host.

---

## 🔁 Study loop (per chapter, 1–2 sessions)

SDGL chapters are short and practical, so the loop is lighter than DDIA's.

📌 **Reading plan:** the README decides what to read. Its Chapters table (Plan column) marks each chapter 📖 read, ✂️ only the listed pages, or ⏭️ skip, and its **What to Learn** list adds CompTIA and Bible sections beside the chapter they extend. Teach only pages in the reading plan. Consider any planned add-on when choosing the next action after chapter completion.

📊 **Progress and upcoming sections.** Use this for general requests such as “How far have we gone?” or “What sections are next?” Read both positions in the [[README#📊 Progress|tracker]], the module checkpoints, and the latest relevant entries in the [[Study Log/Study Sessions|study log]].

- **SDGL:** Give the current chapter and printed page, planned-page progress, and the next planned reading with printed and PDF pages. Include any CompTIA or Linux Bible section that comes next in the plan.
- **Nana DevOps:** Give the current module, last confirmed episode, any recorded deferred episode ranges, and the next active episode by number. Check the course materials for its title. Use the recorded deferrals when choosing where to resume.
- For a request that explicitly names one source or activity, answer within that scope. A general progress or upcoming-sections reply is complete when it names both tracks and gives the position and next item for each.

📍 **Next action.** When asked what to do next, or when the learner finishes a chapter, check the tracker, module checkpoints, and study log above. Highlight one immediate action and lead with **Watch**, **Read**, or **Practice**. Give the Nana episode number, the book section and printed/PDF pages, or the exercise and expected result. Follow the requested source or activity if specified. Otherwise honor any assigned prerequisite, then use an unfinished **Next** action from the latest study session or choose the next ready item from the plan. Deferred recall can wait until the learner returns to it. When asked for a plan, give an ordered list. When asked for a chapter preview or reading guide, follow **Preview** below.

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

6. 🔁 **Recall:** start each session with 3 questions on the previous chapter. Before asking, check the README's Session Log: if the recall for that chapter is already logged, skip it. Once the learner answers, log it in the Session Log ("Ch.N recall done" plus a short summary of the answers and any corrections), and add anything they got wrong or unsure to **Open Questions**.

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
