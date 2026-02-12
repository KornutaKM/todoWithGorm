package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type TaskDTO struct {
	Title       string
	Description string
}

type CompleteTaskDTO struct {
	Complete bool
}

func (t *TaskDTO) Validate() error {
	if t.Title == "" {
		return errors.New("Title is empty")
	}
	if t.Description == "" {
		return errors.New("Description is empty")
	}
	return nil
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (e *ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "   ")
	if err != nil {
		return fmt.Sprintf("ErrorDTO{Message: %q, Time: %v}", e.Message, e.Time)
	}
	return string(b)
}
