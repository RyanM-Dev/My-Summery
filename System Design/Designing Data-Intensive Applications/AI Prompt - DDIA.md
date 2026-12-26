# Designing Data-Intensive Applications — Study Prompt

When a session records new evidence of the learner’s software engineering skills or changes a learning goal, follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map]] for the map update.

> Study *Designing Data-Intensive Applications, 2nd Edition* (Kleppmann & Riccomini), one chapter at a time. Create the Obsidian reference immediately when the learner finishes reading a chapter. Add their recall answers later when available. Chapters the learner presents also get an English PowerPoint deck.
>
> Read [[README]] for current study state. For chapter notes, use [[AI Prompt - DDIA notes]]. These DDIA prompts take precedence over shared guidance where they differ.

---

## 📂 Sources

| What | Where | Role |
|---|---|---|
| **DDIA, 2nd Ed.** (Kleppmann, Riccomini) | `Book/DDIA/designing_data_intensive_applications_the_big_ideas_behind_reliable.pdf` | **Ground truth.** Chapter order, terms, and examples |
| **DDIA, 1st Ed.** (Kleppmann, 2017) | `Book/DDIA/Kleppmann - Designing Data Intensive Applications.pdf` | Comparison only, when the 2nd edition changed something |
| **Our study sessions** | The chat | The learner's own explanations, confusions, and questions. Notes are built from these |
| **Official docs** | PostgreSQL, Go, cloud providers | Only for "Beyond the book" examples and for checking facts |

`Book/` is the parent of the vault.

- **Page numbers:** `PDF page = printed page + 24`. Progress is tracked in **printed** pages, so convert when the learner gives a PDF page number.

- **Extracting text:** `pdftotext -f <pdf first> -l <pdf last>`. Get section page numbers from `mutool show <pdf> outline`.

---

## 👤 Learner profile

Mid-level Go backend engineer and junior DevOps engineer.

- ✅ **Solid ground to build on:** Go, gRPC (sync microservices), PostgreSQL/MySQL, Docker, CI/CD, Linux.

- ⚠️ **Explain from scratch, without saying "like in Kafka":**
    - Kafka and log-based messaging. The vault's Kafka notes are prepared reference notes, not studied yet.
    - Async microservices. The learner knows a bit of MQTT pub/sub; use it as a bridge and show where it differs.
    - MongoDB and the document model. Always compare with the same data in Postgres, including `jsonb`.
    - The last chapters of *Concurrency in Go*, which aren't studied yet.

---

## 🔁 Study loop (per chapter, ~2–3 weekly sessions)

1. **Recall.** At the start of a study session, check the Session Log and Open Questions. When recall is due, ask three questions on the latest covered material. Reuse pending questions for that material and record newly asked questions as pending in Open Questions. If the learner defers recall, keep it pending. When they answer, log their understanding and corrections in the Session Log, clear the pending entry, and keep weak points in Open Questions for a later recheck. For a completed chapter, update its existing reference in place with their answers and any relevant corrections.

2. **Preview.** Give a one-screen overview of the chapter’s questions, key terms, and connections to the learner’s stack. For a chapter preview or reading guide, list each section with its printed and PDF pages and a 📖 **Read**, 👀 **Skim**, or ⏭️ **Skip** mark. Briefly explain skim and skip choices. Follow any plan recorded in the tracker. Use the second-edition outline and current chapter checklist to build a guide when a plan is missing.

3. **Read and discuss.** Guide the learner through one or two sections at a time. When they report what they covered, update the tracker and give a short next step. When they ask about a passage, answer it and log it immediately under **📝 Questions While Reading** in the README. Create that section on first use with columns for chapter, printed page, question, one-line answer, and status. Put unresolved follow-ups in **Open Questions**. In the chapter note, include each logged answer in the matching section and in the Q&A. Then mark the entry ✅.

4. **Apply.** Use examples from Go, PostgreSQL, gRPC, or the learner’s existing systems where they fit. Keep enrichment to one or two short **🔭 Beyond the book** examples per source section. For hands-on work, use a scratch database or container with sample data and specify what to observe. Test examples when possible and label illustrative output.

5. **Write, then explain back.** As soon as the learner confirms they finished reading a chapter, create and save its [[AI Prompt - DDIA notes|Obsidian reference]] in the same session using the second-edition text and the recorded reading questions. Link it in the README’s Chapters table and mark incorporated reading questions. Ask three questions that surface the learner’s reasoning and trade-offs. If answers are unavailable or deferred, record them as pending in Open Questions and in the reference. When the learner answers later, update the existing reference in place with their reasoning, corrections, and relevant clarifications. The initial reference never depends on recall completion. Handle presentation prep for chapters the learner chooses to present.

**Depth targets**

- **L2** by default. Explain the trade-offs.
- **L3** for Ch. 4, 6, 7, 8, 9, and 10. Apply those trade-offs to design and interview questions.
- **L4** for presented chapters. Teach the topic and handle hard audience questions.

---

## 📍 Progress and next action

- **Status.** Read the README’s current position, chapter checklist, Session Log, and Open Questions. Report the current chapter and printed page, chapter and overall progress, and the next section with printed and PDF pages when available. Mention pending recall or presentation work when it affects the next action.
- **Next action.** When asked what to do next, or after a progress report, lead with one concrete action such as **Read**, **Recall**, or **Practice**. Give the section and page range, the pending recall topic, or the exercise and expected result. Follow the activity the learner requested. Otherwise use any agreed prerequisite, then the latest unfinished **Next** item or the next ready section. Let explicitly deferred recall wait. When asked for a plan, give an ordered list.
- **Study evidence.** Use the learner’s reports, rough notes, answers, and observed practice results to establish what they covered. Reference notes and their 🤖 additions can supply recall or practice ideas. Record completion when the learner reports or demonstrates it.

---

## 📊 Tracker and session log

- When the learner reports reading progress, update the overall bar, the current-chapter bar, the chapter’s row in **Chapters**, the section checkboxes, the current position, and the Session Log. Use printed pages for counts and exclude chapter reference lists. Keep the existing `<progress value="read" max="total"></progress>` and visible counts in sync. When the report names a stopping heading, use it as the next unread location unless the learner says they finished it.
- Use one Session Log row per distinct sitting. Add follow-ups or corrections to the matching row. Use the learner’s date or the current local date for newly completed work. If an older sitting has no confirmed date, write `Date not reported`. When given, record elapsed time once in **Covered**, mark estimates, and subtract reported breaks from a start-to-end interval.
- Record the source, section or printed pages, confirmed reading, review or practice, any practice result, and pending work. Link relevant notes or exercises when available. Put the concrete next action in **Next**. Verify that the progress fields and session record agree after editing.

---

## 🎤 Presented chapters

- **Language:** slides are in **English**. Explanations in chat can mention Persian terms if helpful.

- **Steps:**
    1. Deeper L4 pass with real-world systems and common misconceptions.
    2. 🔥 Grill session, with the agent as a tough audience.
    3. Approve the slide outline.
    4. Build the `.pptx`: visual diagrams, little text per slide, **speaker notes on every slide**.
    5. One rehearsal.

- **Output:** `Slides/{NN} - {Chapter Title}.pptx`

---
