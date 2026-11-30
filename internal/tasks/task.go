package tasks

import (
	"time"

	"github.com/WadeCappa/taskmaster/internal/model"
	"github.com/WadeCappa/taskmaster/internal/types"
	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type task struct {
	taskId      model.TaskId
	parentId    types.Option[model.TaskId]
	title       string
	description string
	status      model.Status
	priority    model.Priority
	costMinutes uint32
	deadline    types.Option[time.Time]
	categoryIds []model.CategoryId
	createdTime time.Time
}

func newTask(
	taskId model.TaskId,
	parentId types.Option[model.TaskId],
	title string,
	description string,
	status model.Status,
	priority model.Priority,
	costMinutes uint32,
	deadline types.Option[time.Time],
	categoryIds []model.CategoryId,
	createdTime time.Time,
) task {
	return task{
		taskId:      taskId,
		parentId:    parentId,
		title:       title,
		description: description,
		status:      status,
		priority:    priority,
		costMinutes: costMinutes,
		deadline:    deadline,
		categoryIds: categoryIds,
		createdTime: createdTime,
	}
}

func (t task) ToWire() *taskspb.Task {
	parentId, _ := t.parentId.Unwrap()

	wireCategoryIds := make([]uint64, len(t.categoryIds))
	for idx, categoryId := range t.categoryIds {
		wireCategoryIds[idx] = uint64(categoryId)
	}

	priority := uint32(t.priority)
	wire := &taskspb.Task{
		TaskId:       uint64(t.taskId),
		Title:        t.title,
		Description:  t.description,
		ParentTaskId: uint64(parentId),
		Status:       taskspb.Status(t.status),
		CreatedTime:  timestamppb.New(t.createdTime),
		Priority:     &priority,
		CostMinutes:  t.costMinutes,
		CategoryIds:  wireCategoryIds,
	}
	if deadline, exists := t.deadline.Unwrap(); exists {
		wire.Deadline = timestamppb.New(deadline)
	}
	return wire
}
