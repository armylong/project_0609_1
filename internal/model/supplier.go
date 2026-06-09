package model

import "time"

type Supplier struct {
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
	Status      int       `json:"status"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SupplierCreateRequest struct {
	Name        string `json:"name" validate:"required"`
	Code        string `json:"code" validate:"required"`
	Contact     string `json:"contact"`
	Phone       string `json:"phone"`
	Email       string `json:"email" validate:"email"`
	Address     string `json:"address"`
	BankName    string `json:"bank_name"`
	BankAccount string `json:"bank_account"`
	TaxNumber   string `json:"tax_number"`
	Remark      string `json:"remark"`
}

type SupplierUpdateRequest struct {
	Name        string `json:"name"`
	Contact     string `json:"contact"`
	Phone       string `json:"phone"`
	Email       string `json:"email" validate:"email"`
	Address     string `json:"address"`
	BankName    string `json:"bank_name"`
	BankAccount string `json:"bank_account"`
	TaxNumber   string `json:"tax_number"`
	Status      *int   `json:"status"`
	Remark      string `json:"remark"`
}

type SupplierListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Keyword  string `json:"keyword" form:"keyword"`
	Status   *int   `json:"status" form:"status"`
}

const (
	SupplierStatusActive   = 1
	SupplierStatusDisabled = 0
)
