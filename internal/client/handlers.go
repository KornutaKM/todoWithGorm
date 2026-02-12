package client

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"todoV2/internal/storage"
	"todoV2/internal/todo"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *storage.List
}

func NewHTTPHandlers(todoList *storage.List) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var TaskDTO TaskDTO

	err := json.NewDecoder(r.Body).Decode(&TaskDTO)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err = TaskDTO.Validate(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	newTask := todo.NewTask(TaskDTO.Title, TaskDTO.Description)

	if err := h.todoList.AddTask(newTask); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, todo.ErrTaskAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	title := mux.Vars(r)["title"]
	if strings.TrimSpace(title) == "" {
		errDTO := ErrorDTO{
			Message: "Название задачи не может быть пустым",
			Time:    time.Now(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errDTO)
		return
	}

	task, err := h.todoList.GetTask(title)
	if err != nil {
		// Определяем правильный HTTP статус
		status := http.StatusBadRequest
		if err == todo.ErrTaskNotFound {
			status = http.StatusNotFound
		}

		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(errDTO)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tasks := h.todoList.ListTasks()

	// Всегда возвращаем JSON, даже при пустом списке
	response := map[string]any{
		"count": len(tasks),
		"tasks": tasks,
	}

	if len(tasks) == 0 {
		response["message"] = "Список задач пуст"
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *HTTPHandlers) HandleGetUncompletedTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Проверяем параметр запроса
	complete := r.URL.Query().Get("complete")
	if complete != "false" {
		errDTO := ErrorDTO{
			Message: "Неверный параметр запроса. Используйте ?complete=false",
			Time:    time.Now(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errDTO)
		return
	}

	tasks := h.todoList.ListUncompletedTasks()

	response := map[string]interface{}{
		"count": len(tasks),
		"tasks": tasks,
	}

	if len(tasks) == 0 {
		response["message"] = "Нет незавершенных задач"
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var completeDTO CompleteTaskDTO
	err := json.NewDecoder(r.Body).Decode(&completeDTO)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	var task todo.Task

	if completeDTO.Complete {
		task, err = h.todoList.CompleteTask(title)
	} else {
		task, err = h.todoList.UncompleteTask(title)
	}

	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"task":    task,
	}); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	title := mux.Vars(r)["title"]

	err := h.todoList.DeleteTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}
