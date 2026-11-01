package models

type Expense struct {
	ID           int64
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

// ExpenseFilter - параметры фильтра списка трат.
// Если поле пустое (или 0), то этот фильтр не применяется.
type ExpenseFilter struct {
	CategoryID int64
	From       string
	To         string
}
