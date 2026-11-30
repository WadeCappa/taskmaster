package addendums

import (
	"context"
	"fmt"

	"github.com/WadeCappa/taskmaster/internal/auth"
	"github.com/WadeCappa/taskmaster/internal/model"
	"github.com/WadeCappa/taskmaster/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AddendumData struct {
	pool *pgxpool.Pool
}

func NewAddendumData(pool *pgxpool.Pool) *AddendumData {
	return &AddendumData{
		pool: pool,
	}
}

func (a *AddendumData) AddAddendum(
	ctx context.Context,
	userId auth.UserId,
	taskId model.TaskId,
	content string,
) error {
	if err := store.Call(ctx, a.pool, func(c *pgxpool.Conn) error {
		if _, err := c.Exec(
			ctx,
			"insert into addendums (user_id, task_id, content) values ($1, $2, $3)",
			userId, taskId, content,
		); err != nil {
			return fmt.Errorf("query and scan for addendum insert: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("putting addendum into postgres: %w", err)
	}
	return nil
}
