package main

import (
	"fmt"

	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

type GetCategoriesCmd struct{}

func (c *GetCategoriesCmd) Run(creds *Credentials) error {
	conn, err := connect(creds)
	if err != nil {
		return err
	}
	defer conn.Close()
	resp, err := taskspb.NewCategoriesClient(conn).GetCategories(authCtx(creds), &taskspb.GetCategoriesRequest{})
	if err != nil {
		return err
	}
	b, err := protojson.Marshal(resp)
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
