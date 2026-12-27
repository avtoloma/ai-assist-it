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

// UserHandler обрабатывает HTTP-запросы для пользователей.
type UserHandler struct {
mu     sync.RWMutex
users  map[int]models.User
nextID int
}

// NewUserHandler создаёт новый обработчик пользователей.
func NewUserHandler() *UserHandler {
return &UserHandler{
users:  make(map[int]models.User),
nextID: 1,
}
}

// ListUsers godoc
// @Summary Получить список всех пользователей
// @Description Возвращает массив всех пользователей в системе
// @Tags users
// @Produce json
// @Success 200 {object} models.SuccessResponse{data=[]models.User} "Список пользователей"
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
h.mu.RLock()
users := make([]models.User, 0, len(h.users))
for _, user := range h.users {
users = append(users, user)
}
h.mu.RUnlock()

sort.Slice(users, func(i, j int) bool {
return users[i].ID < users[j].ID
})

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    users,
})
}

// GetUser godoc
// @Summary Получить пользователя по ID
// @Description Возвращает одного пользователя по его идентификатору
// @Tags users
// @Produce json
// @Param id path int true "ID пользователя"
// @Success 200 {object} models.SuccessResponse{data=models.User} "Пользователь найден"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

h.mu.RLock()
user, exists := h.users[id]
h.mu.RUnlock()

if !exists {
writeError(w, http.StatusNotFound, "Пользователь не найден")
return
}

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    user,
})
}

// CreateUser godoc
// @Summary Создать нового пользователя
// @Description Добавляет нового пользователя в систему
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.CreateUserRequest true "Данные нового пользователя"
// @Success 201 {object} models.SuccessResponse{data=models.User} "Пользователь успешно создан"
// @Failure 400 {object} models.ErrorResponse "Невалидный запрос"
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
var req models.CreateUserRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
writeError(w, http.StatusBadRequest, "Невалидный JSON")
return
}

if req.Email == "" {
writeError(w, http.StatusBadRequest, "Поле email обязательно")
return
}
if req.Name == "" {
writeError(w, http.StatusBadRequest, "Поле name обязательно")
return
}
if len(req.Name) > 100 {
writeError(w, http.StatusBadRequest, "Поле name не должно превышать 100 символов")
return
}

h.mu.Lock()
user := models.User{
ID:        h.nextID,
Email:     req.Email,
Name:      req.Name,
CreatedAt: time.Now(),
}
h.users[h.nextID] = user
h.nextID++
h.mu.Unlock()

log.Printf("Создан новый пользователь ID=%d", user.ID)

writeJSON(w, http.StatusCreated, models.SuccessResponse{
Success: true,
Data:    user,
})
}

// UpdateUser godoc
// @Summary Обновить пользователя
// @Description Обновляет существующего пользователя по ID. Обновление частичное — меняются только переданные поля.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "ID пользователя"
// @Param user body models.UpdateUserRequest true "Данные для обновления"
// @Success 200 {object} models.SuccessResponse{data=models.User} "Пользователь обновлён"
// @Failure 400 {object} models.ErrorResponse "Неверный ID или невалидный запрос"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

var req models.UpdateUserRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
writeError(w, http.StatusBadRequest, "Невалидный JSON")
return
}

if req.Name != nil && len(*req.Name) > 100 {
writeError(w, http.StatusBadRequest, "Поле name не должно превышать 100 символов")
return
}

h.mu.Lock()
user, exists := h.users[id]
if !exists {
h.mu.Unlock()
writeError(w, http.StatusNotFound, "Пользователь не найден")
return
}

if req.Email != nil {
user.Email = *req.Email
}
if req.Name != nil {
user.Name = *req.Name
}
h.users[id] = user
h.mu.Unlock()

writeJSON(w, http.StatusOK, models.SuccessResponse{
Success: true,
Data:    user,
})
}

// DeleteUser godoc
// @Summary Удалить пользователя
// @Description Удаляет пользователя по ID.
// @Tags users
// @Param id path int true "ID пользователя"
// @Success 204 "Пользователь удалён"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
idStr := chi.URLParam(r, "id")
id, err := strconv.Atoi(idStr)
if err != nil {
writeError(w, http.StatusBadRequest, "Неверный ID")
return
}

h.mu.Lock()
if _, exists := h.users[id]; !exists {
h.mu.Unlock()
writeError(w, http.StatusNotFound, "Пользователь не найден")
return
}
delete(h.users, id)
h.mu.Unlock()

w.WriteHeader(http.StatusNoContent)
}
