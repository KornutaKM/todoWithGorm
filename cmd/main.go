package main

import (
	"log"
	"todoV2/internal/client"
	"todoV2/internal/storage"
)

func main() {
	list := storage.NewList()
	handlers := client.NewHTTPHandlers(list)
	server := client.NewHTTPServer(handlers)

	err := server.StartServer()
	if err != nil {
		log.Printf("Ошибка сервера: %v", err)
	}
}
