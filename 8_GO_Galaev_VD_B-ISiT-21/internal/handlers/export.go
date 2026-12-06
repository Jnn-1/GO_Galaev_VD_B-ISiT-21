package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) ExpenseExport(w http.ResponseWriter, r *http.Request) {
	filter := filterFromRequest(r)

	list, err := h.repo.GetAll(userIDFromContext(r), filter)
	if err != nil {
		serverError(w, err)
		return
	}

	filename := "expenses_" + time.Now().Format("2006-01-02") + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)

	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	writer.Comma = ';'

	writer.Write([]string{"Дата", "Категория", "Описание", "Сумма"})
	for _, e := range list {
		amount := fmt.Sprintf("%.2f", e.Amount)
		amount = strings.Replace(amount, ".", ",", 1)
		writer.Write([]string{e.Date, e.CategoryName, e.Description, amount})
	}

	writer.Flush()
}
