package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type PurchaseOrderRepository struct {
	db *sql.DB
}

func NewPurchaseOrderRepository(db *sql.DB) *PurchaseOrderRepository {
	return &PurchaseOrderRepository{db: db}
}

func (r *PurchaseOrderRepository) Create(order *model.PurchaseOrder) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO purchase_orders (order_no, supplier_id, warehouse_id, total_amount, discount_amount, pay_amount, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, order.OrderNo, order.SupplierID, order.WarehouseID, order.TotalAmount, order.DiscountAmount, order.PayAmount, order.Status, order.Operator, order.Remark)
	if err != nil {
		return fmt.Errorf("create purchase order failed: %w", err)
	}
	orderID, _ := result.LastInsertId()
	order.ID = orderID

	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = orderID
		itemQuery := `INSERT INTO purchase_order_items (order_id, product_id, quantity, unit_price, amount, remark) VALUES (?, ?, ?, ?, ?, ?)`
		itemResult, err := tx.Exec(itemQuery, item.OrderID, item.ProductID, item.Quantity, item.UnitPrice, item.Amount, item.Remark)
		if err != nil {
			return fmt.Errorf("create purchase order item failed: %w", err)
		}
		itemID, _ := itemResult.LastInsertId()
		item.ID = itemID
	}

	return tx.Commit()
}

func (r *PurchaseOrderRepository) GetByID(id int64) (*model.PurchaseOrder, error) {
	query := `SELECT po.id, po.order_no, po.supplier_id, COALESCE(s.name,'') as supplier_name, po.warehouse_id, COALESCE(w.name,'') as warehouse_name, po.total_amount, po.discount_amount, po.pay_amount, po.status, po.operator, po.remark, po.created_at, po.updated_at FROM purchase_orders po LEFT JOIN suppliers s ON po.supplier_id = s.id LEFT JOIN warehouses w ON po.warehouse_id = w.id WHERE po.id = ?`
	var order model.PurchaseOrder
	err := r.db.QueryRow(query, id).Scan(&order.ID, &order.OrderNo, &order.SupplierID, &order.SupplierName, &order.WarehouseID, &order.WarehouseName, &order.TotalAmount, &order.DiscountAmount, &order.PayAmount, &order.Status, &order.Operator, &order.Remark, &order.CreatedAt, &order.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get purchase order by id failed: %w", err)
	}

	items, err := r.GetItemsByOrderID(id)
	if err != nil {
		return &order, err
	}
	order.Items = items
	return &order, nil
}

func (r *PurchaseOrderRepository) GetItemsByOrderID(orderID int64) ([]model.PurchaseOrderItem, error) {
	query := `SELECT poi.id, poi.order_id, poi.product_id, COALESCE(p.name,'') as product_name, COALESCE(p.code,'') as product_code, poi.quantity, poi.unit_price, poi.amount, poi.remark, poi.created_at FROM purchase_order_items poi LEFT JOIN products p ON poi.product_id = p.id WHERE poi.order_id = ?`
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.PurchaseOrderItem
	for rows.Next() {
		var item model.PurchaseOrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.ProductCode, &item.Quantity, &item.UnitPrice, &item.Amount, &item.Remark, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PurchaseOrderRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE purchase_orders SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("update purchase order status failed: %w", err)
	}
	return nil
}

func (r *PurchaseOrderRepository) List(req *model.PurchaseOrderListRequest) ([]model.PurchaseOrder, int64, error) {
	var conditions []string
	var args []interface{}

	if req.OrderNo != "" {
		conditions = append(conditions, "po.order_no LIKE ?")
		args = append(args, "%"+req.OrderNo+"%")
	}
	if req.SupplierID > 0 {
		conditions = append(conditions, "po.supplier_id = ?")
		args = append(args, req.SupplierID)
	}
	if req.Status != "" {
		conditions = append(conditions, "po.status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "po.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "po.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM purchase_orders po %s", whereClause)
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

	query := fmt.Sprintf("SELECT po.id, po.order_no, po.supplier_id, COALESCE(s.name,'') as supplier_name, po.warehouse_id, COALESCE(w.name,'') as warehouse_name, po.total_amount, po.discount_amount, po.pay_amount, po.status, po.operator, po.remark, po.created_at, po.updated_at FROM purchase_orders po LEFT JOIN suppliers s ON po.supplier_id = s.id LEFT JOIN warehouses w ON po.warehouse_id = w.id %s ORDER BY po.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []model.PurchaseOrder
	for rows.Next() {
		var order model.PurchaseOrder
		if err := rows.Scan(&order.ID, &order.OrderNo, &order.SupplierID, &order.SupplierName, &order.WarehouseID, &order.WarehouseName, &order.TotalAmount, &order.DiscountAmount, &order.PayAmount, &order.Status, &order.Operator, &order.Remark, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}
	return orders, total, nil
}

func (r *PurchaseOrderRepository) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM purchase_order_items WHERE order_id = ?", id)
	if err != nil {
		return err
	}
	_, err = tx.Exec("DELETE FROM purchase_orders WHERE id = ?", id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

type PurchaseReturnRepository struct {
	db *sql.DB
}

func NewPurchaseReturnRepository(db *sql.DB) *PurchaseReturnRepository {
	return &PurchaseReturnRepository{db: db}
}

func (r *PurchaseReturnRepository) Create(ret *model.PurchaseReturn) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO purchase_returns (return_no, order_id, supplier_id, warehouse_id, total_amount, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, ret.ReturnNo, ret.OrderID, ret.SupplierID, ret.WarehouseID, ret.TotalAmount, ret.Status, ret.Operator, ret.Remark)
	if err != nil {
		return fmt.Errorf("create purchase return failed: %w", err)
	}
	retID, _ := result.LastInsertId()
	ret.ID = retID

	for i := range ret.Items {
		item := &ret.Items[i]
		item.ReturnID = retID
		itemQuery := `INSERT INTO purchase_return_items (return_id, product_id, quantity, unit_price, amount, remark) VALUES (?, ?, ?, ?, ?, ?)`
		itemResult, err := tx.Exec(itemQuery, item.ReturnID, item.ProductID, item.Quantity, item.UnitPrice, item.Amount, item.Remark)
		if err != nil {
			return fmt.Errorf("create purchase return item failed: %w", err)
		}
		itemID, _ := itemResult.LastInsertId()
		item.ID = itemID
	}

	return tx.Commit()
}

func (r *PurchaseReturnRepository) GetByID(id int64) (*model.PurchaseReturn, error) {
	query := `SELECT pr.id, pr.return_no, pr.order_id, COALESCE(po.order_no,'') as order_no, pr.supplier_id, COALESCE(s.name,'') as supplier_name, pr.warehouse_id, COALESCE(w.name,'') as warehouse_name, pr.total_amount, pr.status, pr.operator, pr.remark, pr.created_at, pr.updated_at FROM purchase_returns pr LEFT JOIN purchase_orders po ON pr.order_id = po.id LEFT JOIN suppliers s ON pr.supplier_id = s.id LEFT JOIN warehouses w ON pr.warehouse_id = w.id WHERE pr.id = ?`
	var ret model.PurchaseReturn
	err := r.db.QueryRow(query, id).Scan(&ret.ID, &ret.ReturnNo, &ret.OrderID, &ret.OrderNo, &ret.SupplierID, &ret.SupplierName, &ret.WarehouseID, &ret.WarehouseName, &ret.TotalAmount, &ret.Status, &ret.Operator, &ret.Remark, &ret.CreatedAt, &ret.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get purchase return by id failed: %w", err)
	}

	itemsQuery := `SELECT pri.id, pri.return_id, pri.product_id, COALESCE(p.name,'') as product_name, pri.quantity, pri.unit_price, pri.amount, pri.remark, pri.created_at FROM purchase_return_items pri LEFT JOIN products p ON pri.product_id = p.id WHERE pri.return_id = ?`
	rows, err := r.db.Query(itemsQuery, id)
	if err != nil {
		return &ret, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.PurchaseReturnItem
		if err := rows.Scan(&item.ID, &item.ReturnID, &item.ProductID, &item.ProductName, &item.Quantity, &item.UnitPrice, &item.Amount, &item.Remark, &item.CreatedAt); err != nil {
			return &ret, err
		}
		ret.Items = append(ret.Items, item)
	}
	return &ret, nil
}

func (r *PurchaseReturnRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE purchase_returns SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *PurchaseReturnRepository) List(req *model.PurchaseReturnListRequest) ([]model.PurchaseReturn, int64, error) {
	var conditions []string
	var args []interface{}

	if req.ReturnNo != "" {
		conditions = append(conditions, "pr.return_no LIKE ?")
		args = append(args, "%"+req.ReturnNo+"%")
	}
	if req.SupplierID > 0 {
		conditions = append(conditions, "pr.supplier_id = ?")
		args = append(args, req.SupplierID)
	}
	if req.Status != "" {
		conditions = append(conditions, "pr.status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "pr.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "pr.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM purchase_returns pr %s", whereClause)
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

	query := fmt.Sprintf("SELECT pr.id, pr.return_no, pr.order_id, COALESCE(po.order_no,''), pr.supplier_id, COALESCE(s.name,''), pr.warehouse_id, COALESCE(w.name,''), pr.total_amount, pr.status, pr.operator, pr.remark, pr.created_at, pr.updated_at FROM purchase_returns pr LEFT JOIN purchase_orders po ON pr.order_id = po.id LEFT JOIN suppliers s ON pr.supplier_id = s.id LEFT JOIN warehouses w ON pr.warehouse_id = w.id %s ORDER BY pr.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var returns []model.PurchaseReturn
	for rows.Next() {
		var ret model.PurchaseReturn
		if err := rows.Scan(&ret.ID, &ret.ReturnNo, &ret.OrderID, &ret.OrderNo, &ret.SupplierID, &ret.SupplierName, &ret.WarehouseID, &ret.WarehouseName, &ret.TotalAmount, &ret.Status, &ret.Operator, &ret.Remark, &ret.CreatedAt, &ret.UpdatedAt); err != nil {
			return nil, 0, err
		}
		returns = append(returns, ret)
	}
	return returns, total, nil
}
