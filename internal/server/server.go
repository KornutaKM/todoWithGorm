package server

import (
	"log"
	"net/http"
	"todoV2/internal/task"
	"todoV2/pkg/middleware"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *task.HTTPHandlers
	server       *http.Server
}

func NewHTTPServer(httpHandlers *task.HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer(router *mux.Router) error {

	// Определение маршрутов
	router.HandleFunc("/tasks", s.httpHandlers.HandleCreateTask).Methods("POST")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleGetTask).Methods("GET")
	router.HandleFunc("/tasks", s.httpHandlers.HandleGetUncompletedTasks).Methods("GET").Queries("complete", "false")
	router.HandleFunc("/tasks", s.httpHandlers.HandleGetAllTasks).Methods("GET")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleCompleteTask).Methods("PATCH")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleDeleteTask).Methods("DELETE")

	// Добавляем middleware для логирования

	// Создаем и настраиваем сервер
	s.server = &http.Server{
		Addr:    ":9091",
		Handler: middleware.LoggingMiddleware(router),
	}

	log.Printf("Сервер запущен на порту %s", s.server.Addr)
	return s.server.ListenAndServe()
}

// StopServer останавливает сервер
func (s *HTTPServer) StopServer() error {
	if s.server != nil {
		return s.server.Close()
	}
	return nil
}

// Middleware для логирования запросов

