---
name: finish-task
description: "Check build, commit changes, rebase on staging, and create MR."
---

# Finish Task

No arguments required — derives context from current git branch and changes.

Git conventions defined in `.claude/rules/git.md`.

## Steps

### 1. Gather Context

```bash
BRANCH=$(git branch --show-current)
TICKET=$(echo "$BRANCH" | grep -oE '[A-Z]+-[0-9]+')
git status --short
git diff --stat
git diff --cached --stat
```

If no changes (staged or unstaged) — report "nothing to commit", STOP.

### 2. Build Check

```bash
go build ./...
```

Fails — report errors, STOP. Fix issues first.

### 3. Stage & Commit

Stage all changed files (excluding `.claude/` config changes):

```bash
# Stage feature files
git add -A
# If .claude/ changes exist and should not be in this commit:
git reset HEAD -- .claude/
```

Determine commit message from the diff:
- **Type** (`feat`/`fix`/`refactor`/`chore`/`test`/`perf`/`docs`) — from nature of changes
- **Scope** — from affected module/area
- **Subject** — brief description in English, imperative mood

```bash
git commit -m "[TICKET-ID] type(scope): subject"
```

Commit immediately, no push.

### 4. Rebase on Staging

```bash
git fetch origin
git rebase origin/staging
```

Conflicts — `git rebase --abort`, report to user, STOP.

### 5. Create MR

Invoke the `/create-mr` skill to push and create the merge request.

### 6. Output

```markdown
## Task Finished

- **Commit**: `[TICKET-ID] type(scope): subject`
- **Branch**: `TICKET-ID` (rebased on staging)
- **MR**: [MR URL]
- **Jira**: [TICKET-ID](https://iman-invest.atlassian.net/browse/TICKET-ID)
```

## Decision Logic

```
Changes exist?
├── No → STOP ("nothing to commit")
└── Yes → Continue

Build passes?
├── No → STOP (report errors)
└── Yes → Continue

Rebase clean?
├── No → Abort rebase, STOP (report conflicts)
└── Yes → Create MR
```

## Constraints

- Commit immediately without asking (user approved this behavior)
- Do NOT push manually — `/create-mr` handles push
- STOP if build fails or rebase has conflicts
- Commit format: `[TICKET-ID] type(scope): subject` (from `.claude/rules/git.md`)
- One commit per task (squash if multiple intermediate commits exist)