---
name: review-mr
description: "Code review a GitLab Merge Request with architecture and style checks."
---

# Review Merge Request

## Input
- `mr_id`: GitLab Merge Request ID (number, e.g., 42)

## Output (structured)

```yaml
mr_id: Integer
verdict: approve | request_changes | comment
critical_count: Integer
warning_count: Integer
suggestion_count: Integer
status: success | failed
```

## Prerequisites

- `glab` CLI installed and authenticated with `gitlab.iman.uz`

## Steps

### 1. Get MR Information

```bash
glab mr view $mr_id
glab mr diff $mr_id
```

Extract: title, description, source branch, target branch, author, changed files.

### 2. Read Changed Files

For each changed file:
- Read the full file (not just the diff) to understand context
- Determine which architecture layer the file belongs to (entity / usecase / repository / delivery / app / migration / proto)

### 3. Check Against Rules

Verify code against `.claude/rules/`:

**Architecture (`.claude/rules/architecture.md`)**:
- Dependency flow: entity → usecase → infrastructure → delivery → app
- No reverse dependencies (delivery must NOT be imported in usecase)
- Proto converters on entity level (NOT in `converter/` package)
- Entity with public fields (NOT private with getters for new code)
- `*FromRepo()`, `*FromProto()`, `ToProto()` on entity

**Code Style (`.claude/rules/code-style.md`)**:
- Naming: files `snake_case`, types `PascalCase`, packages `lowercase`
- Import grouping: stdlib → external → internal (separated by blank lines)
- Tracing: `context.WithTimeout` + `otlp.Start` in every usecase method
- Error handling: `errx.Wrap()` everywhere
- Logger with context: `zap.String("layer", ...)`, `zap.String("table", ...)`
- Squirrel with `Dollar` placeholder format

**Git (`.claude/rules/git.md`)**:
- Commit format: `TICKET-123: type(scope): subject`
- Branch naming: `type/TICKET-123-short-description`

### 4. Security & Correctness Checks

- **Nil pointer dereference**: nil checks before dereferencing pointers
- **Error swallowing**: all errors must be handled, not silently dropped
- **SQL injection**: only parameterized queries via squirrel
- **Missing rollback**: transactions must have `defer tx.Rollback(ctx)`
- **Race conditions**: concurrent access to shared state
- **Context propagation**: `ctx` passed through entire call chain
- **Hardcoded values**: magic numbers/strings extracted to constants
- **Float precision**: no direct float comparison for monetary values

### 5. Generate Review

Output the review in this format:

```markdown
# Code Review: MR !{mr_id}

## Verdict
[Approve / Request Changes / Comment]

**Summary**: [1-2 sentences about the essence of changes]

## Critical (blocking)
- **[file:line]**: [problem description]
  - Why: [explanation]
  - Fix: [proposed solution]

## Warning (should fix)
- **[file:line]**: [description]
  - Suggestion: [proposal]

## Suggestions (nice to have)
- **[file:line]**: [description]

## Positive
- [what was done well]
```

## Severity Definitions

| Severity | When to use |
|----------|-------------|
| Critical | Bugs, architecture violations, security issues, data loss risk |
| Warning | Patterns that may lead to problems, missing error handling, performance concerns |
| Suggestion | Readability improvements, minor refactors, naming improvements |

## Constraints

- Use `glab` CLI (NOT `gh` — this is GitLab at `gitlab.iman.uz`)
- Be constructive — propose solutions, not just criticism
- Focus on real problems, not stylistic nitpicks (if code-style is followed)
- Critical — only for bugs, architecture violations, security issues
- Always read full file context, not just the diff
- Reference specific file paths and line numbers