---
name: create-mr
description: "Create a GitLab merge request with auto-generated description."
---

# Create Merge Request

Git conventions defined in `.claude/rules/git.md`.

## Steps

### 1. Check Working Tree

Run `git status --short`.
- Changes only in `.claude/` → `git stash push -m "claude-config" -- .claude/` (restore at the end)
- Changes in feature files → ask user to commit first
- Clean → continue

### 2. Gather Context

```bash
BRANCH=$(git branch --show-current)
TICKET=$(echo "$BRANCH" | grep -oE '[A-Z]+-[0-9]+')
git log origin/staging..HEAD --oneline
git diff origin/staging...HEAD --stat
```

### 3. Rebase

```bash
git fetch origin
git rebase origin/staging
```

Conflicts → `git rebase --abort`, report to user, STOP.

### 4. Build Check

```bash
go build ./...
```

Fails → report errors, STOP.

### 5. Title & Description

**Title:** `[TICKET-123] type(scope): subject` (format from rules/git.md)
- Type (`feat`/`fix`/`refactor`/`chore`) — determine from diff. If unclear — ask.
- Scope — from changed area

**Description template:**
```markdown
## Summary
- What changed and why

## Changes
- Key changes by layer

## Affected Layers
- [ ] Entity / Usecase / Repository / Delivery / Migration / Proto / Kafka

## Testing
- [ ] `go build ./...` passes
- [ ] [specific steps]

## Jira
[TICKET-123](https://iman-invest.atlassian.net/browse/TICKET-123)
```

### 6. Push & Create MR

```bash
git push -u origin "$(git branch --show-current)" --force-with-lease

glab mr create \
  --title "$TITLE" \
  --description "$DESCRIPTION" \
  --target-branch staging \
  --remove-source-branch
```

Add `--reviewer "user1,user2"` if reviewers specified.

### 7. Post-actions

- Restore stash if created in step 1
- If Atlassian MCP available — transition Jira task to "Code Review"
- Output: MR URL and Jira link

## Constraints

- `glab` CLI only (NOT `gh` — GitLab at `gitlab.iman.uz`)
- STOP if build fails or rebase has conflicts
- Always `--force-with-lease` and `--remove-source-branch`