package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite"

	"project/internal/config"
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

func hasColumn(db *sql.DB, column string) (bool, error) {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM pragma_table_info('expenses') WHERE name = ?",
		column,
	).Scan(&count)
	return count > 0, err
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		log.Fatal(err)
	}

	if err := migrate(db, "migrations/001_create_expenses.sql"); err != nil {
		log.Fatal("миграция не выполнена: ", err)
	}

	done, err := hasColumn(db, "category_id")
	if err != nil {
		log.Fatal(err)
	}
	if !done {
		if err := migrate(db, "migrations/002_create_categories.sql"); err != nil {
			log.Fatal("миграция не выполнена: ", err)
		}
	}

	done, err = hasColumn(db, "user_id")
	if err != nil {
		log.Fatal(err)
	}
	if !done {
		if err := migrate(db, "migrations/003_create_users.sql"); err != nil {
			log.Fatal("миграция не выполнена: ", err)
		}
	}

	repo := repository.NewExpenseRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	if err := sessionRepo.DeleteExpired(); err != nil {
		log.Println(err)
	}

	h := handlers.New(repo, categoryRepo, userRepo, sessionRepo, cfg.SecretKey)

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/about", h.About)
	mux.HandleFunc("/ping", h.Ping)
	mux.HandleFunc("GET /panic", h.Panic)

	mux.HandleFunc("GET /register", h.RegisterForm)
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("GET /login", h.LoginForm)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.Logout)

	mux.HandleFunc("GET /expenses", h.RequireAuth(h.ExpenseList))
	mux.HandleFunc("GET /expenses/add", h.RequireAuth(h.ExpenseForm))
	mux.HandleFunc("GET /expenses/export", h.RequireAuth(h.ExpenseExport))
	mux.HandleFunc("POST /expenses/add", h.RequireAuth(h.ExpenseAdd))

	mux.HandleFunc("GET /expenses/{id}/edit", h.RequireAuth(h.ExpenseEditForm))
	mux.HandleFunc("POST /expenses/{id}/edit", h.RequireAuth(h.ExpenseEdit))
	mux.HandleFunc("POST /expenses/{id}/delete", h.RequireAuth(h.ExpenseDelete))

	mux.HandleFunc("GET /stats", h.RequireAuth(h.StatsPage))
	mux.HandleFunc("GET /api/stats/by-category", h.RequireAuth(h.StatsByCategory))
	mux.HandleFunc("GET /api/stats/by-month", h.RequireAuth(h.StatsByMonth))

	log.Println("Сервер запущен на http://localhost:" + cfg.Port)
	handler := handlers.Logging(handlers.Recover(mux))

	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
