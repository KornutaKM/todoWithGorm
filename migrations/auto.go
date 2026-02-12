package main

import (
	"log"
	"os"
	todo "todoV2/internal/task"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Ошибка загрузки .env файла, используется дефолтный конфиг")
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	db.AutoMigrate(&todo.Task{})
}
