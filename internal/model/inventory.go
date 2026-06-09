package model

import "time"

type Inventory struct {
	ID              int64     `json:"id"`
	ProductID       int64     `json:"product_id"`
	ProductName     string    `json:"product_name,omitempty"`
	ProductCode     string    `json:"product_code,omitempty"`
	WarehouseID     int64     `json:"warehouse_id"`
	WarehouseName   string    `json:"warehouse_name,omitempty"`
	Quantity        int       `json:"quantity"`
	LockedQuantity  int       `json:"locked_quantity"`
	AvailableQty    int       `json:"available_qty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type StockMovement struct {
	ID             int64     `json:"id"`
	MovementNo     string    `json:"movement_no"`
	MovementType   string    `json:"movement_type"`
	ProductID      int64     `json:"product_id"`
	ProductName    string    `json:"product_name,omitempty"`
	WarehouseID    int64     `json:"warehouse_id"`
	WarehouseName  string    `json:"warehouse_name,omitempty"`
	Quantity       int       `json:"quantity"`
	BeforeQuantity int       `json:"before_quantity"`
	AfterQuantity  int       `json:"after_quantity"`
	ReferenceNo    string    `json:"reference_no"`
	ReferenceType  string    `json:"reference_type"`
	Operator       string    `json:"operator"`
	Remark         string    `json:"remark"`
	CreatedAt      time.Time `json:"created_at"`
}

type StockCheck struct {
	ID            int64              `json:"id"`
	CheckNo       string             `json:"check_no"`
	WarehouseID   int64              `json:"warehouse_id"`
	WarehouseName string             `json:"warehouse_name,omitempty"`
	Status        string             `json:"status"`
	Operator      string             `json:"operator"`
	Remark        string             `json:"remark"`
	Items         []StockCheckItem   `json:"items,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

type StockCheckItem struct {
	ID             int64     `json:"id"`
	CheckID        int64     `json:"check_id"`
	ProductID      int64     `json:"product_id"`
	ProductName    string    `json:"product_name,omitempty"`
	SystemQuantity int       `json:"system_quantity"`
	ActualQuantity int       `json:"actual_quantity"`
	DiffQuantity   int       `json:"diff_quantity"`
	Remark         string    `json:"remark"`
	CreatedAt      time.Time `json:"created_at"`
}

type InventoryListRequest struct {
	Page        int   `json:"page" form:"page"`
	PageSize    int   `json:"page_size" form:"page_size"`
	ProductID   int64 `json:"product_id" form:"product_id"`
	WarehouseID int64 `json:"warehouse_id" form:"warehouse_id"`
	LowStock    *bool `json:"low_stock" form:"low_stock"`
}

type StockMovementListRequest struct {
	Page         int    `json:"page" form:"page"`
	PageSize     int    `json:"page_size" form:"page_size"`
	MovementType string `json:"movement_type" form:"movement_type"`
	ProductID    int64  `json:"product_id" form:"product_id"`
	WarehouseID  int64  `json:"warehouse_id" form:"warehouse_id"`
	StartDate    string `json:"start_date" form:"start_date"`
	EndDate      string `json:"end_date" form:"end_date"`
}

type StockCheckCreateRequest struct {
	WarehouseID int64                    `json:"warehouse_id" validate:"required"`
	Remark      string                   `json:"remark"`
	Items       []StockCheckItemRequest  `json:"items" validate:"required"`
}

type StockCheckItemRequest struct {
	ProductID      int64 `json:"product_id" validate:"required"`
	ActualQuantity int   `json:"actual_quantity" validate:"required"`
	Remark         string `json:"remark"`
}

type StockCheckListRequest struct {
	Page        int    `json:"page" form:"page"`
	PageSize    int    `json:"page_size" form:"page_size"`
	WarehouseID int64  `json:"warehouse_id" form:"warehouse_id"`
	Status      string `json:"status" form:"status"`
	StartDate   string `json:"start_date" form:"start_date"`
	EndDate     string `json:"end_date" form:"end_date"`
}

const (
	MovementTypePurchaseIn    = "purchase_in"
	MovementTypePurchaseOut   = "purchase_return"
	MovementTypeSalesOut      = "sales_out"
	MovementTypeSalesIn       = "sales_return"
	MovementTypeCheckIn       = "check_in"
	MovementTypeCheckOut      = "check_out"
	MovementTypeTransferIn    = "transfer_in"
	MovementTypeTransferOut   = "transfer_out"
)

var MovementTypes = []string{
	MovementTypePurchaseIn, MovementTypePurchaseOut,
	MovementTypeSalesOut, MovementTypeSalesIn,
	MovementTypeCheckIn, MovementTypeCheckOut,
	MovementTypeTransferIn, MovementTypeTransferOut,
}

const (
	StockCheckStatusDraft     = "draft"
	StockCheckStatusCompleted = "completed"
	StockCheckStatusCancelled = "cancelled"
)
