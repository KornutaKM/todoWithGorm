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
	router       *mux.Router
	server       *http.Server
}

func NewHTTPServer(httpHandlers *task.HTTPHandlers, router *mux.Router) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
		router:       router,
	}
}

func (s *HTTPServer) StartServer() error {

	// Определение маршрутов
	s.router.HandleFunc("/tasks", s.httpHandlers.HandleCreateTask).Methods("POST")
	s.router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleGetTask).Methods("GET")
	s.router.HandleFunc("/tasks", s.httpHandlers.HandleGetUncompletedTasks).Methods("GET").Queries("complete", "false")
	s.router.HandleFunc("/tasks", s.httpHandlers.HandleGetAllTasks).Methods("GET")
	s.router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleCompleteTask).Methods("PATCH")
	s.router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleDeleteTask).Methods("DELETE")

	// Добавляем middleware для логирования

	// Создаем и настраиваем сервер
	s.server = &http.Server{
		Addr:    ":9091",
		Handler: middleware.LoggingMiddleware(s.router),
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
