package main

import (
	"fmt"

	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
)

type CreateCategoryCmd struct {
	Name string `help:"Category name." required:""`
}

func (c *CreateCategoryCmd) Run(creds *Credentials) error {
	conn, err := connect(creds)
	if err != nil {
		return err
	}
	defer conn.Close()
	resp, err := taskspb.NewCategoriesClient(conn).CreateCategory(authCtx(creds), &taskspb.CreateCategoryRequest{
		Name: c.Name,
	})
	if err != nil {
		return err
	}
	fmt.Println(resp.CategoryId)
	return nil
}
