package models

import "time"

// User представляет пользователя в системе.
// @Description Пользователь с email и именем.
type User struct {
ID        int       `json:"id"`          // Уникальный идентификатор пользователя.
Email     string    `json:"email"`       // Email пользователя.
Name      string    `json:"name"`        // Имя пользователя (макс. 100 символов).
CreatedAt time.Time `json:"created_at"`  // Дата регистрации.
}

// CreateUserRequest представляет запрос на создание пользователя.
// @Description Данные для создания нового пользователя.
type CreateUserRequest struct {
Email string `json:"email" validate:"required,email"`  // Email пользователя (обязательное, валидный email).
Name  string `json:"name" validate:"required,max=100"` // Имя пользователя (обязательное, макс. 100 символов).
}

// UpdateUserRequest представляет запрос на обновление пользователя.
// @Description Данные для обновления существующего пользователя. Все поля необязательны.
type UpdateUserRequest struct {
Email *string `json:"email" validate:"omitempty,email"` // Новый email пользователя.
Name  *string `json:"name" validate:"omitempty,max=100"` // Новое имя пользователя.
}

// ErrorResponse представляет стандартный ответ об ошибке.
// @Description Структура ответа при возникновении ошибки.
type ErrorResponse struct {
Error   string `json:"error"`   // Код ошибки.
Message string `json:"message"` // Описание ошибки.
}

// SuccessResponse представляет стандартный успешный ответ.
// @Description Универсальная структура ответа при успешном выполнении запроса.
type SuccessResponse struct {
Success bool        `json:"success"`        // Флаг успешности операции.
Data    interface{} `json:"data,omitempty"` // Данные ответа (может быть объект или массив).
}
