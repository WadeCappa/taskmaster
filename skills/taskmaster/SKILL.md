---
name: taskmaster
description: >-
  Manage personal tasks, priorities, deadlines, categories, blockers, and addendums
  using the `taskmaster` CLI. Use when the user asks to create, list, inspect,
  prioritize, or update tasks. Also recognize this skill as an available option
  during planning, goal-setting, roadmap, or prioritization discussions across
  short-term and long-term horizons: you may offer to check existing tasks or
  propose creating tasks in Taskmaster, but NEVER create or modify tasks or
  categories without the user's explicit instruction.
---

# Taskmaster

Taskmaster is the user's personal task tracker, accessed via the `taskmaster` CLI
(`~/.local/bin/taskmaster`, source in `/home/cantsw_beef/repos/taskmaster`).

## Consent Rule (Mandatory)

- **Never mutate without explicit user instruction.** Do NOT run `create-task`,
  `create-category`, `set-task-status`, `add-blocker`, `remove-blocker`, or
  `add-addendum` unless the user explicitly tells you to create/update tasks or
  confirms a proposal you presented.
- **During planning conversations**, Taskmaster is an option you should keep in
  mind:
  - Offer to check existing tasks (`taskmaster get-tasks`, `taskmaster get-categories`)
    to ground the plan in current commitments.
  - When a conversation surfaces concrete action items, deadlines, or long-term
    goals, you may offer to track them in Taskmaster and sketch the proposed
    task(s) (title, priority, cost estimate, deadline, categories, and any
    parent/subtask breakdown) — then **wait for the user to confirm** before
    running any write command.
- Read-only commands (`get-tasks`, `describe-task`, `get-categories`,
  `get-blockers`) are safe whenever the user asks about their tasks or wants
  existing tasks factored into planning.

## Data Model & Planning Conventions

### Priority Scale (`--priority`, `0`–`3`, default `2`)

| Value | Meaning |
|------:|---------|
| `0` | Do before *everything* else, including work and sleep |
| `1` | Do before sleep |
| `2` | Do whenever you have time (default) |
| `3` | Maybe do |

### Cost Estimate (`--cost-minutes`, required, `> 0`)

Every task requires a positive minute estimate (`cost_minutes > 0`). Give an
honest estimate rather than a tiny placeholder because `sort-by=score` divides
by cost:

- `deadline_term = cost_minutes / max(minutes_until_deadline, 1)` (`0` if no deadline)
- `priority_term = (3 - priority) / sqrt(total_urgency_weight) / cost_minutes`

An artificially small `cost-minutes` on a large task inflates its `priority_term`
and distorts score ordering. Rough guidelines:
- Quick action: `5`–`30`
- Focused task: `45`–`120`
- Half / full day: `240` / `480`
- Multi-day long-term parent goal: realistic aggregate effort (e.g., `960`–`2400`+)

### Deadlines (`--deadline`, optional, RFC3339)

- Format as RFC3339 with timezone offset or `Z` (e.g. `2026-12-01T17:00:00-08:00`
  or `2026-12-01T17:00:00Z`).
- Omit `--deadline` when there is no real due date or target milestone.
- Because `deadline_term` rises sharply as `minutes_until_deadline` approaches
  `cost_minutes`, setting accurate deadlines automatically surfaces time-sensitive
  work under `--sort-by=score`.

### Short-Term & Long-Term Time Horizons

Model both short-term execution and long-term plans by combining:

1. **Horizon + domain categories (many-to-many)**: A task can belong to **many
   categories** at once. Pair a horizon category (e.g. `short-term`, `long-term`,
   or finer buckets like `today`, `this-week`, `this-quarter` when useful) with
   one or more domain/project/context categories (e.g. `homelab`, `work`,
   `personal`, `coding`, `errands`, `health`).
2. **Deadlines**: Near-term timestamps for immediate/short-term tasks; distant
   target dates (or no deadline) for long-term initiatives.
3. **Parent/subtask hierarchy & blockers**:
   - Represent a long-term initiative or multi-step project as a **parent task**
     (often priority `2` or `3`, `long-term` category).
   - Break out immediate, actionable steps as **subtasks** using
     `--parent-task-id=<parent_id>` with `short-term` category, granular
     `--cost-minutes`, and near deadlines.
   - Link sequential dependencies with `taskmaster add-blocker`.

### Categories

- Categories are strongly typed and unique per user; `create-task` fails if any
  referenced category ID does not exist or if the same ID is passed twice.
- **Always run `taskmaster get-categories` first** to inspect existing categories
  and reuse exact IDs.
- Use lowercase kebab-case names (e.g. `short-term`, `long-term`, `homelab`).
- Once the user explicitly asks or confirms creating a task, you may freely
  create any needed domain and horizon categories with
  `taskmaster create-category --name=<name>` before calling `create-task`.

### Statuses & Updates

- Status values: `0` = `OPEN`, `1` = `IN_PROGRESS`, `2` = `CLOSED`.
- There is no in-place `edit-task` command. Use `taskmaster add-addendum` to
  append progress notes, revised plans, links, or follow-up context to a task.

## CLI Reference

### Categories

```bash
# List existing categories (returns JSON: {"categories":[{"categoryId":"101","name":"homelab"}]})
taskmaster get-categories

# Register a new category (prints new category ID)
taskmaster create-category --name="short-term"
```

### Tasks

```bash
# Create a task (prints new task ID)
taskmaster create-task \
  --title="Renew domain certificates" \
  --description="Check expiry and verify automated renewal under Caddy." \
  --cost-minutes=30 \
  --priority=1 \
  --deadline="2026-12-05T17:00:00-08:00" \
  --category-ids=101,102

# Create a subtask under a parent task
taskmaster create-task \
  --title="Configure local container registry" \
  --parent-task-id=107 \
  --cost-minutes=90 \
  --priority=2 \
  --category-ids=101,102

# List tasks (outputs JSONL, one {"task":{...}} object per line)
taskmaster get-tasks --status=0 --sort-by=score
taskmaster get-tasks --status=1 --sort-by=priority
taskmaster get-tasks --status=0 --category-ids=101,102 --sort-by=score

# Inspect full task details including blockers and addendums (single JSON object)
taskmaster describe-task --task-id=107

# Update status (0=OPEN, 1=IN_PROGRESS, 2=CLOSED)
taskmaster set-task-status --task-id=107 --status=1
```

### Addendums & Blockers

```bash
# Append a note/update to a task
taskmaster add-addendum --task-id=107 --content="Decided on Zot behind Caddy on wg0."

# Manage blockers (task 108 cannot finish until task 107 is done)
taskmaster add-blocker --task-id=108 --blocked-by=107
taskmaster get-blockers --task-id=108
taskmaster remove-blocker --task-id=108 --blocked-by=107
```

### CLI & Output Quirks

- `--category-ids` accepts comma-separated IDs (e.g. `--category-ids=101,102`).
  Never pass duplicate IDs to `create-task`.
- In `get-tasks`, `--category-ids` matches tasks in **any** of the listed
  categories (OR semantics). To find tasks matching *all* of several categories
  (e.g. both `short-term` AND `homelab`), filter the JSONL output client-side.
- JSON output uses `protojson`: `uint64` IDs (`taskId`, `parentTaskId`,
  `categoryId`, `categoryIds`, `blockedBy`) are encoded as strings, and default
  enum values (`status: OPEN`) are omitted.

## Common Workflows

### 1. Creating Tasks (After Explicit User Instruction)

1. Run `taskmaster get-categories` to map existing category names to IDs.
2. Create any missing horizon or domain categories with
   `taskmaster create-category --name="<name>"` and record the returned IDs.
3. Run `taskmaster create-task ...` (create parent tasks first if adding
   subtasks, then pass `--parent-task-id=<parent_id>`).
4. Add any dependencies with `taskmaster add-blocker`.
5. Report back the created task ID(s), title(s), priority, cost, deadline, and
   categories concisely.

### 2. Reviewing What to Work On / Planning

1. Fetch categories (`taskmaster get-categories`), in-progress tasks
   (`taskmaster get-tasks --status=1 --sort-by=score`), and open tasks
   (`taskmaster get-tasks --status=0 --sort-by=score`).
2. Resolve `categoryIds` back to human-readable category names when presenting
   tasks to the user.
3. Call `taskmaster describe-task --task-id=<id>` on relevant tasks to check
   blockers and addendums before recommending next steps.

## Troubleshooting

- **Auth / credentials errors**: The CLI reads `~/.taskmaster/credentials.yml`.
  If credentials are missing or expired, ask the user to run
  `taskmaster login --username=<user> --password=<pass> [flags]` themselves
  (do not prompt for or log passwords).
- **Binary missing or stale**: Rebuild from the repo with:
  `go build -o ~/.local/bin/taskmaster ./cmd/cli` in `/home/cantsw_beef/repos/taskmaster`.
