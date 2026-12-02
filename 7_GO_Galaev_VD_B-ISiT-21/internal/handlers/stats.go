package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"project/internal/models"
)

func sendJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		serverError(w, err)
	}
}

func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	render(w, "stats.html", PageData{
		Title:    "Статистика",
		LoggedIn: true,
		Year:     time.Now().Year(),
	})
}

func (h *Handler) StatsByCategory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from := ""
	to := ""

	if validDate(query.Get("from")) {
		from = query.Get("from")
	}
	if validDate(query.Get("to")) {
		to = query.Get("to")
	}

	list, err := h.repo.StatsByCategory(userIDFromContext(r), from, to)
	if err != nil {
		serverError(w, err)
		return
	}

	if list == nil {
		list = []models.CategoryStat{}
	}
	sendJSON(w, list)
}

func (h *Handler) StatsByMonth(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1900 || year > 3000 {
		year = time.Now().Year()
	}

	list, err := h.repo.StatsByMonth(userIDFromContext(r), year)
	if err != nil {
		serverError(w, err)
		return
	}

	months := make([]float64, 12)
	for _, s := range list {
		if s.Month >= 1 && s.Month <= 12 {
			months[s.Month-1] = s.Total
		}
	}

	sendJSON(w, months)
}
