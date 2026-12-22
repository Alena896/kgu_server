package models

type Expense struct {
	Id          int64
	UserId      int64
	Amount      float64
	Description string
	Date        string
	Category    string
	CategoryId  int64
	Action      string
}

type User struct {
	Id           int64
	Email        string
	PasswordHash string
}

type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type MonthStat struct {
	Month string  `json:"month"`
	Summ  float64 `json:"summ"`
}
