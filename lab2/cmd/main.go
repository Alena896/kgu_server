package main

import (
	"database/sql"
	"fmt"
	"kgu_server/internal/handlers"
	"kgu_server/internal/repository"
	"net/http"

	_ "modernc.org/sqlite"
)

func aboutHandler(conclusion http.ResponseWriter, input *http.Request) {
	if input.Method != "GET" {
		http.Error(conclusion, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	} else {
		fmt.Fprintf(conclusion, "Проект: Основы Go и HTTP-сервера")
	}
}

func main() {
	db, err := sql.Open("sqlite", "expenses.db")
	db.Exec(`CREATE TABLE IF NOT EXISTS categories (id INTEGER PRIMARY KEY AUTOINCREMENT, 
                                    name_category VARCHAR(50));`)
	db.Exec(`CREATE TABLE IF NOT EXISTS expenses (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, 
                                amount INTEGER, description VARCHAR(50), date DATE, 
                                category_id INTEGER REFERENCES categories(id));`)
	db.Exec(`INSERT INTO categories (name_category) VALUES ('холодильник');`)
	db.Exec(`CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY AUTOINCREMENT,
                                email VARCHAR(100) UNIQUE NOT NULL, password_hash TEXT NOT NULL)`)
	if err != nil {
		panic(err)
	}
	repo := repository.NewExpenseRepository(db)
	h := &handlers.ExpenseHandler{Repo: repo}
	http.HandleFunc("/about", aboutHandler)
	http.Handle("/", handlers.AuthMiddleware((http.HandlerFunc(h.ListExpensesHandler))))
	http.Handle("/api/stats/categories", handlers.AuthMiddleware((http.HandlerFunc(h.GetCategoryStatsHandler))))
	http.Handle("/api/stats/months", handlers.AuthMiddleware((http.HandlerFunc(h.GetMonthStatsHandler))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	http.HandleFunc("/register", h.Register)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/add", h.AddExpenseHandler)
	http.HandleFunc("/delete", h.DeleteExpenseHandler)
	http.HandleFunc("/edit", h.EditExpenseHandler)
	http.HandleFunc("/export/csv", h.ExportCSVHandler)
	http.ListenAndServe(":8080", handlers.LoggingMiddleware(http.DefaultServeMux))

}
