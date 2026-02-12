FROM golang:1.24-bookworm

WORKDIR /app

# Копируем файлы зависимостей сначала (для лучшего кэширования)
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной код
COPY . .

# Собираем приложение
RUN go build -o api ./cmd

# Открываем порт, который использует приложение
EXPOSE 9091

# Запускаем приложение
CMD ["./api"]
