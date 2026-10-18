package handlers

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"project/internal/models"
	"project/internal/repository"
)

type Handler struct {
	repo *repository.ExpenseRepository
}

func New(repo *repository.ExpenseRepository) *Handler {
	return &Handler{repo: repo}
}

type PageData struct {
	Title    string
	Expenses []models.Expense
	Expense  models.Expense
	Today    string
}

func render(w http.ResponseWriter, page string, data PageData) {
	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/"+page)
	if err != nil {
		log.Println(err)
		http.Error(w, "ошибка шаблона", http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Println(err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
}

func repoError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	serverError(w, err)
}

func idFromRequest(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func parseExpenseForm(r *http.Request) (models.Expense, string) {
	if err := r.ParseForm(); err != nil {
		return models.Expense{}, "не удалось разобрать форму"
	}

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil || amount <= 0 {
		return models.Expense{}, "сумма должна быть положительным числом"
	}

	description := strings.TrimSpace(r.FormValue("description"))
	if description == "" {
		return models.Expense{}, "описание не может быть пустым"
	}

	date := r.FormValue("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	return models.Expense{Amount: amount, Description: description, Date: date}, ""
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, "home.html", PageData{Title: "Главная"})
}

func (h *Handler) About(w http.ResponseWriter, r *http.Request) {
	render(w, "about.html", PageData{Title: "О проекте"})
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешён", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprint(w, "pong")
}

func (h *Handler) ExpenseList(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "expenses.html", PageData{Title: "Траты", Expenses: list})
}

func (h *Handler) ExpenseForm(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")
	render(w, "add.html", PageData{Title: "Добавить трату", Today: today})
}

func (h *Handler) ExpenseAdd(w http.ResponseWriter, r *http.Request) {
	e, msg := parseExpenseForm(r)
	if msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	if _, err := h.repo.Create(e); err != nil {
		serverError(w, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) ExpenseEditForm(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(r)
	if !ok {
		http.NotFound(w, r)
		return
	}

	e, err := h.repo.GetByID(id)
	if err != nil {
		repoError(w, r, err)
		return
	}

	render(w, "edit.html", PageData{Title: "Редактировать трату", Expense: e})
}

func (h *Handler) ExpenseEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(r)
	if !ok {
		http.NotFound(w, r)
		return
	}

	e, msg := parseExpenseForm(r)
	if msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	e.ID = id

	if err := h.repo.Update(e); err != nil {
		repoError(w, r, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) ExpenseDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(r)
	if !ok {
		http.NotFound(w, r)
		return
	}

	if err := h.repo.Delete(id); err != nil {
		repoError(w, r, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
