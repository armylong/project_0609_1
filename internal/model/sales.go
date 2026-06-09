package model

import "time"

type SalesOrder struct {
	ID             int64               `json:"id"`
	OrderNo        string              `json:"order_no"`
	CustomerID     int64               `json:"customer_id"`
	CustomerName   string              `json:"customer_name,omitempty"`
	WarehouseID    int64               `json:"warehouse_id"`
	WarehouseName  string              `json:"warehouse_name,omitempty"`
	TotalAmount    float64             `json:"total_amount"`
	DiscountAmount float64             `json:"discount_amount"`
	PayAmount      float64             `json:"pay_amount"`
	Status         string              `json:"status"`
	Operator       string              `json:"operator"`
	Remark         string              `json:"remark"`
	Items          []SalesOrderItem    `json:"items,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type SalesOrderItem struct {
	ID           int64     `json:"id"`
	OrderID      int64     `json:"order_id"`
	ProductID    int64     `json:"product_id"`
	ProductName  string    `json:"product_name,omitempty"`
	ProductCode  string    `json:"product_code,omitempty"`
	Quantity     int       `json:"quantity"`
	UnitPrice    float64   `json:"unit_price"`
	Amount       float64   `json:"amount"`
	Remark       string    `json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
}

type SalesOrderCreateRequest struct {
	CustomerID     int64                     `json:"customer_id" validate:"required"`
	WarehouseID    int64                     `json:"warehouse_id" validate:"required"`
	DiscountAmount float64                   `json:"discount_amount"`
	Remark         string                    `json:"remark"`
	Items          []SalesOrderItemRequest   `json:"items" validate:"required"`
}

type SalesOrderItemRequest struct {
	ProductID int64   `json:"product_id" validate:"required"`
	Quantity  int     `json:"quantity" validate:"required"`
	UnitPrice float64 `json:"unit_price"`
	Remark    string  `json:"remark"`
}

type SalesOrderListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	OrderNo    string `json:"order_no" form:"order_no"`
	CustomerID int64  `json:"customer_id" form:"customer_id"`
	Status     string `json:"status" form:"status"`
	StartDate  string `json:"start_date" form:"start_date"`
	EndDate    string `json:"end_date" form:"end_date"`
}

type SalesReturn struct {
	ID             int64                `json:"id"`
	ReturnNo       string               `json:"return_no"`
	OrderID        int64                `json:"order_id"`
	OrderNo        string               `json:"order_no,omitempty"`
	CustomerID     int64                `json:"customer_id"`
	CustomerName   string               `json:"customer_name,omitempty"`
	WarehouseID    int64                `json:"warehouse_id"`
	WarehouseName  string               `json:"warehouse_name,omitempty"`
	TotalAmount    float64              `json:"total_amount"`
	Status         string               `json:"status"`
	Operator       string               `json:"operator"`
	Remark         string               `json:"remark"`
	Items          []SalesReturnItem    `json:"items,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

type SalesReturnItem struct {
	ID          int64     `json:"id"`
	ReturnID    int64     `json:"return_id"`
	ProductID   int64     `json:"product_id"`
	ProductName string    `json:"product_name,omitempty"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	Amount      float64   `json:"amount"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"created_at"`
}

type SalesReturnCreateRequest struct {
	OrderID int64                      `json:"order_id" validate:"required"`
	Remark  string                     `json:"remark"`
	Items   []SalesReturnItemRequest   `json:"items" validate:"required"`
}

type SalesReturnItemRequest struct {
	ProductID int64   `json:"product_id" validate:"required"`
	Quantity  int     `json:"quantity" validate:"required"`
	UnitPrice float64 `json:"unit_price"`
	Remark    string  `json:"remark"`
}

type SalesReturnListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	ReturnNo   string `json:"return_no" form:"return_no"`
	CustomerID int64  `json:"customer_id" form:"customer_id"`
	Status     string `json:"status" form:"status"`
	StartDate  string `json:"start_date" form:"start_date"`
	EndDate    string `json:"end_date" form:"end_date"`
}

const (
	SalesStatusDraft     = "draft"
	SalesStatusPending   = "pending"
	SalesStatusApproved  = "approved"
	SalesStatusShipped   = "shipped"
	SalesStatusCompleted = "completed"
	SalesStatusCancelled = "cancelled"
)

var SalesStatuses = []string{SalesStatusDraft, SalesStatusPending, SalesStatusApproved, SalesStatusShipped, SalesStatusCompleted, SalesStatusCancelled}
