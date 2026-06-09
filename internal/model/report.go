package model

import "time"

type OperationLog struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	Module    string    `json:"module"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	IP        string    `json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type OperationLogListRequest struct {
	Page      int    `json:"page" form:"page"`
	PageSize  int    `json:"page_size" form:"page_size"`
	UserID    int64  `json:"user_id" form:"user_id"`
	Module    string `json:"module" form:"module"`
	StartDate string `json:"start_date" form:"start_date"`
	EndDate   string `json:"end_date" form:"end_date"`
}

type SalesReport struct {
	Date          string  `json:"date"`
	OrderCount    int     `json:"order_count"`
	TotalAmount   float64 `json:"total_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	PayAmount     float64 `json:"pay_amount"`
	ReturnCount   int     `json:"return_count"`
	ReturnAmount  float64 `json:"return_amount"`
	NetAmount     float64 `json:"net_amount"`
}

type PurchaseReport struct {
	Date          string  `json:"date"`
	OrderCount    int     `json:"order_count"`
	TotalAmount   float64 `json:"total_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	PayAmount     float64 `json:"pay_amount"`
	ReturnCount   int     `json:"return_count"`
	ReturnAmount  float64 `json:"return_amount"`
	NetAmount     float64 `json:"net_amount"`
}

type InventoryReport struct {
	ProductID      int64   `json:"product_id"`
	ProductName    string  `json:"product_name"`
	ProductCode    string  `json:"product_code"`
	CategoryName   string  `json:"category_name"`
	TotalQuantity  int     `json:"total_quantity"`
	TotalValue     float64 `json:"total_value"`
	WarehouseCount int     `json:"warehouse_count"`
}

type FinanceReport struct {
	TotalPayable     float64 `json:"total_payable"`
	TotalReceivable  float64 `json:"total_receivable"`
	TotalPaid        float64 `json:"total_paid"`
	TotalReceived    float64 `json:"total_received"`
	PendingPayable   float64 `json:"pending_payable"`
	PendingReceivable float64 `json:"pending_receivable"`
}

type DashboardStats struct {
	TotalProducts   int64   `json:"total_products"`
	TotalSuppliers  int64   `json:"total_suppliers"`
	TotalCustomers  int64   `json:"total_customers"`
	TodaySales      float64 `json:"today_sales"`
	TodayPurchases  float64 `json:"today_purchases"`
	MonthSales      float64 `json:"month_sales"`
	MonthPurchases  float64 `json:"month_purchases"`
	LowStockCount   int64   `json:"low_stock_count"`
	PendingOrders   int64   `json:"pending_orders"`
}

type ReportRequest struct {
	Type      string `json:"type" form:"type"`
	StartDate string `json:"start_date" form:"start_date"`
	EndDate   string `json:"end_date" form:"end_date"`
	GroupBy   string `json:"group_by" form:"group_by"`
}

type NumberRule struct {
	ID          int64     `json:"id"`
	Prefix      string    `json:"prefix"`
	CurrentValue int       `json:"current_value"`
	DateFormat  string    `json:"date_format"`
	ResetRule   string    `json:"reset_rule"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
