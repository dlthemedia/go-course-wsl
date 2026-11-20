package handler

import (
	"encoding/json"
	"net/http"

	"github.com/yourname/shortener/internal/service"
)

// LinkHandler обрабатывает HTTP-запросы.
type LinkHandler struct {
	svc *service.LinkService
}

func NewLinkHandler(svc *service.LinkService) *LinkHandler {
	return &LinkHandler{svc: svc}
}

// Shorten обрабатывает POST /shorten
func (h *LinkHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	// TODO: декодируй тело запроса
	// var req struct { URL string `json:"url"` }
	// if err := json.NewDecoder(r.Body).Decode(&req); err != nil { ... }

	// TODO: вызови h.svc.Shorten(r.Context(), req.URL)

	// TODO: верни JSON-ответ с коротким URL
	// json.NewEncoder(w).Encode(map[string]string{"short_url": "http://localhost:8080/" + link.ShortCode})

	json.NewEncoder(w).Encode(map[string]string{"message": "TODO: реализуй меня"})
}

// Redirect обрабатывает GET /{code}
func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code") // Go 1.22+ - встроенный роутинг

	// TODO: вызови h.svc.Resolve(r.Context(), code)
	// TODO: перенаправь через http.Redirect(w, r, link.LongURL, http.StatusMovedPermanently)

	http.Error(w, "TODO: реализуй меня - код: "+code, http.StatusNotImplemented)
}

// Stats обрабатывает GET /stats/{code}
func (h *LinkHandler) Stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	// TODO: вызови h.svc.Stats(r.Context(), code)
	// TODO: верни JSON со статистикой

	http.Error(w, "TODO: реализуй меня - код: "+code, http.StatusNotImplemented)
}
