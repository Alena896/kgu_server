package repository

import (
	"database/sql"
	"kgu_server/internal/models"
)

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) GetAll(category string, userId int) ([]models.Expense, error) {
	var expenses []models.Expense
	rows, err := r.db.Query(`SELECT expenses.id, expenses.amount, expenses.description, expenses.date, categories.name_category 
							FROM expenses INNER JOIN categories ON expenses.category_id = categories.id WHERE user_id = ?`, userId)
	if category != "" {
		rows, err = r.db.Query(`SELECT expenses.id, expenses.amount, expenses.description, expenses.date, categories.name_category 
		FROM expenses INNER JOIN categories ON expenses.category_id = categories.id WHERE categories.name_category = ? and user_id = ?`, category, userId)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e models.Expense
		err = rows.Scan(&e.Id, &e.Amount, &e.Description, &e.Date, &e.Category)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *ExpenseRepository) Create(expense *models.Expense, category string) error {
	var catId int
	err := r.db.QueryRow("SELECT id FROM categories WHERE name_category = ?", category).Scan(&catId)
	if err == sql.ErrNoRows {
		res, _ := r.db.Exec("INSERT INTO categories (name_category) VALUES (?)", category)
		insertId, _ := res.LastInsertId()
		catId = int(insertId)
	}
	_, err = r.db.Exec("INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)",
		expense.Amount, expense.Description, expense.Date, catId, expense.UserId)
	if err != nil {
		return err
	} else {
		return nil
	}
}

func (r *ExpenseRepository) GetById(id int) (*models.Expense, error) {
	var e models.Expense
	err := r.db.QueryRow("SELECT id, amount, description, date FROM expenses WHERE id = ?", id).
		Scan(&e.Id, &e.Amount, &e.Description, &e.Date)
	if err != nil {
		return nil, err
	} else {
		return &e, nil
	}
}

func (r *ExpenseRepository) Update(expense *models.Expense) error {
	var ctgrId int64
	err := r.db.QueryRow("SELECT id FROM categories WHERE name_category = ?", expense.Category).Scan(&ctgrId)
	if err == sql.ErrNoRows {
		res, _ := r.db.Exec("INSERT INTO categories (name_category) VALUES (?)", expense.Category)
		ctgrId, _ = res.LastInsertId()
	}
	_, err = r.db.Exec("UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ?",
		expense.Amount, expense.Description, expense.Date, ctgrId, expense.Id)
	return err
}

func (r *ExpenseRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM expenses WHERE id = ?", id)
	return err
}

func (r *ExpenseRepository) GetStatusByCategory(userId int64, startDate string, endDate string) ([]models.CategoryStat, error) {
	var stats []models.CategoryStat
	rows, err := r.db.Query(`SELECT categories.name_category, SUM(expenses.amount) FROM 
				expenses INNER JOIN categories ON expenses.category_id = categories.id WHERE 
				user_id = ? AND DATE(date) BETWEEN ? AND ? GROUP BY categories.name_category`, userId, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item models.CategoryStat
		rows.Scan(&item.Category, &item.Total)
		stats = append(stats, item)
	}
	return stats, nil
}

func (r *ExpenseRepository) GetStatsByMonth(userId int64) ([]models.MonthStat, error) {
	var stats []models.MonthStat
	rows, err := r.db.Query(`SELECT strftime('%Y-%m', date), SUM(amount) FROM 
				expenses WHERE expenses.user_id = ? GROUP BY strftime('%Y-%m', date)`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it models.MonthStat
		rows.Scan(&it.Month, &it.Summ)
		stats = append(stats, it)
	}
	return stats, nil
}
