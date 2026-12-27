package models

import "time"

// Todo представляет задачу в системе.
// @Description Задача с текстом, статусом выполнения и временными метками.
type Todo struct {
ID          int       `json:"id"`                          // Уникальный идентификатор задачи.
UserID      int       `json:"user_id"`                     // ID пользователя, которому принадлежит задача.
Title       string    `json:"title"`                       // Название задачи (макс. 200 символов).
Description string    `json:"description"`                 // Подробное описание задачи (макс. 1000 символов).
Done        bool      `json:"done"`                        // Флаг выполнения задачи.
CreatedAt   time.Time `json:"created_at"`                  // Дата создания задачи.
UpdatedAt   time.Time `json:"updated_at"`                  // Дата последнего обновления.
}

// CreateTodoRequest представляет запрос на создание задачи.
// @Description Данные для создания новой задачи.
type CreateTodoRequest struct {
UserID      int    `json:"user_id" validate:"required"`              // ID пользователя (обязательное).
Title       string `json:"title" validate:"required,max=200"`        // Название задачи (обязательное, макс. 200 символов).
Description string `json:"description" validate:"max=1000"`          // Описание задачи (макс. 1000 символов).
Done        bool   `json:"done"`                                     // Флаг выполнения (по умолчанию false).
}

// UpdateTodoRequest представляет запрос на обновление задачи.
// @Description Данные для обновления существующей задачи. Все поля необязательны.
type UpdateTodoRequest struct {
Title       *string `json:"title" validate:"omitempty,max=200"`       // Новое название задачи.
Description *string `json:"description" validate:"omitempty,max=1000"` // Новое описание задачи.
Done        *bool   `json:"done"`                                     // Новый статус выполнения.
}
