package models

import "time"

// User представляет пользователя в системе.
// @Description Пользователь с email и именем.
type User struct {
ID        int       `json:"id" example:"1"`                            // Уникальный идентификатор пользователя.
Email     string    `json:"email" example:"user@example.com"`          // Email пользователя.
Name      string    `json:"name" example:"Иван Иванов"`                // Имя пользователя (макс. 100 символов).
CreatedAt time.Time `json:"created_at" example:"2026-12-24T12:00:00Z"` // Дата регистрации.
}

// CreateUserRequest представляет запрос на создание пользователя.
// @Description Данные для создания нового пользователя.
type CreateUserRequest struct {
Email string `json:"email" example:"user@example.com" validate:"required,email"` // Email пользователя (обязательное, валидный email).
Name  string `json:"name" example:"Иван Иванов" validate:"required,max=100"`     // Имя пользователя (обязательное, макс. 100 символов).
}

// UpdateUserRequest представляет запрос на обновление пользователя.
// @Description Данные для обновления существующего пользователя. Все поля необязательны.
type UpdateUserRequest struct {
Email *string `json:"email" example:"new@example.com" validate:"omitempty,email"` // Новый email пользователя.
Name  *string `json:"name" example:"Пётр Петров" validate:"omitempty,max=100"`    // Новое имя пользователя.
}

// ErrorResponse представляет стандартный ответ об ошибке.
// @Description Структура ответа при возникновении ошибки.
type ErrorResponse struct {
Error   string `json:"error" example:"not_found"`    // Код ошибки.
Message string `json:"message" example:"Пользователь не найден"` // Описание ошибки.
}

// SuccessResponse представляет стандартный успешный ответ.
// @Description Универсальная структура ответа при успешном выполнении запроса.
type SuccessResponse struct {
Success bool        `json:"success" example:"true"` // Флаг успешности операции.
Data    interface{} `json:"data,omitempty"`         // Данные ответа (может быть объект или массив).
}
