---
name: start-task
description: "Create a branch from staging for an existing Jira task and transition to In Progress."
---

# Start Task

## Input
- `ticket_id`: Jira ticket ID (e.g., `AMANAT-123`)

If no ticket_id provided — try to extract from current branch name. If not possible — ask user.

## Steps

### 1. Validate Ticket

If Atlassian MCP available:
- Fetch task details from `iman-invest.atlassian.net`
- Display summary: title, status, description (brief)

If MCP unavailable:
- Ask user to confirm the ticket ID is correct

### 2. Create Branch

```bash
TICKET="AMANAT-XXX"
git fetch origin
git checkout -b "$TICKET" origin/staging
```

If branch already exists locally:
```bash
git checkout "$TICKET"
git rebase origin/staging
```

### 3. Transition Jira Status

If Atlassian MCP available — transition task to "In Progress".

### 4. Output

```markdown
## Task Started

- **Jira**: [AMANAT-XXX](https://iman-invest.atlassian.net/browse/AMANAT-XXX)
- **Branch**: `AMANAT-XXX`
- **Status**: In Progress

Ready to work.
```

## Constraints

- Always create branch from `origin/staging`
- Branch name = Jira ticket ID
- If branch exists — rebase, don't recreate
- Use Atlassian MCP for Jira operations (`iman-invest.atlassian.net`)