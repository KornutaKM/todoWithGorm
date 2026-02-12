package storage

import "todoV2/internal/todo"

// Storage - интерфейс для работы с хранилищем задач
type Storage interface {
	// CRUD операции
	AddTask(task todo.Task) error
	GetTask(title string) (todo.Task, error)
	GetAllTasks() ([]todo.Task, error)
	GetUncompletedTasks() ([]todo.Task, error)
	UpdateTask(title string, updatedTask todo.Task) error
	DeleteTask(title string) error

	// Специальные методы
	CompleteTask(title string) (todo.Task, error)
	UncompleteTask(title string) (todo.Task, error)

	// Закрытие соединения
	Close() error
}
