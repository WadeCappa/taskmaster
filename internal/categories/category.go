package categories

import (
	"github.com/WadeCappa/taskmaster/internal/model"
	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
)

type category struct {
	categoryId model.CategoryId
	name       string
}

func newCategory(categoryId model.CategoryId, name string) category {
	return category{
		categoryId: categoryId,
		name:       name,
	}
}

func ToWire(categories []category) []*taskspb.Category {
	result := make([]*taskspb.Category, len(categories))
	for idx, c := range categories {
		result[idx] = &taskspb.Category{
			CategoryId: uint64(c.categoryId),
			Name:       c.name,
		}
	}
	return result
}
