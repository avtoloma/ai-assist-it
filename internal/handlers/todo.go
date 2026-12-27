package handlers

import (
"encoding/json"
"log"
"net/http"
"sort"
"strconv"
"sync"
"time"

"github.com/go-chi/chi/v5"

"api-doc-example/internal/models"
)

// TodoHandler обрабатывает HTTP-запросы для задач.
type TodoHandler struct {
mu     sync.RWMutex
todos  map[int]models.Todo
nextID int
}

// NewTodoHandler создаёт новый обработчик задач.
func NewTodoHandler() *TodoHandler {
return &TodoHandler{
todos:  make(map[int]models.Todo),
nextID: 1,
}
}

// ListTodos godoc
// @Summary Получить список всех задач
// @Description Возвращает массив всех задач в системе. Если задач нет, возвращается пустой массив.
// @Tags tasks
// @Produce json
// @Success 200 {object} models.SuccessResponse{data=[]models.Todo} "Список задач"
// @Router /api/v1/todos [get]
func (h *TodoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
h.mu.RLock()
todos := make([]models.Todo, 0, len(h.todos))
for _, todo := range h.todos {
todos = append(todos, todo)
}
h.mu.RUnlock()

sort.Slice(todos, func(i, j int) bool {
return todos[i].ID < todos[j].ID
})

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    todos,
})
}

// GetTodo godoc
// @Summary Получить задачу по ID
// @Description Возвращает одну задачу по её идентификатору
// @Tags tasks
// @Produce json
// @Param id path int true "ID задачи"
// @Success 200 {object} models.SuccessResponse{data=models.Todo} "Задача найдена"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [get]
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

h.mu.RLock()
todo, exists := h.todos[id]
h.mu.RUnlock()

if !exists {
writeError(w, http.StatusNotFound, "Задача не найдена")
return
}

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    todo,
})
}

// CreateTodo godoc
// @Summary Создать новую задачу
// @Description Добавляет новую задачу в систему.
// @Tags tasks
// @Accept json
// @Produce json
// @Param task body models.CreateTodoRequest true "Данные новой задачи"
// @Success 201 {object} models.SuccessResponse{data=models.Todo} "Задача успешно создана"
// @Failure 400 {object} models.ErrorResponse "Невалидный запрос"
// @Router /api/v1/todos [post]
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
var req models.CreateTodoRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
writeError(w, http.StatusBadRequest, "Невалидный JSON")
return
}

if req.Title == "" {
writeError(w, http.StatusBadRequest, "Поле title обязательно")
return
}
if len(req.Title) > 200 {
writeError(w, http.StatusBadRequest, "Поле title не должно превышать 200 символов")
return
}
if len(req.Description) > 1000 {
writeError(w, http.StatusBadRequest, "Поле description не должно превышать 1000 символов")
return
}
if req.UserID <= 0 {
writeError(w, http.StatusBadRequest, "Поле user_id должно быть положительным")
return
}

h.mu.Lock()
todo := models.Todo{
ID:          h.nextID,
UserID:      req.UserID,
Title:       req.Title,
Description: req.Description,
Done:        req.Done,
CreatedAt:   time.Now(),
UpdatedAt:   time.Now(),
}
h.todos[h.nextID] = todo
h.nextID++
h.mu.Unlock()

log.Printf("Создана новая задача ID=%d, UserID=%d", todo.ID, todo.UserID)

writeJSON(w, http.StatusCreated, models.SuccessResponse{
Success: true,
Data:    todo,
})
}

// UpdateTodo godoc
// @Summary Обновить задачу
// @Description Обновляет существующую задачу по ID. Обновление частичное — меняются только переданные поля.
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "ID задачи"
// @Param task body models.UpdateTodoRequest true "Данные для обновления"
// @Success 200 {object} models.SuccessResponse{data=models.Todo} "Задача обновлена"
// @Failure 400 {object} models.ErrorResponse "Неверный ID или невалидный запрос"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [put]
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

var req models.UpdateTodoRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
writeError(w, http.StatusBadRequest, "Невалидный JSON")
return
}

if req.Title != nil && len(*req.Title) > 200 {
writeError(w, http.StatusBadRequest, "Поле title не должно превышать 200 символов")
return
}
if req.Description != nil && len(*req.Description) > 1000 {
writeError(w, http.StatusBadRequest, "Поле description не должно превышать 1000 символов")
return
}

h.mu.Lock()
todo, exists := h.todos[id]
if !exists {
h.mu.Unlock()
writeError(w, http.StatusNotFound, "Задача не найдена")
return
}

if req.Title != nil {
todo.Title = *req.Title
}
if req.Description != nil {
todo.Description = *req.Description
}
if req.Done != nil {
todo.Done = *req.Done
}
todo.UpdatedAt = time.Now()
h.todos[id] = todo
h.mu.Unlock()

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    todo,
})
}

// DeleteTodo godoc
// @Summary Удалить задачу
// @Description Удаляет задачу по ID.
// @Tags tasks
// @Param id path int true "ID задачи"
// @Success 204 "Задача удалена"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

h.mu.Lock()
if _, exists := h.todos[id]; !exists {
h.mu.Unlock()
writeError(w, http.StatusNotFound, "Задача не найдена")
return
}
delete(h.todos, id)
h.mu.Unlock()

w.WriteHeader(http.StatusNoContent)
}
