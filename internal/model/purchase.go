package model

import "time"

type PurchaseOrder struct {
	ID             int64                  `json:"id"`
	OrderNo        string                 `json:"order_no"`
	SupplierID     int64                  `json:"supplier_id"`
	SupplierName   string                 `json:"supplier_name,omitempty"`
	WarehouseID    int64                  `json:"warehouse_id"`
	WarehouseName  string                 `json:"warehouse_name,omitempty"`
	TotalAmount    float64                `json:"total_amount"`
	DiscountAmount float64                `json:"discount_amount"`
	PayAmount      float64                `json:"pay_amount"`
	Status         string                 `json:"status"`
	Operator       string                 `json:"operator"`
	Remark         string                 `json:"remark"`
	Items          []PurchaseOrderItem    `json:"items,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type PurchaseOrderItem struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	ProductID int64     `json:"product_id"`
	ProductName string  `json:"product_name,omitempty"`
	ProductCode string  `json:"product_code,omitempty"`
	Quantity  int       `json:"quantity"`
	UnitPrice float64   `json:"unit_price"`
	Amount    float64   `json:"amount"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
}

type PurchaseOrderCreateRequest struct {
	SupplierID     int64                        `json:"supplier_id" validate:"required"`
	WarehouseID    int64                        `json:"warehouse_id" validate:"required"`
	DiscountAmount float64                      `json:"discount_amount"`
	Remark         string                       `json:"remark"`
	Items          []PurchaseOrderItemRequest   `json:"items" validate:"required"`
}

type PurchaseOrderItemRequest struct {
	ProductID int64   `json:"product_id" validate:"required"`
	Quantity  int     `json:"quantity" validate:"required"`
	UnitPrice float64 `json:"unit_price"`
	Remark    string  `json:"remark"`
}

type PurchaseOrderListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	OrderNo    string `json:"order_no" form:"order_no"`
	SupplierID int64  `json:"supplier_id" form:"supplier_id"`
	Status     string `json:"status" form:"status"`
	StartDate  string `json:"start_date" form:"start_date"`
	EndDate    string `json:"end_date" form:"end_date"`
}

type PurchaseReturn struct {
	ID             int64                   `json:"id"`
	ReturnNo       string                  `json:"return_no"`
	OrderID        int64                   `json:"order_id"`
	OrderNo        string                  `json:"order_no,omitempty"`
	SupplierID     int64                   `json:"supplier_id"`
	SupplierName   string                  `json:"supplier_name,omitempty"`
	WarehouseID    int64                   `json:"warehouse_id"`
	WarehouseName  string                  `json:"warehouse_name,omitempty"`
	TotalAmount    float64                 `json:"total_amount"`
	Status         string                  `json:"status"`
	Operator       string                  `json:"operator"`
	Remark         string                  `json:"remark"`
	Items          []PurchaseReturnItem    `json:"items,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

type PurchaseReturnItem struct {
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

type PurchaseReturnCreateRequest struct {
	OrderID int64                       `json:"order_id" validate:"required"`
	Remark  string                      `json:"remark"`
	Items   []PurchaseReturnItemRequest `json:"items" validate:"required"`
}

type PurchaseReturnItemRequest struct {
	ProductID int64   `json:"product_id" validate:"required"`
	Quantity  int     `json:"quantity" validate:"required"`
	UnitPrice float64 `json:"unit_price"`
	Remark    string  `json:"remark"`
}

type PurchaseReturnListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	ReturnNo   string `json:"return_no" form:"return_no"`
	SupplierID int64  `json:"supplier_id" form:"supplier_id"`
	Status     string `json:"status" form:"status"`
	StartDate  string `json:"start_date" form:"start_date"`
	EndDate    string `json:"end_date" form:"end_date"`
}

const (
	PurchaseStatusDraft     = "draft"
	PurchaseStatusPending   = "pending"
	PurchaseStatusApproved  = "approved"
	PurchaseStatusCompleted = "completed"
	PurchaseStatusCancelled = "cancelled"
)

var PurchaseStatuses = []string{PurchaseStatusDraft, PurchaseStatusPending, PurchaseStatusApproved, PurchaseStatusCompleted, PurchaseStatusCancelled}
