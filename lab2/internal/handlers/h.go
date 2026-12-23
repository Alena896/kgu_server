package handlers

import (
	"fmt"
	"html/template"
	"kgu_server/internal/models"
	"kgu_server/internal/repository"
	"net/http"
	"strconv"
	"time"

	"encoding/json"

	"log"
	"strings"

	"encoding/csv"

	"golang.org/x/crypto/bcrypt"
)

type ExpenseHandler struct {
	Repo *repository.ExpenseRepository
}

func (h *ExpenseHandler) ListExpensesHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	userId, err := strconv.Atoi(cookie.Value)
	categoreParam := r.URL.Query().Get("category")
	expenses, err := h.Repo.GetAll(categoreParam, userId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl, l := template.ParseFiles("web/templates/layout.html", "web/templates/index.html")
	fmt.Println(l)
	tmpl.ExecuteTemplate(w, "layout", expenses)
}

func (h *ExpenseHandler) AddExpenseHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	if r.Method != "POST" {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	num, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil || num <= 0 {
		http.Error(w, "Сумма должна быть положительным числом", http.StatusBadRequest)
		return
	}

	dateStr := strings.TrimSpace(r.FormValue("date"))
	if _, err := time.Parse("2006-01-02", dateStr); err != nil {
		http.Error(w, "Некорректный формат даты (нужно ГГГГ-ММ-ДД)", http.StatusBadRequest)
		return
	}

	categoryInput := strings.TrimSpace(r.FormValue("name_category"))
	if categoryInput == "" {
		http.Error(w, "Категория не может быть пустой", http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	userID, _ := strconv.Atoi(cookie.Value)

	newExpense := models.Expense{
		Description: r.FormValue("description"),
		Amount:      num,
		Date:        dateStr,
		UserId:      int64(userID),
	}

	err = h.Repo.Create(&newExpense, categoryInput)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *ExpenseHandler) DeleteExpenseHandler(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	idNum, _ := strconv.Atoi(idParam)
	err := h.Repo.Delete(idNum)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *ExpenseHandler) EditExpenseHandler(w http.ResponseWriter, r *http.Request) {
	idEdit := r.FormValue("id")
	idInt, _ := strconv.Atoi(idEdit)
	var updateExpense models.Expense
	if r.Method == http.MethodPost {
		num, err := strconv.ParseFloat(r.FormValue("amount"), 64)
		if err != nil || num <= 0 {
			http.Error(w, "Сумма должна быть положительным числом", http.StatusBadRequest)
			return
		}

		dateStr := strings.TrimSpace(r.FormValue("date"))
		if _, err := time.Parse("2006-01-02", dateStr); err != nil {
			http.Error(w, "Некорректный формат даты (нужно ГГГГ-ММ-ДД)", http.StatusBadRequest)
			return
		}

		categoryInput := strings.TrimSpace(r.FormValue("name_category"))
		if categoryInput == "" {
			http.Error(w, "Категория не может быть пустой", http.StatusBadRequest)
			return
		}

		updateExpense.Id = int64(idInt)
		updateExpense.Amount = num
		updateExpense.Description = r.FormValue("description")
		updateExpense.Date = dateStr
		updateExpense.Category = categoryInput
		err = h.Repo.Update(&updateExpense)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	expense, err := h.Repo.GetById(idInt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/edit.html")
	tmpl.ExecuteTemplate(w, "layout", expense)
}

func (h *ExpenseHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.ParseFiles("web/register.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl.Execute(w, nil)
	}
	if r.Method == http.MethodPost {
		r.ParseForm()
		email := r.FormValue("email")
		password := r.FormValue("password")
		passwordUser, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		user := models.User{}
		user.Email = email
		user.PasswordHash = string(passwordUser)
		err = h.Repo.CreateUser(&user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *ExpenseHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.ParseFiles("web/login.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl.Execute(w, nil)
	}
	if r.Method == http.MethodPost {
		r.ParseForm()
		email := r.FormValue("email")
		password := r.FormValue("password")
		user, err := h.Repo.GetUserByEmail(email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cookie := http.Cookie{
			Name:    "session_user",
			Value:   strconv.Itoa(int(user.Id)),
			Path:    "/",
			Expires: time.Now().Add(24 * time.Hour),
		}
		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *ExpenseHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie := http.Cookie{
		Name:   "session_user",
		Value:  "",
		MaxAge: -1,
	}
	http.SetCookie(w, &cookie)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := r.Cookie("session_user")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *ExpenseHandler) GetCategoryStatsHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	userId, _ := strconv.Atoi(cookie.Value)
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		start = "2000-01-01"
		end = "2100-01-01"
	}
	status, err := h.Repo.GetStatusByCategory(int64(userId), start, end)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if status == nil {
		status = []models.CategoryStat{}
	}
	json.NewEncoder(w).Encode(status)
}

func (h *ExpenseHandler) GetMonthStatsHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	userId, _ := strconv.Atoi(cookie.Value)
	status, err := h.Repo.GetStatsByMonth(int64(userId))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if status == nil {
		status = []models.MonthStat{}
	}
	json.NewEncoder(w).Encode(status)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[%s] %s — %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func (h *ExpenseHandler) ExportCSVHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	userID, _ := strconv.Atoi(cookie.Value)

	expenses, err := h.Repo.GetAll("", userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"expenses.csv\"")
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"ID", "Дата", "Категория", "Сумма", "Описание"})
	for _, exp := range expenses {
		writer.Write([]string{
			strconv.FormatInt(exp.Id, 10),
			exp.Date,
			exp.Category,
			fmt.Sprintf("%.2f", exp.Amount),
			exp.Description,
		})
	}
}
