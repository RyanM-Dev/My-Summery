# Go Concurrency Handbook — Maintenance Prompt

Keep the concept-based reference in this folder and the book tracker and source notes under `Go/Concurrency in Go/`.

## Scope and sources

- Use the fixed curriculum in [[0. Go Concurrency Handbook]]. Keep the existing note numbers. Leave planned note titles as plain text in the index.

- Read the [[Go/Concurrency in Go/README|book tracker]], [[Go/Concurrency in Go/Go Concurrency Handbook Sprints|sprint backlog]] and relevant source notes before editing. Follow the parent [[Go/AI Prompt - Go|Go prompt]] and [[AI Prompt/00 - General Study Guide Prompt|shared prompt]] where they fit this reference.

- Use Cox-Buday for the problem and its design rationale. Check language and synchronization guarantees against the Go specification, memory model, release notes and package docs. Draw optional practice ideas from Anton Zhiyanov’s public chapters.

- Mark supplementary material and proposed practice with 🤖. Use the existing reading checkpoint and learner reports to establish studied pages. Use the learner’s reports or demonstrated work to establish practice. Record editor verification in the backlog. Apply the [[Software Engineering Knowledge Map/AI Prompt - Software Engineering Knowledge Map|knowledge map prompt]] when a session supplies new learner evidence or changes a learning goal.

## Numbered note layout

Open with the index link, part name, existing neighbors, the question the note answers and a collapsed contents block. Lead with a concrete situation and explain the mechanism through a small example and its failure mode. Use Mermaid for relationships and sequences. Keep Go code and command lines in their native fences.

Close with collapsed interview answers using `> [!answer]-`, hands-on practice, Quick Reference, Things to Remember, Pro Tips, Related Topics and References. For each reference give the page range or section and the relevant status. Label later sources with the material they add and the intended destination.

## Merge and verify

1. Pick one numbered home for each concept. Add a `📘 Merged into` link at the source and correct any advice or runnable example that conflicts with the updated contracts.

2. Update the index and previous/next links. In the sprint record, identify each source section, the decision and the check that supports it.

3. Keep runnable examples under `Examples/` and compile or test excerpts against the matching code. Record the Go toolchain and module directive, run `go vet ./...`, `go test ./...` and `go test -race ./...`, and isolate demonstrations intended to fail. Prefer explicit synchronization and virtual time for acceptance checks.

4. Verify source links, anchors, code fences and Mermaid diagrams. Check the reading checkpoint independently of the editorial checkboxes.
