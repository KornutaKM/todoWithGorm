package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Configs struct {
	Db DbConfig
}

type DbConfig struct {
	Dsn string
}

func LoadConfig() *Configs {
	err := godotenv.Load()
	if err != nil {
		log.Println("Ошибка загрузки .env файла, используется дефолтный конфиг")
	}

	return &Configs{
		DbConfig{
			Dsn: os.Getenv("DSN"),
		},
	}
}
