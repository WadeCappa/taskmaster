package main

import (
	"fmt"
	"time"

	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CreateTaskCmd struct {
	Title       string   `help:"Task title." required:""`
	Description string   `help:"Task description."`
	ParentID    uint64   `help:"Parent task ID (for sub-tasks)." name:"parent-task-id"`
	Status      uint32   `help:"Status: 0=OPEN 1=IN_PROGRESS 2=CLOSED." default:"0"`
	Priority    uint32   `help:"Priority 0-3; see README for what each value means." default:"2"`
	CostMinutes uint32   `help:"Estimated time to complete, in minutes." name:"cost-minutes" required:""`
	Deadline    *string  `help:"Deadline, RFC3339 (e.g. 2026-12-01T17:00:00Z)."`
	CategoryIDs []uint64 `help:"Registered category IDs for this task." name:"category-ids"`
}

func (c *CreateTaskCmd) Run(creds *Credentials) error {
	conn, err := connect(creds)
	if err != nil {
		return err
	}
	defer conn.Close()

	priority := c.Priority
	task := &taskspb.Task{
		Title:        c.Title,
		Description:  c.Description,
		ParentTaskId: c.ParentID,
		Status:       taskspb.Status(c.Status),
		Priority:     &priority,
		CostMinutes:  c.CostMinutes,
		CategoryIds:  c.CategoryIDs,
	}
	if c.Deadline != nil {
		deadline, err := time.Parse(time.RFC3339, *c.Deadline)
		if err != nil {
			return fmt.Errorf("parsing deadline: %w", err)
		}
		task.Deadline = timestamppb.New(deadline)
	}

	resp, err := taskspb.NewTasksClient(conn).CreateTask(authCtx(creds), &taskspb.CreateTaskRequest{
		Task: task,
	})
	if err != nil {
		return err
	}
	fmt.Println(resp.TaskId)
	return nil
}
