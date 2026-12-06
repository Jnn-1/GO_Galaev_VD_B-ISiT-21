package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"project/internal/repository"
)

const sessionCookie = "session_id"
const sessionHours = 24

func newSessionID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (h *Handler) loggedIn(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	sessionID, ok := h.unsign(cookie.Value)
	if !ok {
		return false
	}
	_, err = h.sessions.GetUserID(sessionID)
	if err != nil {
		return false
	} else {
		return true
	}
}

func (h *Handler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	render(w, "register.html", PageData{Title: "Регистрация", LoggedIn: h.loggedIn(r)})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "не удалось разобрать форму", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	if !strings.Contains(email, "@") {
		render(w, "register.html", PageData{Title: "Регистрация", Email: email, Error: "введите правильный email"})
		return
	}
	if len(password) < 6 {
		render(w, "register.html", PageData{Title: "Регистрация", Email: email, Error: "пароль должен быть не короче 6 символов"})
		return
	}
	if len(password) > 72 {
		render(w, "register.html", PageData{Title: "Регистрация", Email: email, Error: "пароль слишком длинный (максимум 72 байта)"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		serverError(w, err)
		return
	}

	_, err = h.users.Create(email, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrUserExists) {
			render(w, "register.html", PageData{Title: "Регистрация", Email: email, Error: "такой email уже зарегистрирован"})
			return
		}
		serverError(w, err)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) LoginForm(w http.ResponseWriter, r *http.Request) {
	render(w, "login.html", PageData{Title: "Вход", LoggedIn: h.loggedIn(r)})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "не удалось разобрать форму", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	badLogin := "неверный email или пароль"

	user, err := h.users.GetByEmail(email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			render(w, "login.html", PageData{Title: "Вход", Email: email, Error: badLogin})
			return
		}
		serverError(w, err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		render(w, "login.html", PageData{Title: "Вход", Email: email, Error: badLogin})
		return
	}

	sessionID, err := newSessionID()
	if err != nil {
		serverError(w, err)
		return
	}

	expires := time.Now().Add(sessionHours * time.Hour)
	err = h.sessions.Create(sessionID, user.ID, expires.Unix())
	if err != nil {
		serverError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    h.sign(sessionID),
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookie)
	if err == nil {
		sessionID, ok := h.unsign(cookie.Value)
		if ok {
			err = h.sessions.Delete(sessionID)
			if err != nil {
				log.Println(err)
			}
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:   sessionCookie,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
