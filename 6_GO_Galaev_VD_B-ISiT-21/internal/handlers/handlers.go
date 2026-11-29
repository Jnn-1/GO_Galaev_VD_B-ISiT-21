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
	repo       *repository.ExpenseRepository
	categories *repository.CategoryRepository
	users      *repository.UserRepository
	sessions   *repository.SessionRepository
}

func New(repo *repository.ExpenseRepository, categories *repository.CategoryRepository, users *repository.UserRepository, sessions *repository.SessionRepository) *Handler {
	return &Handler{repo: repo, categories: categories, users: users, sessions: sessions}
}

type PageData struct {
	Title      string
	Expenses   []models.Expense
	Expense    models.Expense
	Today      string
	Categories []models.Category
	Filter     models.ExpenseFilter
	LoggedIn   bool
	Error      string
	Email      string
	Year       int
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

	categoryID, err := strconv.ParseInt(r.FormValue("category"), 10, 64)
	if err != nil || categoryID <= 0 {
		return models.Expense{}, "выберите категорию"
	}

	date := r.FormValue("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	return models.Expense{Amount: amount, Description: description, Date: date, CategoryID: categoryID}, ""
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, "home.html", PageData{Title: "Главная", LoggedIn: h.loggedIn(r)})
}

func (h *Handler) About(w http.ResponseWriter, r *http.Request) {
	render(w, "about.html", PageData{Title: "О проекте", LoggedIn: h.loggedIn(r)})
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешён", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprint(w, "pong")
}

func (h *Handler) ExpenseList(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r)
	query := r.URL.Query()
	var filter models.ExpenseFilter

	categoryID, err := strconv.ParseInt(query.Get("category"), 10, 64)
	if err == nil && categoryID > 0 {
		filter.CategoryID = categoryID
	}
	if validDate(query.Get("from")) {
		filter.From = query.Get("from")
	}
	if validDate(query.Get("to")) {
		filter.To = query.Get("to")
	}

	list, err := h.repo.GetAll(userID, filter)
	if err != nil {
		serverError(w, err)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	render(w, "expenses.html", PageData{
		Title:      "Траты",
		Expenses:   list,
		Categories: categories,
		Filter:     filter,
		LoggedIn:   true,
	})
}

func (h *Handler) ExpenseForm(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	today := time.Now().Format("2006-01-02")
	render(w, "add.html", PageData{Title: "Добавить трату", Today: today, Categories: categories, LoggedIn: true})
}

func (h *Handler) ExpenseAdd(w http.ResponseWriter, r *http.Request) {
	e, msg := parseExpenseForm(r)
	if msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	e.UserID = userIDFromContext(r)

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

	e, err := h.repo.GetByID(id, userIDFromContext(r))
	if err != nil {
		repoError(w, r, err)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	render(w, "edit.html", PageData{Title: "Редактировать трату", Expense: e, Categories: categories, LoggedIn: true})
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
	e.UserID = userIDFromContext(r)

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

	if err := h.repo.Delete(id, userIDFromContext(r)); err != nil {
		repoError(w, r, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
