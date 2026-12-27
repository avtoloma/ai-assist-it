package handlers

import (
"encoding/json"
"net/http"

"api-doc-example/internal/models"
)

// writeJSON записывает JSON-ответ с указанным статусом.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
_ = json.NewEncoder(w).Encode(data)
}

// writeError записывает JSON-ответ с ошибкой.
func writeError(w http.ResponseWriter, status int, message string) {
writeJSON(w, status, models.ErrorResponse{
Error:   http.StatusText(status),
Message: message,
})
}
