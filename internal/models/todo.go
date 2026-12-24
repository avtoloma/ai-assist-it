package models

import "time"

// Todo представляет задачу в системе.
// @Description Задача с текстом, статусом выполнения и временными метками.
type Todo struct {
ID          int       `json:"id" example:"1"`                          // Уникальный идентификатор задачи.
UserID      int       `json:"user_id" example:"1"`                     // ID пользователя, которому принадлежит задача.
Title       string    `json:"title" example:"Купить молоко"`           // Название задачи (макс. 200 символов).
Description string    `json:"description" example:"В магазине у дома"` // Подробное описание задачи (макс. 1000 символов).
Done        bool      `json:"done" example:"false"`                    // Флаг выполнения задачи.
CreatedAt   time.Time `json:"created_at" example:"2026-12-24T12:00:00Z"` // Дата создания задачи.
UpdatedAt   time.Time `json:"updated_at" example:"2026-12-24T12:00:00Z"` // Дата последнего обновления.
}

// CreateTodoRequest представляет запрос на создание задачи.
// @Description Данные для создания новой задачи.
type CreateTodoRequest struct {
UserID      int    `json:"user_id" example:"1" validate:"required"`              // ID пользователя (обязательное).
Title       string `json:"title" example:"Купить молоко" validate:"required,max=200"` // Название задачи (обязательное, макс. 200 символов).
Description string `json:"description" example:"В магазине у дома" validate:"max=1000"` // Описание задачи (макс. 1000 символов).
Done        bool   `json:"done" example:"false"`                                  // Флаг выполнения (по умолчанию false).
}

// UpdateTodoRequest представляет запрос на обновление задачи.
// @Description Данные для обновления существующей задачи. Все поля необязательны.
type UpdateTodoRequest struct {
Title       *string `json:"title" example:"Новое название" validate:"omitempty,max=200"`       // Новое название задачи.
Description *string `json:"description" example:"Новое описание" validate:"omitempty,max=1000"` // Новое описание задачи.
Done        *bool   `json:"done" example:"true"`                                                // Новый статус выполнения.
}
