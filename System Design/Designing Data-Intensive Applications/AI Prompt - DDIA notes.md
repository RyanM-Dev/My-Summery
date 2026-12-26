# DDIA — Chapter Reference Notes Prompt

When a session records new evidence of the learner’s software engineering skills or changes a learning goal, follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map]] for the map update.

> Turn a chapter of *Designing Data-Intensive Applications*, 2nd Edition, and the learner’s study session into a practical Obsidian reference. [[AI Prompt - DDIA]] governs the study workflow, sources, depth targets, and tracking.
>
> Use the teaching, layout, examples, diagrams, Q&A, and editing guidance in [[DevOps/NaNa/AI Prompt - NANA DevOps|the Nana DevOps prompt]]. Use the shared [[AI Prompt/00 - General Study Guide Prompt#Marking AI additions|AI addition rules]]. Apply the DDIA conventions below where guidance differs.

## Creation and later recall updates

- Create and link the first complete reference in the same session that the learner reports finishing the chapter, using the confirmed reading, second-edition text, and reading questions. Pending recall answers do not delay creation.
- Include a short Chapter recall section that links to the pending questions in the tracker. After the learner answers, update the existing reference in place, record their understanding and corrections, and integrate useful clarifications into the relevant concepts and Q&A. Keep generated answers distinct from learner-provided answers.
- Preserve the filename and existing content during these incremental recall updates. The OLD convention applies to replacing or regenerating a reference, rather than routine updates to it.

## Build the note

1. Read the relevant second-edition sections, the learner’s reports, and the tracker’s **Questions While Reading** and **Open Questions**. Use the second edition for chapter order, terminology and examples. Use the first edition for relevant comparisons and official docs for fact checks or brief enrichment.
2. Follow the chapter’s section order. Use one concept per heading and move from the problem and a concrete example to the mechanics and the trade-off. Prefer short paragraphs, grouped bullets, meaningful emojis, and blank lines around lists, diagrams, and callouts. Use **colored Mermaid charts** compatible with Obsidian when a diagram clarifies a data flow, architecture, or sequence. Pair comparison tables with a short explanation of when each choice fits.
3. Build from the learner’s Go, PostgreSQL/MySQL, gRPC, Docker, and CI/CD experience. Introduce Kafka and asynchronous messaging from first principles, using MQTT as a bridge where relevant. Compare document-model examples with the same data in PostgreSQL, including `jsonb` where useful.
4. Work each logged reading question into the matching section and the Q&A. Use one or two **🧪 Interview Q&A** blocks with three to five questions each and answers under `> [!answer]- 📋 Answers`. Add a focused exercise when it helps test a trade-off. Give the expected observation and use sample data in an isolated environment.
5. Label outside examples **🔭 Beyond the book** and keep them to one or two short examples per section. Use **🤖** at the smallest applicable unit for supplemental explanations, examples, commands, exercises, or facts beyond the learner’s rough notes or confirmed reading. Preserve the mark when reusing material. Give the accurate explanation directly and paraphrase the book.

## 🎨 Linux Handbook style

Follow [[Linux/Linux Handbook/10. Processes and Signals]] for visual pacing.

- Give the title and each heading a meaningful emoji. Mirror section emojis in the collapsed contents and keep heading links working.
- Carry emojis into the text. Start grouped bullets and quick-reference rows with a relevant symbol, bold the key term, and leave a blank line between explanatory bullets. Keep ordinary paragraphs uncluttered.
- Use native Obsidian callouts for color. Choose blue `[!info]` for key ideas, purple `[!example]` for worked examples, amber `[!warning]` for pitfalls, and green `[!success]` for recommendations. Give each a descriptive title and keep 🤖 visible on additions. Preserve collapsed answers and recall status.
- Keep code, formulas, and Mermaid syntax free of decorative markup. Preserve chapter content and reading progress during styling edits.

## Colored Mermaid charts

- Use a small, consistent palette to distinguish roles or outcomes across diagrams. For example, use blue for services, green for storage, and red for failures. Label each role or outcome so the chart also works in grayscale.
- In flowcharts, define styles with `classDef` and apply them to nodes with `:::` or `class`. Choose high-contrast text, fills, and borders that remain readable in light and dark themes.
- Use styling supported by each diagram type. For example, use `rect rgba(70, 130, 220, 0.15)` through `end` to highlight a phase in a sequence diagram.

## Obsidian format

- **Filename.** `{NN} - {Chapter Title}.md`. Aim for 200–400 lines and split long chapters into `{NN} - {Chapter Title} - Part 1.md` and subsequent parts when useful. Preserve existing notes using the vault’s OLD convention if replacing them.
- **Opening.** `[[System Design/Designing Data-Intensive Applications/README|📘 DDIA]] · Ch.{N} · pp. {printed range}`, a collapsed contents callout, and one or two sentences on what the chapter answers.
- **Ending.** 📋 Quick Reference, 🧠 Things to Remember (four to six items), 💡 Pro Tips (three to four items), and 🔗 Related Topics with links to existing vault notes and adjacent chapters when available.

Return the finished Obsidian Markdown.
