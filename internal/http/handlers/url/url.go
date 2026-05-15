package url

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/yashlt224/url-shortener/internal/storage"
	"github.com/yashlt224/url-shortener/internal/utils/shortcode"
)

func Shorten(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}

		if req.URL == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
			return
		}
		code := shortcode.Generate()
		_, err := store.CreateShortURL(req.URL, code)
		if err != nil {
			slog.Error("failed to create short URL",
				slog.String("code", code),
				slog.String("url", req.URL),
				slog.String("error", err.Error()),
			)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create short URL"})
			return
		}
		slog.Info("short url created", slog.String("code", code))
		writeJSON(w, http.StatusOK, map[string]string{"short_code": code})

	}
}

func Redirect(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		code := r.PathValue("code")

		u, err := store.GetByCode(code)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "short url not found"})
			return
		}
		if err := store.IncrementClick(code); err != nil {
			slog.Warn("failed to increment click", slog.String("code", code))
		}
		http.Redirect(w, r, u.OriginalURL, http.StatusMovedPermanently)
	}
}

func Stats(store storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		u, err := store.GetStats(code)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "short url not found"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"short_code":   u.ShortCode,
			"original_url": u.OriginalURL,
			"click_count":  u.ClickCount,
			"created_at":   u.CreatedAt,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
