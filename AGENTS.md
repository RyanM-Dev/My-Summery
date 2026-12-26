# Workspace Instructions

**Never store secrets anywhere in this vault, including the ignored Private/ directory.** Keep passwords, private keys, tokens, cookies, recovery codes, connection strings with credentials and secret values in a dedicated secret manager. Use empty placeholders or non-sensitive references only. Never copy raw environment files, authentication headers, unreviewed output, screenshots or backups into notes or attachments. Redact before writing. If a secret appears, stop copying it, alert the learner without repeating it and recommend rotation if exposed.

Treat everything outside the vault-root Private/ folder as public. Use fictional infrastructure and sanitized outcomes in lessons, prompts, study logs, flashcards and the Handbook. Omit real host identifiers, account mappings, inventories, incident evidence and remediation status. Never link to or embed local operational records from public notes. Private notes may link to public lessons.

Keep necessary, secret-free operational records under Private/DevOps/ only. Check that the actual destination is Git-ignored and untracked before writing. If either check fails, keep the details out of the vault until fixed. Never force-add ignored files. Keep private attachments under the same ignored tree. Review links, filenames and staged changes before syncing.

Read and follow `/home/ryan/.codex/RTK.md`.

## Study scheduling

For general study recommendations, time budgets and cross-project planning, use [[Study/AI Prompt - Study Orchestrator]]. For named projects and in-project continuation follow their own prompts directly.

## Technical notes and study guides

Before producing study notes, read the shared general and teaching prompts in `AI Prompt/`. Topic, course, and project prompts live in the directory they govern, named `AI Prompt - {topic or project}.md`. Always look in the target note's directory first, then walk through its parent directories up to the vault root to find applicable prompts. Read both the local project prompt and relevant parent topic or course prompts; the most specific prompt takes precedence when instructions conflict. Do not assume project prompts are stored centrally in `AI Prompt/`.

When writing, merging, or using notes to plan study, follow **Marking AI additions** in `AI Prompt/00 - General Study Guide Prompt.md`. The visible label `🤖` identifies supplementary material. Use the learner’s reports, rough notes, and study record to establish what they saw, read, or practiced.

When creating or moving a project prompt, keep it beside that project's notes and update links to its actual location. Keep only shared prompts in `AI Prompt/`; avoid duplicate prompt copies or redirect-only prompt files. If a directory has no local prompt, use applicable parent and shared prompts rather than inventing project-specific instructions.

**Linux Handbook (unified Linux notes):** `Linux/Linux Handbook/` merges every Linux concept the user has studied, from any source, into one beginner-to-advanced reference. Whenever you write or update a note that teaches Linux concepts (SDGL chapters, Nana Linux or DevOps lessons that teach Linux, Server Administration notes, book sections), also merge those concepts into the Handbook, following `Linux/Linux Handbook/AI Prompt - Linux Handbook.md`.

For rough technical notes from videos or courses, read and follow `AI Prompt/08 - Rough Technical Notes - Teaching Prompt.md`. This is the user’s saved instruction, added on 2026-10-01. For this workflow, its specific requirements take precedence over conflicting older prompt conventions (including using `> [!answer]-` for collapsed answers and adapting structure to the topic).

Teach in this order: understanding, real-world example, mechanics, technical details, advanced use. Silently correct mistakes, connect related concepts, explain calculations step by step, and explain command purpose, syntax, and examples. Include practical scenarios throughout, useful comparisons with prose, understanding-focused Q&A with collapsed answers, and safe hands-on exercises. End with Quick Reference, Things to Remember, Pro Tips, and Related Topics using Obsidian links. Return only finished Markdown when generating notes.

For Nana DevOps course notes, follow `DevOps/NaNa/AI Prompt - NANA DevOps.md` as the course-specific override. The user prefers the direct, example-led pattern of the Nexus Repository note and the useful diagrams of the Blob note, with shorter prose, fewer caveats, and compact exercises. Improve visual readability with meaningful emojis, whitespace, and indented supporting details under related bullets or numbered steps; keep prose concise and use valid Obsidian Markdown indentation. These preferences override conflicting verbosity or structural requirements in the older prompts.

Use generous vertical spacing in Nana notes: blank lines between paragraphs, separate list items, and steps, and around headings and visual blocks. Use `>` separator lines inside callouts and preserve correct list indentation.

Use Mermaid for charts and diagrams throughout the vault, including Nana DevOps and MQTT notes. Prefer flowcharts for architecture, hierarchies, and workflows; sequence diagrams for exchanges; and appropriate Mermaid diagram types for other charts. Use Obsidian-compatible syntax and preserve Markdown indentation inside lists and callouts. Keep commands, runnable code, literal output, data examples, and calculations in their original code formats.

For MQTT notes, follow `Brokers/MQTT/AI Prompt - mqtt.md`. For Go implementation examples, also read the relevant guidance in `Go/AI Prompt - Go.md`. Apply the same concise explanations, helpful diagrams, meaningful emojis, indentation, and generous spacing preferred for Nana notes. Read the relevant MQTT vault references, distinguish protocol and library versions, and keep Go code proportional to the lesson. The MQTT project prompt overrides conflicting requirements in older general and topic prompts.

## Vault organization

Group database notes under `DB/` (currently `Postgresql/`, `Mysql/`, and `MongoDB/`), search engine notes under `Search Engines/` (currently `Meilisearch/`), and broker or messaging notes under `Brokers/` (currently `MQTT/` and `Kafka/`). Place new projects in the appropriate category and keep their prompts in their own directories. MQTT notes belong under `Brokers/MQTT/`, including Go examples.

## Vault naming convention

Use spaces between words in note filenames and folder names. Keep ` - ` as a separator between lesson numbers and titles or other distinct title parts. Preserve technical names such as `go-cmp`, hidden configuration names, and `.OLD-` archive markers. When renaming files or folders, update affected Obsidian links, prompt paths, and saved application references.

## Software engineering knowledge map

When a session records new evidence of the learner’s software engineering skills or changes a learning goal, follow [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map]] for the map update. Apply this rule to new study directories as well.
