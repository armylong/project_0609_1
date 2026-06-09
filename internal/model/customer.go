package model

import "time"

type Customer struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Contact     string    `json:"contact"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Address     string    `json:"address"`
	BankName    string    `json:"bank_name"`
	BankAccount string    `json:"bank_account"`
	TaxNumber   string    `json:"tax_number"`
	Level       string    `json:"level"`
	CreditLimit float64   `json:"credit_limit"`
	Status      int       `json:"status"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CustomerCreateRequest struct {
	Name        string  `json:"name" validate:"required"`
	Code        string  `json:"code" validate:"required"`
	Contact     string  `json:"contact"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email" validate:"email"`
	Address     string  `json:"address"`
	BankName    string  `json:"bank_name"`
	BankAccount string  `json:"bank_account"`
	TaxNumber   string  `json:"tax_number"`
	Level       string  `json:"level"`
	CreditLimit float64 `json:"credit_limit"`
	Remark      string  `json:"remark"`
}

type CustomerUpdateRequest struct {
	Name        string  `json:"name"`
	Contact     string  `json:"contact"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email" validate:"email"`
	Address     string  `json:"address"`
	BankName    string  `json:"bank_name"`
	BankAccount string  `json:"bank_account"`
	TaxNumber   string  `json:"tax_number"`
	Level       string  `json:"level"`
	CreditLimit float64 `json:"credit_limit"`
	Status      *int    `json:"status"`
	Remark      string  `json:"remark"`
}

type CustomerListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Keyword  string `json:"keyword" form:"keyword"`
	Level    string `json:"level" form:"level"`
	Status   *int   `json:"status" form:"status"`
}

const (
	CustomerStatusActive   = 1
	CustomerStatusDisabled = 0
)

const (
	CustomerLevelNormal  = "normal"
	CustomerLevelSilver  = "silver"
	CustomerLevelGold    = "gold"
	CustomerLevelDiamond = "diamond"
)

var CustomerLevels = []string{CustomerLevelNormal, CustomerLevelSilver, CustomerLevelGold, CustomerLevelDiamond}
