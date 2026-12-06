package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"project/internal/repository"
)

type contextKey string

const userIDKey contextKey = "userID"

func userIDFromContext(r *http.Request) int64 {
	userId, ok := r.Context().Value(userIDKey).(int64)
	if ok == false {
		return 0
	}
	return userId
}

func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		sessionID, ok := h.unsign(cookie.Value)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := h.sessions.GetUserID(sessionID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			serverError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Println(r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			err := recover()
			if err != nil {
				log.Println("паника:", err, r.Method, r.URL.Path)
				renderStatus(w, http.StatusInternalServerError, "500.html", PageData{Title: "Ошибка сервера"})
			}
		}()

		next.ServeHTTP(w, r)
	})
}
