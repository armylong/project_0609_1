package model

import "time"

type Payment struct {
	ID              int64     `json:"id"`
	PaymentNo       string    `json:"payment_no"`
	PaymentType     string    `json:"payment_type"`
	RelatedID       int64     `json:"related_id"`
	RelatedNo       string    `json:"related_no"`
	CounterpartyType string   `json:"counterparty_type"`
	CounterpartyID   int64    `json:"counterparty_id"`
	CounterpartyName string   `json:"counterparty_name"`
	Amount          float64   `json:"amount"`
	PaymentMethod   string    `json:"payment_method"`
	Status          string    `json:"status"`
	Operator        string    `json:"operator"`
	Remark          string    `json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Receipt struct {
	ID              int64     `json:"id"`
	ReceiptNo       string    `json:"receipt_no"`
	ReceiptType     string    `json:"receipt_type"`
	RelatedID       int64     `json:"related_id"`
	RelatedNo       string    `json:"related_no"`
	CounterpartyType string   `json:"counterparty_type"`
	CounterpartyID   int64    `json:"counterparty_id"`
	CounterpartyName string   `json:"counterparty_name"`
	Amount          float64   `json:"amount"`
	ReceiptMethod   string    `json:"receipt_method"`
	Status          string    `json:"status"`
	Operator        string    `json:"operator"`
	Remark          string    `json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Account struct {
	ID           int64     `json:"id"`
	AccountType  string    `json:"account_type"`
	RelatedType  string    `json:"related_type"`
	RelatedID    int64     `json:"related_id"`
	Direction    string    `json:"direction"`
	Amount       float64   `json:"amount"`
	Balance      float64   `json:"balance"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}

type PaymentCreateRequest struct {
	PaymentType      string  `json:"payment_type" validate:"required"`
	RelatedID        int64   `json:"related_id" validate:"required"`
	RelatedNo        string  `json:"related_no"`
	CounterpartyType string  `json:"counterparty_type" validate:"required"`
	CounterpartyID   int64   `json:"counterparty_id" validate:"required"`
	CounterpartyName string  `json:"counterparty_name"`
	Amount           float64 `json:"amount" validate:"required"`
	PaymentMethod    string  `json:"payment_method"`
	Remark           string  `json:"remark"`
}

type ReceiptCreateRequest struct {
	ReceiptType      string  `json:"receipt_type" validate:"required"`
	RelatedID        int64   `json:"related_id" validate:"required"`
	RelatedNo        string  `json:"related_no"`
	CounterpartyType string  `json:"counterparty_type" validate:"required"`
	CounterpartyID   int64   `json:"counterparty_id" validate:"required"`
	CounterpartyName string  `json:"counterparty_name"`
	Amount           float64 `json:"amount" validate:"required"`
	ReceiptMethod    string  `json:"receipt_method"`
	Remark           string  `json:"remark"`
}

type PaymentListRequest struct {
	Page             int    `json:"page" form:"page"`
	PageSize         int    `json:"page_size" form:"page_size"`
	PaymentType      string `json:"payment_type" form:"payment_type"`
	CounterpartyType string `json:"counterparty_type" form:"counterparty_type"`
	CounterpartyID   int64  `json:"counterparty_id" form:"counterparty_id"`
	Status           string `json:"status" form:"status"`
	StartDate        string `json:"start_date" form:"start_date"`
	EndDate          string `json:"end_date" form:"end_date"`
}

type ReceiptListRequest struct {
	Page             int    `json:"page" form:"page"`
	PageSize         int    `json:"page_size" form:"page_size"`
	ReceiptType      string `json:"receipt_type" form:"receipt_type"`
	CounterpartyType string `json:"counterparty_type" form:"counterparty_type"`
	CounterpartyID   int64  `json:"counterparty_id" form:"counterparty_id"`
	Status           string `json:"status" form:"status"`
	StartDate        string `json:"start_date" form:"start_date"`
	EndDate          string `json:"end_date" form:"end_date"`
}

type AccountListRequest struct {
	Page        int    `json:"page" form:"page"`
	PageSize    int    `json:"page_size" form:"page_size"`
	AccountType string `json:"account_type" form:"account_type"`
	RelatedType string `json:"related_type" form:"related_type"`
	Direction   string `json:"direction" form:"direction"`
	StartDate   string `json:"start_date" form:"start_date"`
	EndDate     string `json:"end_date" form:"end_date"`
}

const (
	PaymentTypePurchase = "purchase"
	PaymentTypeExpense  = "expense"

	PaymentMethodCash     = "cash"
	PaymentMethodTransfer = "transfer"
	PaymentMethodCheck    = "check"
	PaymentMethodOther    = "other"

	PaymentStatusPending  = "pending"
	PaymentStatusPaid     = "paid"
	PaymentStatusCancelled = "cancelled"

	ReceiptTypeSales    = "sales"
	ReceiptTypeIncome   = "income"

	ReceiptMethodCash     = "cash"
	ReceiptMethodTransfer = "transfer"
	ReceiptMethodCheck    = "check"
	ReceiptMethodOther    = "other"

	ReceiptStatusPending   = "pending"
	ReceiptStatusReceived  = "received"
	ReceiptStatusCancelled = "cancelled"

	DirectionDebit  = "debit"
	DirectionCredit = "credit"

	AccountTypePayable    = "payable"
	AccountTypeReceivable = "receivable"
)
