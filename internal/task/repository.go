package task

import (
	"time"
	"todoV2/pkg/database"
)

type TaskRepository struct {
	Database *database.Database
}

func NewTaskRepository(database *database.Database) *TaskRepository {
	return &TaskRepository{Database: database}
}

func (repo *TaskRepository) AddTask(task *Task) error {
	result := repo.Database.DB.Create(task)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (repo *TaskRepository) GetTaskByTitle(title string) (*Task, error) {
	var task Task
	result := repo.Database.DB.First(&task, "LOWER(title) = LOWER(?)", title)
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

func (repo *TaskRepository) ListTasks() ([]Task, error) {
	var tasks []Task
	result := repo.Database.DB.Find(&tasks)
	if result.Error != nil {
		return nil, result.Error
	}
	return tasks, nil
}

func (repo *TaskRepository) ListUncompletedTasks() ([]Task, error) {
    var tasks []Task
    
    result := repo.Database.DB.
        Where("completed = ?", false).
        Order("created_at DESC").
        Find(&tasks)
    
    // Find не возвращает ErrRecordNotFound для пустого результата
    if result.Error != nil {
        return nil, result.Error
    }
    
    return tasks, nil
}

func (repo *TaskRepository) CompleteTask(title string) (*Task, error) {
	var task Task
	result := repo.Database.DB.Where("title = ?", title).First(&task)
	if result.Error != nil {
		return nil, result.Error
	}
	timeNow := time.Now()
	task.Completed = true // Добавьте поле в структуру Task
	task.CompletedAt = &timeNow
	result = repo.Database.DB.Save(&task)
	if result.Error != nil {
		return nil, result.Error
	}

	return &task, nil
}

func (repo *TaskRepository) UncompleteTask(title string) (*Task, error) {
	var task Task

	result := repo.Database.DB.First(&task, "title = ?", title)
	if result.Error != nil {
		return nil, result.Error
	}
	task.Completed = false
	task.CompletedAt = nil
	result = repo.Database.DB.Save(&task)
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

func (repo *TaskRepository) DeleteTask(title string) error {
	var task Task

	result := repo.Database.DB.First(&task, "title = ?", title)
	if result.Error != nil {
		return result.Error
	}

	result = repo.Database.DB.Delete(&task)
	if result.Error != nil {
		return result.Error
	}

	return nil
}
