package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// requestLog schreibt pro Anfrage eine Zeile über slog (also auch als JSON bei LOG_FORMAT=json).
// Ohne Query-String: Die Suche enthält Start und Ziel, also Ortsangaben der Nutzer.
func requestLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			status := ww.Status()
			if status == 0 {
				status = http.StatusOK // Handler hat nur geschrieben, ohne WriteHeader
			}
			log.Info("request", "method", r.Method, "path", r.URL.Path, "status", status,
				"bytes", ww.BytesWritten(), "ms", time.Since(start).Milliseconds(),
				"ip", middleware.GetClientIP(r.Context()), "req_id", middleware.GetReqID(r.Context()))
		})
	}
}

// ctxKey: eigener Typ, damit der Context-Key mit keinem anderen Paket kollidiert.
type ctxKey int

const userKey ctxKey = iota

// requireAuth prüft das Bearer-Token und legt die User-ID im Request-Context ab.
func (h *Handler) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearer(r)
		if token == "" {
			writeError(w, r, h.log, domain.ErrUnauthorized)
			return
		}
		uid, err := h.auth.Authenticate(r.Context(), token)
		if err != nil {
			writeError(w, r, h.log, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, uid)))
	})
}

// bearer liest das Token aus "Authorization: Bearer <token>".
func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if t, ok := strings.CutPrefix(h, "Bearer "); ok {
		return strings.TrimSpace(t)
	}
	return ""
}

// me liefert die User-ID des angemeldeten Nutzers (nur hinter requireAuth gesetzt).
func me(r *http.Request) uuid.UUID {
	id, _ := r.Context().Value(userKey).(uuid.UUID)
	return id
}

// securityHeaders: kein MIME-Sniffing, kein Referrer, kein Caching von API-Antworten.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
