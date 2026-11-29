package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"project/internal/models"
)

var ErrNotFound = errors.New("запись не найдена")

const selectExpenses = `
SELECT e.id, e.amount, e.description, e.date,
       COALESCE(e.category_id, 0), COALESCE(c.name, 'Без категории')
FROM expenses e
LEFT JOIN categories c ON c.id = e.category_id`

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) Create(e models.Expense) (int64, error) {
	res, err := r.db.Exec(
		"INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)",
		e.Amount, e.Description, e.Date, e.CategoryID, e.UserID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ExpenseRepository) GetAll(userID int64, filter models.ExpenseFilter) ([]models.Expense, error) {
	query := selectExpenses

	conditions := []string{"e.user_id = ?"}
	args := []any{userID}

	if filter.CategoryID > 0 {
		conditions = append(conditions, "e.category_id = ?")
		args = append(args, filter.CategoryID)
	}
	if filter.From != "" {
		conditions = append(conditions, "e.date >= ?")
		args = append(args, filter.From)
	}
	if filter.To != "" {
		conditions = append(conditions, "e.date <= ?")
		args = append(args, filter.To)
	}

	query += " WHERE " + strings.Join(conditions, " AND ")
	query += " ORDER BY e.date DESC, e.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Expense
	for rows.Next() {
		var e models.Expense
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.CategoryName); err != nil {
			return nil, err
		}
		e.UserID = userID
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ExpenseRepository) GetByID(id int64, userID int64) (models.Expense, error) {
	var e models.Expense
	err := r.db.QueryRow(selectExpenses+" WHERE e.id = ? AND e.user_id = ?", id, userID).
		Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.CategoryName)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Expense{}, ErrNotFound
	}
	e.UserID = userID
	return e, err
}

func (r *ExpenseRepository) Update(e models.Expense) error {
	res, err := r.db.Exec(
		"UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ? AND user_id = ?",
		e.Amount, e.Description, e.Date, e.CategoryID, e.ID, e.UserID,
	)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *ExpenseRepository) Delete(id int64, userID int64) error {
	res, err := r.db.Exec("DELETE FROM expenses WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func checkAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ExpenseRepository) StatsByCategory(userID int64, from string, to string) ([]models.CategoryStat, error) {
	query := `
SELECT COALESCE(c.name, 'Без категории'), SUM(e.amount)
FROM expenses e
LEFT JOIN categories c ON c.id = e.category_id
WHERE e.user_id = ?`
	args := []any{userID}

	if from != "" {
		query += " AND e.date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND e.date <= ?"
		args = append(args, to)
	}

	query += " GROUP BY c.name ORDER BY SUM(e.amount) DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Name, &s.Total); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *ExpenseRepository) StatsByMonth(userID int64, year int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(
		`SELECT CAST(strftime('%m', date) AS INTEGER), SUM(amount)
FROM expenses
WHERE user_id = ? AND strftime('%Y', date) = ?
GROUP BY strftime('%m', date)
ORDER BY 1`,
		userID, strconv.Itoa(year),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.MonthStat
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
