package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type SalesOrderRepository struct {
	db *sql.DB
}

func NewSalesOrderRepository(db *sql.DB) *SalesOrderRepository {
	return &SalesOrderRepository{db: db}
}

func (r *SalesOrderRepository) Create(order *model.SalesOrder) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO sales_orders (order_no, customer_id, warehouse_id, total_amount, discount_amount, pay_amount, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, order.OrderNo, order.CustomerID, order.WarehouseID, order.TotalAmount, order.DiscountAmount, order.PayAmount, order.Status, order.Operator, order.Remark)
	if err != nil {
		return fmt.Errorf("create sales order failed: %w", err)
	}
	orderID, _ := result.LastInsertId()
	order.ID = orderID

	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = orderID
		itemQuery := `INSERT INTO sales_order_items (order_id, product_id, quantity, unit_price, amount, remark) VALUES (?, ?, ?, ?, ?, ?)`
		itemResult, err := tx.Exec(itemQuery, item.OrderID, item.ProductID, item.Quantity, item.UnitPrice, item.Amount, item.Remark)
		if err != nil {
			return fmt.Errorf("create sales order item failed: %w", err)
		}
		itemID, _ := itemResult.LastInsertId()
		item.ID = itemID
	}

	return tx.Commit()
}

func (r *SalesOrderRepository) GetByID(id int64) (*model.SalesOrder, error) {
	query := `SELECT so.id, so.order_no, so.customer_id, COALESCE(c.name,'') as customer_name, so.warehouse_id, COALESCE(w.name,'') as warehouse_name, so.total_amount, so.discount_amount, so.pay_amount, so.status, so.operator, so.remark, so.created_at, so.updated_at FROM sales_orders so LEFT JOIN customers c ON so.customer_id = c.id LEFT JOIN warehouses w ON so.warehouse_id = w.id WHERE so.id = ?`
	var order model.SalesOrder
	err := r.db.QueryRow(query, id).Scan(&order.ID, &order.OrderNo, &order.CustomerID, &order.CustomerName, &order.WarehouseID, &order.WarehouseName, &order.TotalAmount, &order.DiscountAmount, &order.PayAmount, &order.Status, &order.Operator, &order.Remark, &order.CreatedAt, &order.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get sales order by id failed: %w", err)
	}

	items, err := r.GetItemsByOrderID(id)
	if err != nil {
		return &order, err
	}
	order.Items = items
	return &order, nil
}

func (r *SalesOrderRepository) GetItemsByOrderID(orderID int64) ([]model.SalesOrderItem, error) {
	query := `SELECT soi.id, soi.order_id, soi.product_id, COALESCE(p.name,'') as product_name, COALESCE(p.code,'') as product_code, soi.quantity, soi.unit_price, soi.amount, soi.remark, soi.created_at FROM sales_order_items soi LEFT JOIN products p ON soi.product_id = p.id WHERE soi.order_id = ?`
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.SalesOrderItem
	for rows.Next() {
		var item model.SalesOrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.ProductCode, &item.Quantity, &item.UnitPrice, &item.Amount, &item.Remark, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *SalesOrderRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE sales_orders SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *SalesOrderRepository) List(req *model.SalesOrderListRequest) ([]model.SalesOrder, int64, error) {
	var conditions []string
	var args []interface{}

	if req.OrderNo != "" {
		conditions = append(conditions, "so.order_no LIKE ?")
		args = append(args, "%"+req.OrderNo+"%")
	}
	if req.CustomerID > 0 {
		conditions = append(conditions, "so.customer_id = ?")
		args = append(args, req.CustomerID)
	}
	if req.Status != "" {
		conditions = append(conditions, "so.status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "so.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "so.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM sales_orders so %s", whereClause)
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf("SELECT so.id, so.order_no, so.customer_id, COALESCE(c.name,'') as customer_name, so.warehouse_id, COALESCE(w.name,'') as warehouse_name, so.total_amount, so.discount_amount, so.pay_amount, so.status, so.operator, so.remark, so.created_at, so.updated_at FROM sales_orders so LEFT JOIN customers c ON so.customer_id = c.id LEFT JOIN warehouses w ON so.warehouse_id = w.id %s ORDER BY so.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.SalesOrder
	for rows.Next() {
		var order model.SalesOrder
		if err := rows.Scan(&order.ID, &order.OrderNo, &order.CustomerID, &order.CustomerName, &order.WarehouseID, &order.WarehouseName, &order.TotalAmount, &order.DiscountAmount, &order.PayAmount, &order.Status, &order.Operator, &order.Remark, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}
	return orders, total, nil
}

func (r *SalesOrderRepository) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM sales_order_items WHERE order_id = ?", id)
	if err != nil {
		return err
	}
	_, err = tx.Exec("DELETE FROM sales_orders WHERE id = ?", id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

type SalesReturnRepository struct {
	db *sql.DB
}

func NewSalesReturnRepository(db *sql.DB) *SalesReturnRepository {
	return &SalesReturnRepository{db: db}
}

func (r *SalesReturnRepository) Create(ret *model.SalesReturn) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO sales_returns (return_no, order_id, customer_id, warehouse_id, total_amount, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, ret.ReturnNo, ret.OrderID, ret.CustomerID, ret.WarehouseID, ret.TotalAmount, ret.Status, ret.Operator, ret.Remark)
	if err != nil {
		return fmt.Errorf("create sales return failed: %w", err)
	}
	retID, _ := result.LastInsertId()
	ret.ID = retID

	for i := range ret.Items {
		item := &ret.Items[i]
		item.ReturnID = retID
		itemQuery := `INSERT INTO sales_return_items (return_id, product_id, quantity, unit_price, amount, remark) VALUES (?, ?, ?, ?, ?, ?)`
		itemResult, err := tx.Exec(itemQuery, item.ReturnID, item.ProductID, item.Quantity, item.UnitPrice, item.Amount, item.Remark)
		if err != nil {
			return fmt.Errorf("create sales return item failed: %w", err)
		}
		itemID, _ := itemResult.LastInsertId()
		item.ID = itemID
	}

	return tx.Commit()
}

func (r *SalesReturnRepository) GetByID(id int64) (*model.SalesReturn, error) {
	query := `SELECT sr.id, sr.return_no, sr.order_id, COALESCE(so.order_no,''), sr.customer_id, COALESCE(c.name,''), sr.warehouse_id, COALESCE(w.name,''), sr.total_amount, sr.status, sr.operator, sr.remark, sr.created_at, sr.updated_at FROM sales_returns sr LEFT JOIN sales_orders so ON sr.order_id = so.id LEFT JOIN customers c ON sr.customer_id = c.id LEFT JOIN warehouses w ON sr.warehouse_id = w.id WHERE sr.id = ?`
	var ret model.SalesReturn
	err := r.db.QueryRow(query, id).Scan(&ret.ID, &ret.ReturnNo, &ret.OrderID, &ret.OrderNo, &ret.CustomerID, &ret.CustomerName, &ret.WarehouseID, &ret.WarehouseName, &ret.TotalAmount, &ret.Status, &ret.Operator, &ret.Remark, &ret.CreatedAt, &ret.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get sales return by id failed: %w", err)
	}

	itemsQuery := `SELECT sri.id, sri.return_id, sri.product_id, COALESCE(p.name,''), sri.quantity, sri.unit_price, sri.amount, sri.remark, sri.created_at FROM sales_return_items sri LEFT JOIN products p ON sri.product_id = p.id WHERE sri.return_id = ?`
	rows, err := r.db.Query(itemsQuery, id)
	if err != nil {
		return &ret, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.SalesReturnItem
		if err := rows.Scan(&item.ID, &item.ReturnID, &item.ProductID, &item.ProductName, &item.Quantity, &item.UnitPrice, &item.Amount, &item.Remark, &item.CreatedAt); err != nil {
			return &ret, err
		}
		ret.Items = append(ret.Items, item)
	}
	return &ret, nil
}

func (r *SalesReturnRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE sales_returns SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *SalesReturnRepository) List(req *model.SalesReturnListRequest) ([]model.SalesReturn, int64, error) {
	var conditions []string
	var args []interface{}

	if req.ReturnNo != "" {
		conditions = append(conditions, "sr.return_no LIKE ?")
		args = append(args, "%"+req.ReturnNo+"%")
	}
	if req.CustomerID > 0 {
		conditions = append(conditions, "sr.customer_id = ?")
		args = append(args, req.CustomerID)
	}
	if req.Status != "" {
		conditions = append(conditions, "sr.status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "sr.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "sr.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM sales_returns sr %s", whereClause)
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf("SELECT sr.id, sr.return_no, sr.order_id, COALESCE(so.order_no,''), sr.customer_id, COALESCE(c.name,''), sr.warehouse_id, COALESCE(w.name,''), sr.total_amount, sr.status, sr.operator, sr.remark, sr.created_at, sr.updated_at FROM sales_returns sr LEFT JOIN sales_orders so ON sr.order_id = so.id LEFT JOIN customers c ON sr.customer_id = c.id LEFT JOIN warehouses w ON sr.warehouse_id = w.id %s ORDER BY sr.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var returns []model.SalesReturn
	for rows.Next() {
		var ret model.SalesReturn
		if err := rows.Scan(&ret.ID, &ret.ReturnNo, &ret.OrderID, &ret.OrderNo, &ret.CustomerID, &ret.CustomerName, &ret.WarehouseID, &ret.WarehouseName, &ret.TotalAmount, &ret.Status, &ret.Operator, &ret.Remark, &ret.CreatedAt, &ret.UpdatedAt); err != nil {
			return nil, 0, err
		}
		returns = append(returns, ret)
	}
	return returns, total, nil
}
