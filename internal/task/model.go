package task

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func NewTask(title string, text string) *Task {
	return &Task{
		Title:       title,
		Description: text,
		Completed:   false,
		CompletedAt: nil,
	}
}

func (t *Task) Complete() {
	completeTime := time.Now()
	t.Completed = true
	t.CompletedAt = &completeTime
}
func (t *Task) Uncomplete() {
	t.Completed = false
	t.CompletedAt = nil
}
