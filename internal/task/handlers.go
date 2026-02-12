package task

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"todoV2/configs"
	customerr "todoV2/pkg/customErr"
	"todoV2/pkg/response"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	TaskRepository *TaskRepository
}

type HTTPHandlersDeps struct {
	TaskRepository *TaskRepository
	Config         *configs.Configs
}

func NewHTTPHandlers(router *mux.Router, deps HTTPHandlersDeps) *HTTPHandlers {
	handler := &HTTPHandlers{TaskRepository: deps.TaskRepository}

	// POST
	router.HandleFunc("/tasks", handler.HandleCreateTask).Methods("POST")

	// GET - порядок ВАЖЕН! Сначала конкретные пути, потом с параметрами
	router.HandleFunc("/tasks/uncompleted", handler.HandleGetUncompletedTasks).Methods("GET")
	router.HandleFunc("/tasks", handler.HandleGetAllTasks).Methods("GET")
	router.HandleFunc("/tasks/{title}", handler.HandleGetTask).Methods("GET")

	// PATCH
	router.HandleFunc("/tasks/{title}", handler.HandleCompleteTask).Methods("PATCH")

	// DELETE
	router.HandleFunc("/tasks/{title}", handler.HandleDeleteTask).Methods("DELETE")

	return handler
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var createdTask TaskCreateRequest

	err := json.NewDecoder(r.Body).Decode(&createdTask)
	if err != nil {
		errResponse := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errResponse.ToString(), http.StatusBadRequest)
		return
	}

	if err = createdTask.Validate(); err != nil {
		errResponse := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errResponse.ToString(), http.StatusBadRequest)
		return
	}

	newTask := NewTask(createdTask.Title, createdTask.Description)

	if err := h.TaskRepository.AddTask(newTask); err != nil {
		errResponse := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, customerr.ErrTaskAlreadyExists) {
			w.WriteHeader(http.StatusConflict)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(errResponse)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	title := mux.Vars(r)["title"]
	if strings.TrimSpace(title) == "" {
		errDTO := response.ErrorResponse{
			Message: "Название задачи не может быть пустым",
			Time:    time.Now(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errDTO)
		return
	}

	task, err := h.TaskRepository.GetTaskByTitle(title)
	if err != nil {
		// Определяем правильный HTTP статус
		status := http.StatusBadRequest
		if err == customerr.ErrTaskNotFound {
			status = http.StatusNotFound
		}

		errDTO := response.ErrorResponse{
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

	tasks, err := h.TaskRepository.ListTasks()
	if err != nil {
		errResponse := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errResponse.ToString(), http.StatusBadRequest)
		return
	}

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

    tasks, err := h.TaskRepository.ListUncompletedTasks()
    if err != nil {
        errResponse := response.ErrorResponse{
            Message: err.Error(),
            Time:    time.Now(),
        }
        // Меняем 400 на 500 для ошибок сервера
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(errResponse)
        return
    }

    // Всегда возвращаем массив, даже пустой
    response := map[string]any{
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

	var completedTask TaskCompleteRequest
	err := json.NewDecoder(r.Body).Decode(&completedTask)
	if err != nil {
		errResponse := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errResponse.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	var task *Task

	if completedTask.Complete {
		task, err = h.TaskRepository.CompleteTask(title)
	} else {
		task, err = h.TaskRepository.UncompleteTask(title)
	}

	if err != nil {
		errDTO := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, customerr.ErrTaskNotFound) {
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

	err := h.TaskRepository.DeleteTask(title)
	if err != nil {
		errDTO := response.ErrorResponse{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
