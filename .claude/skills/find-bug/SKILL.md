---
name: find-bug
description: "Investigate and analyze a bug from Jira ticket or description."
---

# Find Bug

## Input
- `input`: Jira ticket ID (e.g., `INV-123`) OR free-text bug description

## Output (structured)

```yaml
ticket_id: String | null
root_cause_found: boolean
root_cause_file: String | null
root_cause_line: Integer | null
severity: critical | high | medium | low
fix_complexity: simple | moderate | complex
status: found | investigating | not_found
```

## Steps

### 1. Gather Bug Information

**If input matches Jira ticket format (`XXX-123`)**:
- Use Atlassian MCP to fetch task from `iman-invest.atlassian.net`
- Extract: description, reproduction steps, expected/actual behavior, priority
- If MCP unavailable — ask user to paste the description

**If free-text description** — use as-is.

### 2. Analyze Symptoms

Determine:
- Which flow is affected (gRPC method / Kafka consumer / cron job)
- What data/state triggers the bug
- Probable layer of the problem (delivery / usecase / repository / entity)
- Error messages or symptoms reported

### 3. Formulate Hypotheses

Based on symptoms, formulate 2-3 hypotheses:
1. Hypothesis 1: [description, probable file/area]
2. Hypothesis 2: [description, probable file/area]
3. Hypothesis 3: [description, probable file/area]

### 4. Trace the Flow

Follow the flow from entry point to DB:

**Delivery** (`internal/delivery/grpc/services/` or `internal/delivery/kafka/handler/`):
- How the request is handled
- Is proto ↔ entity conversion correct
- Are all fields propagated

**Usecase** (`internal/usecase/`):
- Is business logic correct
- Are edge cases handled
- Are transactions used correctly (begin/rollback/commit)
- Is context timeout sufficient

**Repository** (`internal/infrastructure/repository/postgresql/`):
- Are SQL queries correct
- Is params filtering working properly
- Is model → entity mapping complete (no lost data)
- NULL handling

**Entity** (`internal/entity/`):
- Is constructor validation correct
- Are domain methods correct
- Is FromRepo/FromProto mapping complete

### 5. Check Common Bug Patterns

Search for typical bug sources:

| Pattern | What to check |
|---------|---------------|
| Nil pointer | nil check before `.Get*()` calls, before dereferencing pointers |
| Error swallowing | errors silently dropped, `_ = someFunc()` |
| Race conditions | concurrent access to shared state without mutex |
| Timezone issues | `time.Now()` vs UTC, timezone-dependent comparisons |
| Float precision | direct float64 comparison for monetary values |
| Missing rollback | transaction without `defer tx.Rollback(ctx)` |
| Invalid status transition | state machine violations |
| Missing context | `ctx` not propagated through call chain |
| Kafka reprocessing | message processed multiple times |
| Squirrel builder reuse | builder mutated between queries |
| Missing index | slow query due to sequential scan |
| Off-by-one | limit/offset errors, pagination issues |

### 6. Generate Report

```markdown
# Bug Analysis: {input}

## Symptoms
[Observed behavior description]

## Root Cause
**File**: `internal/.../{file}.go:{line}`
**Problem**: [Clear description of the root cause]

## Affected Paths
- [gRPC method / Kafka consumer / Cron job]
- [Affected flows and users]

## Analysis

### Hypotheses (verified)
1. ~~[Hypothesis 1]~~ — rejected: [reason]
2. **[Hypothesis 2]** — confirmed
3. ~~[Hypothesis 3]~~ — rejected: [reason]

### Details
[Detailed explanation with references to specific code lines]

## Proposed Fix

### Files to Change
| File | Change |
|------|--------|
| `internal/.../file.go` | [description] |

### Code Fix
```go
// Before (file.go:42)
[current code]

// After
[fixed code]
```

## Regression Risks
- [What else could break from this fix]
- [Recommended tests to add/run]

## Prevention
- [How to prevent similar bugs in the future]
```

## Decision Logic

```
Is it a Jira ticket ID?
├── Yes → Fetch from Jira MCP
│   ├── MCP available → Extract details
│   └── MCP unavailable → Ask user for description
└── No → Use as free-text description

Root cause found?
├── Yes → Provide fix proposal
└── No → Report investigation status, suggest next steps (logs, debug, reproduce)
```

## Constraints

- Always start by reading code — not by guessing
- Verify each hypothesis — do NOT stop at the first "similar" problem
- Reference specific files and line numbers
- If root cause not found — honestly say so and propose next steps (check logs, debug, reproduce locally)
- Do NOT modify code — only analyze and propose fixes
- Check related code paths for the same bug pattern