package todo

import "errors"

var ErrTaskNotFound = errors.New("задача не найдена")
var ErrTaskAlreadyExists = errors.New("задача уже существует")
