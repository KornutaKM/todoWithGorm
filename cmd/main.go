package main

import (
	"log"
	"todoV2/configs"
	"todoV2/internal/server"
	"todoV2/internal/task"
	"todoV2/pkg/database"

	"github.com/gorilla/mux"
)

func main() {
	conf := configs.LoadConfig()

	database, err := database.NewDatabase(conf)
	if err != nil {
		log.Printf("Ошибка подключения к базе данных: %w", err)
	}

	router := mux.NewRouter()
	taskRepository := task.NewTaskRepository(database)

	handler := task.NewHTTPHandlers(router, task.HTTPHandlersDeps{
		TaskRepository: taskRepository,
		Config:         conf,
	})
	server := server.NewHTTPServer(handler, router)

	err = server.StartServer()
	if err != nil {
		log.Printf("Ошибка сервера: %v", err)
	}
}
