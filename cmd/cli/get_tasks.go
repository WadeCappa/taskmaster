package main

import (
	"fmt"
	"io"

	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

type GetTasksCmd struct {
	Status      uint32   `help:"Status: 0=OPEN 1=IN_PROGRESS 2=CLOSED." default:"0"`
	SortBy      string   `help:"Sort by: created-time, priority, cost, score." default:"created-time" name:"sort-by"`
	CategoryIDs []uint64 `help:"Only show tasks in any of these registered category IDs." name:"category-ids"`
}

var sortByValues = map[string]taskspb.SortBy{
	"created-time": taskspb.SortBy_SORT_BY_CREATED_TIME,
	"priority":     taskspb.SortBy_SORT_BY_PRIORITY,
	"cost":         taskspb.SortBy_SORT_BY_COST,
	"score":        taskspb.SortBy_SORT_BY_SCORE,
}

func (c *GetTasksCmd) Run(creds *Credentials) error {
	sortBy, ok := sortByValues[c.SortBy]
	if !ok {
		return fmt.Errorf("unknown sort-by %q, expected one of created-time, priority, cost, score", c.SortBy)
	}

	conn, err := connect(creds)
	if err != nil {
		return err
	}
	defer conn.Close()
	stream, err := taskspb.NewTasksClient(conn).GetTasks(authCtx(creds), &taskspb.GetTasksRequest{
		Status:      taskspb.Status(c.Status),
		SortBy:      sortBy,
		CategoryIds: c.CategoryIDs,
	})
	if err != nil {
		return err
	}
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		b, err := protojson.Marshal(resp)
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	}
}
