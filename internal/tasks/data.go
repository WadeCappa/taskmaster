package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/WadeCappa/taskmaster/internal/auth"
	"github.com/WadeCappa/taskmaster/internal/model"
	"github.com/WadeCappa/taskmaster/internal/store"
	"github.com/WadeCappa/taskmaster/internal/types"
	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskData struct {
	pool *pgxpool.Pool
}

func NewTaskData(pool *pgxpool.Pool) *TaskData {
	return &TaskData{
		pool: pool,
	}
}

func (t *TaskData) AddTask(
	ctx context.Context,
	userId auth.UserId,
	parentId types.Option[model.TaskId],
	title string,
	description string,
	status model.Status,
	priority model.Priority,
	costMinutes uint32,
	deadline types.Option[time.Time],
	categoryIds []model.CategoryId,
) (newTaskId model.TaskId, err error) {
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		tx, err := c.Begin(ctx)
		if err != nil {
			return fmt.Errorf("beginning transaction: %w", err)
		}
		defer tx.Rollback(ctx)

		var dbParentId model.TaskId
		if val, exists := parentId.Unwrap(); exists {
			var parentExists bool
			if err := tx.QueryRow(
				ctx,
				`select exists(select 1 from tasks where user_id = $1 and task_id = $2)`,
				userId, val,
			).Scan(&parentExists); err != nil {
				return fmt.Errorf("checking parent task existence: %w", err)
			}
			if !parentExists {
				return fmt.Errorf("parent task not found")
			}
			dbParentId = val
		}
		var dbDeadline *time.Time
		if val, exists := deadline.Unwrap(); exists {
			dbDeadline = &val
		}

		if err := tx.QueryRow(
			ctx,
			`insert into tasks (user_id, parent_task_id, title, description, status, priority, cost_minutes, deadline)
			values ($1, $2, $3, $4, $5, $6, $7, $8)
			returning task_id`,
			userId, dbParentId, title, description, status, priority, costMinutes, dbDeadline,
		).Scan(&newTaskId); err != nil {
			return fmt.Errorf("query and scan for task insert: %w", err)
		}

		for _, categoryId := range categoryIds {
			if _, err := tx.Exec(
				ctx,
				`insert into task_categories (task_id, category_id) values ($1, $2)`,
				newTaskId, categoryId,
			); err != nil {
				return fmt.Errorf("linking category to task: %w", err)
			}
		}

		return tx.Commit(ctx)
	}); err != nil {
		return newTaskId, fmt.Errorf("putting task into postgres: %w", err)
	}
	return newTaskId, nil
}

func (t *TaskData) GetTasks(
	ctx context.Context,
	userId auth.UserId,
	status model.Status,
	categoryIds []model.CategoryId,
	sortBy taskspb.SortBy,
) ([]task, error) {
	var tasks []task
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		query := `select distinct t.task_id, t.parent_task_id, t.title, t.description, t.status,
			t.priority, t.cost_minutes, t.deadline, t.created_time
			from tasks t`
		args := []any{userId, status}
		if len(categoryIds) > 0 {
			query += ` join task_categories tc on tc.task_id = t.task_id and tc.category_id = ANY($3)`
			args = append(args, categoryIds)
		}
		query += ` where t.user_id = $1 and t.status = $2`

		rows, err := c.Query(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("querying db for tasks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			nextTask, err := scanTask(rows)
			if err != nil {
				return err
			}
			tasks = append(tasks, nextTask)
		}
		return rows.Err()
	}); err != nil {
		return nil, fmt.Errorf("looking for tasks: %w", err)
	}

	if err := t.attachCategories(ctx, tasks); err != nil {
		return nil, fmt.Errorf("attaching categories to tasks: %w", err)
	}

	return sortTasks(tasks, sortBy, time.Now()), nil
}

func (t *TaskData) LoadTask(
	ctx context.Context,
	userId auth.UserId,
	taskId model.TaskId,
) (task, error) {
	result, err := store.CallAndReturn(ctx, t.pool, func(c *pgxpool.Conn) (task, error) {
		row := c.QueryRow(
			ctx,
			`select task_id, parent_task_id, title, description, status, priority, cost_minutes, deadline, created_time
			from tasks
			where user_id = $1 and task_id = $2`,
			userId, taskId,
		)
		return scanTask(row)
	})
	if err != nil {
		return task{}, fmt.Errorf("reading task: %w", err)
	}

	tasks := []task{result}
	if err := t.attachCategories(ctx, tasks); err != nil {
		return task{}, fmt.Errorf("attaching categories to task: %w", err)
	}
	return tasks[0], nil
}

// scanTask scans a row returned by a query that selects task_id,
// parent_task_id, title, description, status, priority, cost_minutes,
// deadline, created_time, in that order. category_ids is left empty; use
// attachCategories to fill it in.
func scanTask(row pgx.Row) (task, error) {
	var taskId model.TaskId
	var parentId model.TaskId
	var title string
	var description string
	var status model.Status
	var priorityRaw int16
	var costMinutes int32
	var deadline *time.Time
	var createdTime time.Time
	if err := row.Scan(
		&taskId, &parentId, &title, &description, &status,
		&priorityRaw, &costMinutes, &deadline, &createdTime,
	); err != nil {
		return task{}, fmt.Errorf("scanning task: %w", err)
	}

	taskParentId := types.None[model.TaskId]()
	if parentId != 0 {
		taskParentId = types.Some(parentId)
	}
	deadlineOpt := types.None[time.Time]()
	if deadline != nil {
		deadlineOpt = types.Some(*deadline)
	}

	return newTask(
		taskId, taskParentId, title, description, status,
		model.Priority(priorityRaw), uint32(costMinutes), deadlineOpt, nil, createdTime,
	), nil
}

// attachCategories batch-loads category ids for the given tasks and fills
// in each task's categoryIds in place.
func (t *TaskData) attachCategories(ctx context.Context, tasks []task) error {
	if len(tasks) == 0 {
		return nil
	}
	taskIds := make([]model.TaskId, len(tasks))
	for idx, nextTask := range tasks {
		taskIds[idx] = nextTask.taskId
	}

	categoriesByTask := make(map[model.TaskId][]model.CategoryId)
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		rows, err := c.Query(
			ctx,
			`select task_id, category_id from task_categories where task_id = ANY($1)`,
			taskIds,
		)
		if err != nil {
			return fmt.Errorf("querying task categories: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var taskId model.TaskId
			var categoryId model.CategoryId
			if err := rows.Scan(&taskId, &categoryId); err != nil {
				return fmt.Errorf("scanning task category: %w", err)
			}
			categoriesByTask[taskId] = append(categoriesByTask[taskId], categoryId)
		}
		return rows.Err()
	}); err != nil {
		return err
	}

	for idx := range tasks {
		tasks[idx].categoryIds = categoriesByTask[tasks[idx].taskId]
	}
	return nil
}

func (t *TaskData) LoadAddendums(
	ctx context.Context,
	userId auth.UserId,
	taskId model.TaskId,
) ([]addendum, error) {
	var addendums []addendum
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		rows, err := c.Query(
			ctx,
			`select content, created_time from addendums where user_Id = $1 and task_id = $2`,
			userId, taskId,
		)
		if err != nil {
			return fmt.Errorf("querying for addendums on task: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var content string
			var createdTime time.Time
			if err := rows.Scan(&content, &createdTime); err != nil {
				return fmt.Errorf("scanning next row: %w", err)
			}
			addendums = append(addendums, newAddendum(content, createdTime))
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("loading addendums from psql: %w", err)
	}
	return addendums, nil
}

func (t *TaskData) LoadBlockers(
	ctx context.Context,
	userId auth.UserId,
	taskId model.TaskId,
) ([]model.TaskId, error) {
	var blockers []model.TaskId
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		rows, err := c.Query(
			ctx,
			`select blocked_by from task_blocked_by where task_id = $1`,
			taskId,
		)
		if err != nil {
			return fmt.Errorf("querying for blockers: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var blocker model.TaskId
			if err := rows.Scan(&blocker); err != nil {
				return fmt.Errorf("scanning next row: %w", err)
			}
			blockers = append(blockers, blocker)
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("loading all blockers: %w", err)
	}
	return blockers, nil
}

func (t *TaskData) SetStatus(
	ctx context.Context,
	userId auth.UserId,
	taskId model.TaskId,
	newStatus model.Status,
) error {
	if err := store.Call(ctx, t.pool, func(c *pgxpool.Conn) error {
		if _, err := c.Exec(
			ctx,
			`update tasks set status = $1 where task_id = $2 and user_id = $3`,
			newStatus, taskId, userId,
		); err != nil {
			return fmt.Errorf("setting status: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("accessing psql to set status: %w", err)
	}
	return nil
}

func (t *TaskData) TasksExist(
	ctx context.Context,
	userId auth.UserId,
	tasks ...model.TaskId,
) (bool, error) {
	exists, err := store.CallAndReturn(ctx, t.pool, func(c *pgxpool.Conn) (bool, error) {
		var totalRows int
		if err := c.QueryRow(
			ctx,
			`select count(*) from tasks where user_id = $1 and task_id = ANY($2)`,
			userId, tasks,
		).Scan(&totalRows); err != nil {
			return false, fmt.Errorf("checking task existence: %w", err)
		}
		return totalRows == len(tasks), nil
	})
	if err != nil {
		return false, fmt.Errorf("testing for existence: %w", err)
	}
	return exists, nil
}
