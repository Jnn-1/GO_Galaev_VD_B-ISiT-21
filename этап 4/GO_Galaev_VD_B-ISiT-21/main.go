package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite"

	"project/internal/handlers"
	"project/internal/repository"
)

func migrate(db *sql.DB, path string) error {
	script, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = db.Exec(string(script))
	return err
}

// проверяем, есть ли уже в таблице expenses колонка category_id
func hasCategoryColumn(db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM pragma_table_info('expenses') WHERE name = 'category_id'",
	).Scan(&count)
	return count > 0, err
}

func main() {
	db, err := sql.Open("sqlite", "expenses.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// включаем проверку внешних ключей (в SQLite она по умолчанию выключена)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		log.Fatal(err)
	}

	if err := migrate(db, "migrations/001_create_expenses.sql"); err != nil {
		log.Fatal("миграция не выполнена: ", err)
	}

	// вторую миграцию запускаем только один раз (ALTER TABLE нельзя повторять)
	done, err := hasCategoryColumn(db)
	if err != nil {
		log.Fatal(err)
	}
	if !done {
		if err := migrate(db, "migrations/002_create_categories.sql"); err != nil {
			log.Fatal("миграция не выполнена: ", err)
		}
	}

	repo := repository.NewExpenseRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	h := handlers.New(repo, categoryRepo)

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/about", h.About)
	mux.HandleFunc("/ping", h.Ping)

	mux.HandleFunc("GET /expenses", h.ExpenseList)
	mux.HandleFunc("GET /expenses/add", h.ExpenseForm)
	mux.HandleFunc("POST /expenses/add", h.ExpenseAdd)

	mux.HandleFunc("GET /expenses/{id}/edit", h.ExpenseEditForm)
	mux.HandleFunc("POST /expenses/{id}/edit", h.ExpenseEdit)
	mux.HandleFunc("POST /expenses/{id}/delete", h.ExpenseDelete)

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
