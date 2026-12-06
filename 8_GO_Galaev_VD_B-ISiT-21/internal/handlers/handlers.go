package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"project/internal/models"
	"project/internal/repository"
)

type Handler struct {
	repo       *repository.ExpenseRepository
	categories *repository.CategoryRepository
	users      *repository.UserRepository
	sessions   *repository.SessionRepository
	secret     string
}

func New(repo *repository.ExpenseRepository, categories *repository.CategoryRepository, users *repository.UserRepository, sessions *repository.SessionRepository, secret string) *Handler {
	return &Handler{repo: repo, categories: categories, users: users, sessions: sessions, secret: secret}
}

type PageData struct {
	Title      string
	Expenses   []models.Expense
	Expense    models.Expense
	Amount     string
	Categories []models.Category
	Filter     models.ExpenseFilter
	LoggedIn   bool
	Error      string
	Email      string
	Year       int
}

func renderStatus(w http.ResponseWriter, status int, page string, data PageData) {
	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/"+page)
	if err != nil {
		log.Println(err)
		http.Error(w, "ошибка шаблона", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, "layout", data)
	if err != nil {
		log.Println(err)
		http.Error(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func render(w http.ResponseWriter, page string, data PageData) {
	renderStatus(w, http.StatusOK, page, data)
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	renderStatus(w, http.StatusInternalServerError, "500.html", PageData{Title: "Ошибка сервера"})
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	renderStatus(w, http.StatusNotFound, "404.html", PageData{Title: "Страница не найдена", LoggedIn: h.loggedIn(r)})
}

func (h *Handler) repoError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		h.notFound(w, r)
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

func validateExpense(r *http.Request, categories []models.Category) (models.Expense, string, string) {
	var e models.Expense

	if err := r.ParseForm(); err != nil {
		return e, "", "не удалось разобрать форму"
	}

	amountText := strings.TrimSpace(r.FormValue("amount"))
	e.Description = strings.TrimSpace(r.FormValue("description"))
	e.Date = strings.TrimSpace(r.FormValue("date"))
	e.CategoryID, _ = strconv.ParseInt(r.FormValue("category"), 10, 64)

	amount, err := strconv.ParseFloat(amountText, 64)
	if err != nil || math.IsNaN(amount) || amount <= 0 {
		return e, amountText, "сумма должна быть положительным числом"
	}
	if amount > 1000000000 {
		return e, amountText, "сумма слишком большая (максимум 1000000000)"
	}
	e.Amount = amount

	if e.Description == "" {
		return e, amountText, "описание не может быть пустым"
	}
	if utf8.RuneCountInString(e.Description) > 200 {
		return e, amountText, "описание не должно быть длиннее 200 символов"
	}

	found := false
	for _, c := range categories {
		if c.ID == e.CategoryID {
			found = true
		}
	}
	if !found {
		return e, amountText, "выберите категорию из списка"
	}

	if e.Date == "" {
		return e, amountText, "укажите дату"
	}
	if !validDate(e.Date) {
		return e, amountText, "дата должна быть в формате ГГГГ-ММ-ДД"
	}

	return e, amountText, ""
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.notFound(w, r)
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

func (h *Handler) Panic(w http.ResponseWriter, r *http.Request) {
	panic("тестовая паника")
}

func filterFromRequest(r *http.Request) models.ExpenseFilter {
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

	return filter
}

func (h *Handler) ExpenseList(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r)
	filter := filterFromRequest(r)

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
	render(w, "add.html", PageData{
		Title:      "Добавить трату",
		Expense:    models.Expense{Date: today},
		Categories: categories,
		LoggedIn:   true,
	})
}

func (h *Handler) ExpenseAdd(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	e, amountText, msg := validateExpense(r, categories)
	if msg != "" {
		renderStatus(w, http.StatusBadRequest, "add.html", PageData{
			Title:      "Добавить трату",
			Expense:    e,
			Amount:     amountText,
			Categories: categories,
			LoggedIn:   true,
			Error:      msg,
		})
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
		h.notFound(w, r)
		return
	}

	e, err := h.repo.GetByID(id, userIDFromContext(r))
	if err != nil {
		h.repoError(w, r, err)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	render(w, "edit.html", PageData{
		Title:      "Редактировать трату",
		Expense:    e,
		Amount:     fmt.Sprintf("%.2f", e.Amount),
		Categories: categories,
		LoggedIn:   true,
	})
}

func (h *Handler) ExpenseEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(r)
	if !ok {
		h.notFound(w, r)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		serverError(w, err)
		return
	}

	e, amountText, msg := validateExpense(r, categories)
	e.ID = id
	if msg != "" {
		renderStatus(w, http.StatusBadRequest, "edit.html", PageData{
			Title:      "Редактировать трату",
			Expense:    e,
			Amount:     amountText,
			Categories: categories,
			LoggedIn:   true,
			Error:      msg,
		})
		return
	}
	e.UserID = userIDFromContext(r)

	if err := h.repo.Update(e); err != nil {
		h.repoError(w, r, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) ExpenseDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(r)
	if !ok {
		h.notFound(w, r)
		return
	}

	if err := h.repo.Delete(id, userIDFromContext(r)); err != nil {
		h.repoError(w, r, err)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
