# taskmaster

## Priority scale

`Task.priority` is a plain integer in `[0, 3]`. The wire format and schema
intentionally do not name these values — the scale is:

| value | meaning |
|-------|---------|
| 0 | Do before *everything* else, including work and sleep |
| 1 | Do before sleep |
| 2 | Do whenever you have time (default) |
| 3 | Maybe do |

## Cost and deadline

`Task.cost_minutes` is a required estimate of how long the task will take,
in minutes (must be > 0). It's required because the score heuristic below
divides by it — an "unknown" cost can't be defaulted to something small
without making unestimated tasks look artificially urgent. `Task.deadline`
is an optional timestamp.

## Sorting

`GetTasks` accepts a `sort_by`:

- `SORT_BY_CREATED_TIME` (default) — oldest first.
- `SORT_BY_PRIORITY` — most urgent (priority 0) first.
- `SORT_BY_COST` — shortest estimated cost first.
- `SORT_BY_SCORE` — a single heuristic that squashes priority and cost (and
  deadline, if set) into one number, descending. A task's score is:
  `deadline_term + priority_term`, where:
  - `deadline_term = cost_minutes / max(minutes_until_deadline, 1)` (0 if no
    deadline is set)
  - `priority_term = urgency_weight / sqrt(total_urgency_weight) / cost_minutes`,
    where `urgency_weight = 3 - priority` (so priority 0 contributes the most
    weight) and `total_urgency_weight` is summed across the tasks being sorted

  You don't need to look at the score at all if you'd rather just sort by
  priority or cost independently.

## Categories

Categories are strongly typed: register one with `CreateCategory` before
using it. `CreateTask` and `GetTasks` reference categories by `category_id`;
there is no implicit/dynamic category creation, and names are unique per
user.
