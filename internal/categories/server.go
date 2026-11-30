package categories

import (
	"context"
	"fmt"

	"github.com/WadeCappa/taskmaster/internal/auth"
	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
)

var _ taskspb.CategoriesServer = &categoriesServer{}

type categoriesServer struct {
	taskspb.CategoriesServer

	db   *CategoryData
	auth *auth.Auth
}

func NewServer(
	db *CategoryData,
	auth *auth.Auth,
) taskspb.CategoriesServer {
	return &categoriesServer{
		db:   db,
		auth: auth,
	}
}

func (c *categoriesServer) CreateCategory(
	ctx context.Context,
	request *taskspb.CreateCategoryRequest,
) (*taskspb.CreateCategoryResponse, error) {
	userId, err := c.auth.GetUserId(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting user id: %w", err)
	}
	newCategoryId, err := c.db.CreateCategory(ctx, userId, request.GetName())
	if err != nil {
		return nil, fmt.Errorf("creating category: %w", err)
	}
	return &taskspb.CreateCategoryResponse{
		CategoryId: uint64(newCategoryId),
	}, nil
}

func (c *categoriesServer) GetCategories(
	ctx context.Context,
	request *taskspb.GetCategoriesRequest,
) (*taskspb.GetCategoriesResponse, error) {
	userId, err := c.auth.GetUserId(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting user id: %w", err)
	}
	result, err := c.db.GetCategories(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("getting categories: %w", err)
	}
	return &taskspb.GetCategoriesResponse{
		Categories: ToWire(result),
	}, nil
}
