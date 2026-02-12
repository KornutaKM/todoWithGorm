package client

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
	server       *http.Server
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	// Определение маршрутов
	router.HandleFunc("/tasks", s.httpHandlers.HandleCreateTask).Methods("POST")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleGetTask).Methods("GET")
	router.HandleFunc("/tasks", s.httpHandlers.HandleGetUncompletedTasks).Methods("GET").Queries("complete", "false")
	router.HandleFunc("/tasks", s.httpHandlers.HandleGetAllTasks).Methods("GET")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleCompleteTask).Methods("PATCH")
	router.HandleFunc("/tasks/{title}", s.httpHandlers.HandleDeleteTask).Methods("DELETE")

	// Добавляем middleware для логирования
	router.Use(s.loggingMiddleware)

	// Создаем и настраиваем сервер
	s.server = &http.Server{
		Addr:    ":9091",
		Handler: router,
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
func (s *HTTPServer) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
