package customerr


import "errors"

var (
	ErrTaskNotFound      error = errors.New("задача не найдена")
	ErrTaskAlreadyExists error = errors.New("задача уже существует")
)
