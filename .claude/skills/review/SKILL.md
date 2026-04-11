---
name: review
description: Review code using all five specialized subagents in parallel — code quality, security, performance, test coverage, and documentation accuracy. Supports three modes: diff review (changes vs a ref), full codebase review, or a specific path.
---

Review code using the five specialized subagents defined in this repository. Each agent examines a different quality dimension and all five run in parallel.

## How to invoke

- `/review` — review uncommitted changes (staged + unstaged) relative to HEAD
- `/review main` — review all commits on the current branch not yet in `main`
- `/review <sha>` — review changes since a specific commit
- `/review --codebase` — review the entire current codebase
- `/review --codebase <path>` — review a specific file or directory

## Step 1 — Determine mode and collect scope

**Diff mode** (no `--codebase` flag):

Run the appropriate git command:
- No argument: `git diff HEAD` — if empty, fall back to `git diff --cached`
- Ref argument: `git diff <ref>...HEAD`

If no changes are found, tell the user and stop.

Collect: list of changed file paths + full unified diff text.

**Codebase mode** (`--codebase` flag present):

- No path argument: use the current working directory as the root
- Path argument: use the given file or directory

Collect: the file tree under that path (use `find <path> -type f` or Glob), excluding
`.git/`, `vendor/`, `node_modules/`, and binary files. Do not read file contents here —
the agents will read what they need directly from the filesystem.

## Step 2 — Launch all five agents in parallel

Send a **single message** containing five Agent tool calls. All five must start simultaneously.

Use `subagent_type: "general-purpose"` for all five agents. Each agent must be given the full specialist system prompt from the corresponding file in `.claude/agents/` — read each agent file before launching so you can embed its instructions verbatim in the prompt preamble.

### Prompt shape for diff mode

```
Review the following changes for [dimension]. Focus only on the files listed.

Changed files:
- internal/github/client.go
- internal/review/matcher.go

Diff:
<paste full diff here>

Return findings as a structured list ordered by severity.
```

### Prompt shape for codebase mode

```
Review the codebase at <root path> for [dimension].

Files in scope:
- internal/github/client.go
- internal/github/types.go
- internal/review/matcher.go
- ...

Read the files you need directly from the filesystem. Focus your review on
the listed files. Return findings as a structured list ordered by severity.
```

## Step 3 — Synthesize and present results

Once all five agents have returned, merge their outputs into one report:

```
## Code Review — <diff summary | "full codebase" | path>

### Summary
One paragraph overall assessment.

### Critical Issues  ⛔
Must-fix issues. Deduplicated across agents — note which dimension raised each.

### Important Issues  ⚠️
Ordered by impact, grouped by dimension:
- **Quality**: …
- **Security**: …
- **Performance**: …
- **Tests**: …
- **Docs**: …

### Minor / Informational  ℹ️
Brief bullet list.

### Positives  ✅
Good practices observed.
```

Deduplication rule: if two agents flag the same file/line/root cause, merge into one
entry and note both dimensions (e.g. "Quality + Security").

Omit any dimension section that produced no findings.
