---
name: tech-design
description: "Create technical design document for feature implementation."
---

# Create Tech Design

## Input
- `jira_id`: Jira ticket ID (e.g., INV-123)
- `feature_name`: Short description in English
- `context`: Problem and motivation (user provides or Claude gathers from codebase)

## Output (structured)

```yaml
document:
  path: String
  jira_id: String
  title: String
sections:
  - name: String
    completed: boolean
status: success | draft | blocked
```

## Location

```
docs/tech_designs/{TICKET-ID}-{short-description}.md
```

## Steps

### 1. Gather Context
- Extract ticket ID from user input or branch name
- If Jira MCP (Atlassian) is available — fetch task details from `iman-invest.atlassian.net`
- If Jira MCP is unavailable — ask user to paste task description
- Explore existing codebase (`internal/entity/`, `internal/usecase/`, `internal/infrastructure/`, `internal/delivery/`) for related code
- Understand current architecture and patterns in use
- Clarify with user: scope, constraints, dependencies

### 2. Create Document
- Create directory `docs/tech_designs/` if it doesn't exist
- Create file at `docs/tech_designs/{TICKET-ID}-{description}.md`
- Fill all sections following the template below

### 3. Write Sections
1. **Context** — problem, motivation, current state, user impact
2. **Goals & Non-Goals** — what we achieve and what is out of scope
3. **Proposed Solution** — layer-by-layer architecture
4. **Alternatives Considered** — rejected approaches with reasons
5. **Risks & Considerations** — backward compat, performance, data migration
6. **Implementation Plan** — phased checklist with layer prefixes

### 4. Review
- Verify all architecture layers are covered
- Verify implementation plan order matches dependencies
- Verify entities/models/usecases follow project conventions from `.claude/rules/`
- Verify proto changes are accounted for

## Template

```markdown
# [{TICKET-ID}]: Feature Name

## Context

[Problem, motivation, current state, pain points, user/business impact]

## Goals & Non-Goals

### Goals
- [Goal 1: What we intend to achieve]
- [Goal 2: Specific measurable outcome]

### Non-Goals
- [What is explicitly out of scope]
- [Future work that is deferred]

## Proposed Solution

### Architecture Overview
[High-level description of the approach]

### Layer Changes

#### Entity Layer (`internal/entity/`)

**Entities:**
- `NewEntity` — represents {concept}, public fields, constructor `New*()` with validation
- Mapping: `*FromRepo()`, `*FromProto()`, `ToProto()`

**DTOs:**
- `CreateEntityDTO`, `UpdateEntityDTO` — public fields for inter-layer transfer

**Constants:**
- Status constants: `EntityStatusActive`, `EntityStatusDisabled`

#### Repo Model (`internal/infrastructure/repository/model/`)

**Models:**
- `EntityModel` — public fields with `db:` tags, 1-to-1 mapping with DB schema

#### Repository Interface (`internal/infrastructure/repository/`)

**Interfaces:**
- `EntityRepository` — embeds `postgres.RepoTx`, CRUD + domain-specific queries

#### Repository Impl (`internal/infrastructure/repository/postgresql/`)

**Implementations:**
- `entityRepo` — squirrel SQL builder, Dollar placeholders, `errx.Wrap()`, logger with layer/table context

#### Usecase (`internal/usecase/`)

**Interfaces + Implementations:**
- `Entity` interface — exported, business methods
- `entityService` struct — unexported, with `ctxTimeout`, `otlp.Start()` in every method

#### gRPC Delivery (`internal/delivery/grpc/services/`)

**Handlers:**
- Methods on `investmentgRPC` struct
- Proto ↔ entity conversion via entity methods
- `errpkg.GRPCError(err)` for error wrapping

#### Kafka Delivery (`internal/delivery/kafka/handler/`) (if needed)

**Consumers:**
- Event handler for async processing

#### Proto (`protos/`) (if needed)

**Messages & RPCs:**
- New/modified messages in `.proto` file
- New RPC methods in `InvestmentService`

### Cross-Cutting Concerns

#### Migration (`migrations/`)
- Table creation / schema changes
- Indexes for frequent queries

#### Config (`internal/pkg/config/`) (if needed)
- New environment variables

#### App Wiring (`internal/app/`)
- DI: repo → usecase → delivery handler registration

### Key Interfaces

```go
// Repository
type Entity interface {
    postgres.RepoTx
    Create(ctx context.Context, c *entity.Entity) error
    Get(ctx context.Context, params map[string]string) (*entity.Entity, error)
}

// Usecase
type Entity interface {
    Create(ctx context.Context, dto entity.CreateEntityDTO) error
    Get(ctx context.Context, params map[string]string) (*entity.Entity, error)
}
```

## Alternatives Considered

### Alternative A: Different Approach
**Description:** [Brief explanation]
**Pros:** [Benefits]
**Cons:** [Drawbacks]
**Why rejected:** [Reason]

## Risks & Considerations

### Backward Compatibility
- [Migration plan or N/A]

### Performance
- [Potential impact, indexes, query complexity]

### Data Migration
- [Existing data handling]

### External Dependencies
- [Other services affected via gRPC/Kafka]

## Implementation Plan

### Phase 1: Foundation (Migration + Entity + Repository)
1. [ ] **Migration**: Create migration `make migration-generate name=create_<table>`
2. [ ] **Entity**: Create entity with public fields, `New*()`, `*FromRepo()`, DTOs
3. [ ] **Repo Model**: Create model with `db:` tags
4. [ ] **Repository**: Create interface with `postgres.RepoTx`
5. [ ] **Repository**: Create PostgreSQL implementation (squirrel, errx, logger)

### Phase 2: Business Logic (Usecase)
6. [ ] **Usecase**: Create interface with business methods
7. [ ] **Usecase**: Create implementation with `ctxTimeout`, `otlp.Start()`

### Phase 3: Proto & Delivery (if proto needed)
8. [ ] **Proto**: Add messages and RPC to proto file in `IMAN/protos`
9. [ ] **Proto**: `make pull-proto && make proto-gen`
10. [ ] **Entity**: Add `*FromProto()` and `ToProto()` methods
11. [ ] **Delivery**: Add gRPC handler methods

### Phase 4: Integration & Wiring
12. [ ] **App**: Wire DI in `internal/app/app.go`
13. [ ] **Build**: Verify `go build ./...`
14. [ ] **Proto Commit**: Commit `genproto/` changes

### Phase 5: Testing (if applicable)
15. [ ] **Tests**: Unit tests for usecase
16. [ ] **Tests**: Integration tests for repository
```

## Layer Prefixes

Use these prefixes in implementation plan:

| Prefix | Layer |
|--------|-------|
| `**Migration**:` | Database schema changes (`migrations/`) |
| `**Entity**:` | Domain entities, DTOs, constants (`internal/entity/`) |
| `**Repo Model**:` | DB models with tags (`internal/infrastructure/repository/model/`) |
| `**Repository**:` | Interface + PostgreSQL impl |
| `**Usecase**:` | Business logic interface + implementation |
| `**Proto**:` | Proto files and code generation |
| `**Delivery**:` | gRPC / Kafka handlers |
| `**App**:` | DI wiring in `internal/app/` |
| `**Config**:` | Environment configuration |
| `**Build**:` | Compilation verification |
| `**Tests**:` | Test files |

## Conventions

- Entities use **public fields** (NOT private with getters — that's legacy)
- Proto converters are **methods on entity** (`ToProto()`, `*FromProto()`) — NOT in `converter/` package
- Repository implementations use `squirrel` with `Dollar` placeholder
- All errors wrapped with `errx.Wrap()`
- Every usecase method starts with `context.WithTimeout` + `otlp.Start`
- Logger decorated with `zap.String("layer", ...)` and `zap.String("table", ...)`
- File naming: `snake_case.go`
- Commit format: `TICKET-123: type(scope): subject`

## Forbidden Patterns
- Invented goals not discussed with user
- Full implementation code in the design (show interfaces only)
- Vague tasks: "Implement feature"
- Unlabeled tasks without layer prefix
- Wrong order (must match dependencies: migration → entity → repo → usecase → proto → delivery → app)
- Private entity fields with getters/setters (legacy pattern)
- Proto converters in `internal/converter/` package
- Ignoring migration needs

## Constraints
- Link to Jira ticket
- Cover all architecture layers affected
- Document rejected alternatives (at least 1)
- Order tasks by dependencies
- Review with user before implementation