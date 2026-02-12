package storage

import (
	"sync"
	"todoV2/internal/todo"
)

type List struct {
	tasks map[string]todo.Task
	mux   sync.RWMutex
}

func NewList() *List {
	return &List{
		tasks: make(map[string]todo.Task),
	}
}

func (l *List) AddTask(task todo.Task) error {
	l.mux.Lock()
	defer l.mux.Unlock()

	_, ok := l.tasks[task.Title]
	if ok {
		return todo.ErrTaskAlreadyExists
	}

	l.tasks[task.Title] = task

	return nil
}

func (l *List) GetTask(title string) (todo.Task, error) {
	l.mux.RLock()
	defer l.mux.RUnlock()

	task, ok := l.tasks[title]
	if !ok {
		return todo.Task{}, todo.ErrTaskNotFound
	}
	return task, nil
}

func (l *List) ListTasks() map[string]todo.Task {
	l.mux.RLock()
	defer l.mux.RUnlock()

	listTasks := make(map[string]todo.Task, len(l.tasks))

	for k, v := range l.tasks {
		listTasks[k] = v
	}
	return listTasks
}
func (l *List) ListUncompletedTasks() map[string]todo.Task {
	l.mux.RLock()
	defer l.mux.RUnlock()

	uncompletedTasks := make(map[string]todo.Task)

	for title, task := range l.tasks {
		if !task.Completed {
			uncompletedTasks[title] = task
		}
	}

	return uncompletedTasks
}

func (l *List) CompleteTask(title string) (todo.Task, error) {
	l.mux.Lock()
	defer l.mux.Unlock()

	task, ok := l.tasks[title]
	if !ok {
		return todo.Task{}, todo.ErrTaskNotFound
	}

	task.Complete()

	l.tasks[title] = task

	return task, nil
}

func (l *List) UncompleteTask(title string) (todo.Task, error) {
	l.mux.Lock()
	defer l.mux.Unlock()

	task, ok := l.tasks[title]
	if !ok {
		return todo.Task{}, todo.ErrTaskNotFound
	}
	task.Uncomplete()

	l.tasks[title] = task

	return task, nil
}

func (l *List) DeleteTask(title string) error {
	l.mux.Lock()
	defer l.mux.Unlock()

	_, ok := l.tasks[title]
	if !ok {
		return todo.ErrTaskNotFound
	}

	delete(l.tasks, title)

	return nil
}
