package task

import (
	"errors"
)

type TaskCreateRequest struct {
	Title       string
	Description string
}

type TaskCompleteRequest struct {
	Complete bool
}

func (t *TaskCreateRequest) Validate() error {
	if t.Title == "" {
		return errors.New("Title is empty")
	}
	if t.Description == "" {
		return errors.New("Description is empty")
	}
	return nil
}
