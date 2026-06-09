package service

import (
	"database/sql"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
)

type ReportService struct {
	db             *sql.DB
	productRepo    *repository.ProductRepository
	supplierRepo   *repository.SupplierRepository
	customerRepo   *repository.CustomerRepository
	inventoryRepo  *repository.InventoryRepository
	salesOrderRepo *repository.SalesOrderRepository
	purchaseOrderRepo *repository.PurchaseOrderRepository
}

func NewReportService(
	db *sql.DB,
	productRepo *repository.ProductRepository,
	supplierRepo *repository.SupplierRepository,
	customerRepo *repository.CustomerRepository,
	inventoryRepo *repository.InventoryRepository,
	salesOrderRepo *repository.SalesOrderRepository,
	purchaseOrderRepo *repository.PurchaseOrderRepository,
) *ReportService {
	return &ReportService{
		db:             db,
		productRepo:    productRepo,
		supplierRepo:   supplierRepo,
		customerRepo:   customerRepo,
		inventoryRepo:  inventoryRepo,
		salesOrderRepo: salesOrderRepo,
		purchaseOrderRepo: purchaseOrderRepo,
	}
}

func (s *ReportService) GetDashboard() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	s.db.QueryRow("SELECT COUNT(*) FROM products WHERE status=1").Scan(&stats.TotalProducts)
	s.db.QueryRow("SELECT COUNT(*) FROM suppliers WHERE status=1").Scan(&stats.TotalSuppliers)
	s.db.QueryRow("SELECT COUNT(*) FROM customers WHERE status=1").Scan(&stats.TotalCustomers)
	s.db.QueryRow("SELECT COALESCE(SUM(pay_amount),0) FROM sales_orders WHERE status='completed' AND DATE(created_at)=DATE('now')").Scan(&stats.TodaySales)
	s.db.QueryRow("SELECT COALESCE(SUM(pay_amount),0) FROM purchase_orders WHERE status='completed' AND DATE(created_at)=DATE('now')").Scan(&stats.TodayPurchases)
	s.db.QueryRow("SELECT COALESCE(SUM(pay_amount),0) FROM sales_orders WHERE status='completed' AND strftime('%Y-%m',created_at)=strftime('%Y-%m','now')").Scan(&stats.MonthSales)
	s.db.QueryRow("SELECT COALESCE(SUM(pay_amount),0) FROM purchase_orders WHERE status='completed' AND strftime('%Y-%m',created_at)=strftime('%Y-%m','now')").Scan(&stats.MonthPurchases)
	s.db.QueryRow("SELECT COUNT(*) FROM inventory i INNER JOIN products p ON i.product_id=p.id WHERE i.quantity <= p.min_stock").Scan(&stats.LowStockCount)
	s.db.QueryRow("SELECT COUNT(*) FROM sales_orders WHERE status IN ('draft','pending','approved')").Scan(&stats.PendingOrders)

	return stats, nil
}

func (s *ReportService) GetSalesReport(req *model.ReportRequest) ([]model.SalesReport, error) {
	query := `SELECT DATE(created_at) as date, COUNT(*) as order_count, COALESCE(SUM(total_amount),0), COALESCE(SUM(discount_amount),0), COALESCE(SUM(pay_amount),0) FROM sales_orders WHERE status='completed'`
	var args []interface{}

	if req.StartDate != "" {
		query += " AND DATE(created_at) >= ?"
		args = append(args, req.StartDate)
	}
	if req.EndDate != "" {
		query += " AND DATE(created_at) <= ?"
		args = append(args, req.EndDate)
	}

	groupBy := "DATE(created_at)"
	if req.GroupBy == "month" {
		groupBy = "strftime('%Y-%m',created_at)"
	} else if req.GroupBy == "year" {
		groupBy = "strftime('%Y',created_at)"
	}
	query += " GROUP BY " + groupBy + " ORDER BY " + groupBy

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.SalesReport
	for rows.Next() {
		var r model.SalesReport
		if err := rows.Scan(&r.Date, &r.OrderCount, &r.TotalAmount, &r.DiscountAmount, &r.PayAmount); err != nil {
			return nil, err
		}
		r.NetAmount = r.PayAmount

		returnQuery := `SELECT COUNT(*), COALESCE(SUM(total_amount),0) FROM sales_returns WHERE DATE(created_at) = ? AND status='completed'`
		s.db.QueryRow(returnQuery, r.Date).Scan(&r.ReturnCount, &r.ReturnAmount)
		r.NetAmount = r.PayAmount - r.ReturnAmount

		reports = append(reports, r)
	}
	return reports, nil
}

func (s *ReportService) GetPurchaseReport(req *model.ReportRequest) ([]model.PurchaseReport, error) {
	query := `SELECT DATE(created_at) as date, COUNT(*) as order_count, COALESCE(SUM(total_amount),0), COALESCE(SUM(discount_amount),0), COALESCE(SUM(pay_amount),0) FROM purchase_orders WHERE status='completed'`
	var args []interface{}

	if req.StartDate != "" {
		query += " AND DATE(created_at) >= ?"
		args = append(args, req.StartDate)
	}
	if req.EndDate != "" {
		query += " AND DATE(created_at) <= ?"
		args = append(args, req.EndDate)
	}

	groupBy := "DATE(created_at)"
	if req.GroupBy == "month" {
		groupBy = "strftime('%Y-%m',created_at)"
	} else if req.GroupBy == "year" {
		groupBy = "strftime('%Y',created_at)"
	}
	query += " GROUP BY " + groupBy + " ORDER BY " + groupBy

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.PurchaseReport
	for rows.Next() {
		var r model.PurchaseReport
		if err := rows.Scan(&r.Date, &r.OrderCount, &r.TotalAmount, &r.DiscountAmount, &r.PayAmount); err != nil {
			return nil, err
		}
		r.NetAmount = r.PayAmount

		returnQuery := `SELECT COUNT(*), COALESCE(SUM(total_amount),0) FROM purchase_returns WHERE DATE(created_at) = ? AND status='completed'`
		s.db.QueryRow(returnQuery, r.Date).Scan(&r.ReturnCount, &r.ReturnAmount)
		r.NetAmount = r.PayAmount - r.ReturnAmount

		reports = append(reports, r)
	}
	return reports, nil
}

func (s *ReportService) GetInventoryReport() ([]model.InventoryReport, error) {
	query := `SELECT p.id, p.name, p.code, COALESCE(pc.name,''), COALESCE(SUM(i.quantity),0), COALESCE(SUM(i.quantity * p.purchase_price),0), COUNT(DISTINCT i.warehouse_id) FROM products p LEFT JOIN product_categories pc ON p.category_id = pc.id LEFT JOIN inventory i ON p.id = i.product_id WHERE p.status=1 GROUP BY p.id ORDER BY p.id`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []model.InventoryReport
	for rows.Next() {
		var r model.InventoryReport
		if err := rows.Scan(&r.ProductID, &r.ProductName, &r.ProductCode, &r.CategoryName, &r.TotalQuantity, &r.TotalValue, &r.WarehouseCount); err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, nil
}
