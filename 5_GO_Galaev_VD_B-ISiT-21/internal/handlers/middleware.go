package handlers

import (
	"context"
	"errors"
	"net/http"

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

		userID, err := h.sessions.GetUserID(cookie.Value)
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
