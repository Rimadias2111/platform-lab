---
name: groom
description: "Groom a task: discuss scope, create Jira issue, create branch from staging."
---

# Groom Task

## Input
- `input`: Free-text task description OR Jira ticket ID (e.g., `AMANAT-123`)

## Steps

### 1. Understand the Task

**If input is a Jira ticket ID (`XXX-123`)**:
- Use Atlassian MCP to fetch task details from `iman-invest.atlassian.net`
- If MCP unavailable — ask user to paste the description
- Summarize the task and confirm understanding

**If free-text description**:
- Analyze the description
- Identify affected layers (entity / usecase / repository / delivery / migration / proto / kafka / cron)
- Ask clarifying questions if scope is ambiguous

### 2. Scope Discussion

Present a summary to the user:

```markdown
## Task Summary

**What**: [Brief description of the change]
**Why**: [Business motivation]

### Affected Layers
- [ ] Entity (`internal/entity/`)
- [ ] Repository (`internal/infrastructure/repository/`)
- [ ] Usecase (`internal/usecase/`)
- [ ] gRPC Delivery (`internal/delivery/grpc/`)
- [ ] Kafka Delivery (`internal/delivery/kafka/`)
- [ ] Migration (`migrations/`)
- [ ] Proto (`protos/`)
- [ ] Config (`internal/pkg/config/`)
- [ ] Cron (`cmd/`)

### Key Decisions
- [Decision 1: approach choice]
- [Decision 2: edge case handling]

### Risks
- [Risk 1]
```

Ask user to confirm or adjust scope.

For complex features — suggest running `/tech-design` first.

### 3. Jira Task Creation

**If task already exists in Jira** — skip to step 4.

**If no Jira task** — propose creating one:

```markdown
**Proposed Jira Task:**
- **Project**: AMANAT
- **Type**: Task / Bug / Story (determine from context)
- **Summary**: [Short title in English]
- **Description**: [Detailed description]
- **Story**: [Parent story if known, otherwise ask user]
```

**STOP and wait for user approval before creating.**

After approval — use Atlassian MCP `createJiraIssue` to create the task.
If story/epic is unclear — ask user which story to link to.

### 4. Create Branch

```bash
TICKET="AMANAT-XXX"  # from Jira task
git fetch origin
git checkout -b "$TICKET" origin/staging
```

### 5. Transition Jira Status

If Atlassian MCP available — transition task to "In Progress".

### 6. Summary

Output:
```markdown
## Ready to Work

- **Jira**: [AMANAT-XXX](https://iman-invest.atlassian.net/browse/AMANAT-XXX)
- **Branch**: `AMANAT-XXX`
- **Scope**: [Brief scope summary]

Next: implement the task, then run `/finish-task` when done.
```

After summary — if user says "implement" / "go" / "start" — proceed with implementation in the same conversation.

## Decision Logic

```
Has Jira ticket?
├── Yes → Fetch details, confirm scope
└── No → Discuss scope → Propose Jira task → Wait for approval → Create

Complex feature?
├── Yes → Suggest /tech-design first
└── No → Continue

User approves?
├── Yes → Create branch, start
└── No → Adjust scope, repeat
```

## Constraints

- NEVER create Jira task without explicit user approval
- NEVER start implementation without scope confirmation
- Always create branch from `origin/staging`
- Branch name = Jira ticket ID (e.g., `AMANAT-123`)
- Use Atlassian MCP for Jira operations (`iman-invest.atlassian.net`)
- If MCP unavailable — ask user to create task manually and provide ticket ID