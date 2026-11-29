package models

type Expense struct {
	ID           int64
	UserID       int64
	Amount       float64
	Description  string
	Date         string
	CategoryID   int64
	CategoryName string
}

type Category struct {
	ID   int64
	Name string
}

type ExpenseFilter struct {
	CategoryID int64
	From       string
	To         string
}

type User struct {
	ID           int64
	Email        string
	PasswordHash string
}

type CategoryStat struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

type MonthStat struct {
	Month int     `json:"month"`
	Total float64 `json:"total"`
}
