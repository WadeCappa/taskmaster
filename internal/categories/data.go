package categories

import (
	"context"
	"fmt"

	"github.com/WadeCappa/taskmaster/internal/auth"
	"github.com/WadeCappa/taskmaster/internal/model"
	"github.com/WadeCappa/taskmaster/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryData struct {
	pool *pgxpool.Pool
}

func NewCategoryData(pool *pgxpool.Pool) *CategoryData {
	return &CategoryData{
		pool: pool,
	}
}

func (c *CategoryData) CreateCategory(
	ctx context.Context,
	userId auth.UserId,
	name string,
) (newCategoryId model.CategoryId, err error) {
	if err := store.Call(ctx, c.pool, func(conn *pgxpool.Conn) error {
		if err := conn.QueryRow(
			ctx,
			`insert into categories (user_id, name) values ($1, $2) returning category_id`,
			userId, name,
		).Scan(&newCategoryId); err != nil {
			return fmt.Errorf("query and scan for category insert: %w", err)
		}
		return nil
	}); err != nil {
		return newCategoryId, fmt.Errorf("putting category into postgres: %w", err)
	}
	return newCategoryId, nil
}

func (c *CategoryData) GetCategories(
	ctx context.Context,
	userId auth.UserId,
) ([]category, error) {
	var result []category
	if err := store.Call(ctx, c.pool, func(conn *pgxpool.Conn) error {
		rows, err := conn.Query(
			ctx,
			`select category_id, name from categories where user_id = $1`,
			userId,
		)
		if err != nil {
			return fmt.Errorf("querying db for categories: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var categoryId model.CategoryId
			var name string
			if err := rows.Scan(&categoryId, &name); err != nil {
				return fmt.Errorf("scanning category: %w", err)
			}
			result = append(result, newCategory(categoryId, name))
		}
		return rows.Err()
	}); err != nil {
		return nil, fmt.Errorf("looking for categories: %w", err)
	}
	return result, nil
}

func (c *CategoryData) CategoriesExist(
	ctx context.Context,
	userId auth.UserId,
	categoryIds ...model.CategoryId,
) (bool, error) {
	if len(categoryIds) == 0 {
		return true, nil
	}
	exists, err := store.CallAndReturn(ctx, c.pool, func(conn *pgxpool.Conn) (bool, error) {
		var totalRows int
		if err := conn.QueryRow(
			ctx,
			`select count(*) from categories where user_id = $1 and category_id = ANY($2)`,
			userId, categoryIds,
		).Scan(&totalRows); err != nil {
			return false, fmt.Errorf("checking category existence: %w", err)
		}
		return totalRows == len(categoryIds), nil
	})
	if err != nil {
		return false, fmt.Errorf("testing for existence: %w", err)
	}
	return exists, nil
}
