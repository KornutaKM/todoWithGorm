package storage

import (
	"sync"
	"todoV2/pkg/customErr"
	"todoV2/internal/task"
)

type List struct {
	tasks map[string]task.Task
	mux   sync.RWMutex
}

func NewList() *List {
	return &List{
		tasks: make(map[string]task.Task),
	}
}

func (l *List) AddTask(task task.Task) error {
	l.mux.Lock()
	defer l.mux.Unlock()

	_, ok := l.tasks[task.Title]
	if ok {
		return customerr.ErrTaskAlreadyExists
	}

	l.tasks[task.Title] = task

	return nil
}

func (l *List) GetTask(title string) (task.Task, error) {
	l.mux.RLock()
	defer l.mux.RUnlock()

	findedTask, ok := l.tasks[title]
	if !ok {
		return task.Task{}, customerr.ErrTaskNotFound
	}
	return findedTask, nil
}

func (l *List) ListTasks() map[string]task.Task {
	l.mux.RLock()
	defer l.mux.RUnlock()

	listTasks := make(map[string]task.Task, len(l.tasks))

	for k, v := range l.tasks {
		listTasks[k] = v
	}
	return listTasks
}
func (l *List) ListUncompletedTasks() map[string]task.Task {
	l.mux.RLock()
	defer l.mux.RUnlock()

	uncompletedTasks := make(map[string]task.Task)

	for title, task := range l.tasks {
		if !task.Completed {
			uncompletedTasks[title] = task
		}
	}

	return uncompletedTasks
}

func (l *List) CompleteTask(title string) (task.Task, error) {
	l.mux.Lock()
	defer l.mux.Unlock()

	findedTask, ok := l.tasks[title]
	if !ok {
		return task.Task{}, customerr.ErrTaskNotFound
	}

	findedTask.Complete()

	l.tasks[title] = findedTask

	return findedTask, nil
}

func (l *List) UncompleteTask(title string) (task.Task, error) {
	l.mux.Lock()
	defer l.mux.Unlock()

	findedTask, ok := l.tasks[title]
	if !ok {
		return task.Task{}, customerr.ErrTaskNotFound
	}
	findedTask.Uncomplete()

	l.tasks[title] = findedTask

	return findedTask, nil
}

func (l *List) DeleteTask(title string) error {
	l.mux.Lock()
	defer l.mux.Unlock()

	_, ok := l.tasks[title]
	if !ok {
		return customerr.ErrTaskNotFound
	}

	delete(l.tasks, title)

	return nil
}
