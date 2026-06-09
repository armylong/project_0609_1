package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetByProductAndWarehouse(productID, warehouseID int64) (*model.Inventory, error) {
	query := `SELECT i.id, i.product_id, COALESCE(p.name,'') as product_name, COALESCE(p.code,'') as product_code, i.warehouse_id, COALESCE(w.name,'') as warehouse_name, i.quantity, i.locked_quantity, (i.quantity - i.locked_quantity) as available_qty, i.created_at, i.updated_at FROM inventory i LEFT JOIN products p ON i.product_id = p.id LEFT JOIN warehouses w ON i.warehouse_id = w.id WHERE i.product_id = ? AND i.warehouse_id = ?`
	var inv model.Inventory
	err := r.db.QueryRow(query, productID, warehouseID).Scan(&inv.ID, &inv.ProductID, &inv.ProductName, &inv.ProductCode, &inv.WarehouseID, &inv.WarehouseName, &inv.Quantity, &inv.LockedQuantity, &inv.AvailableQty, &inv.CreatedAt, &inv.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get inventory failed: %w", err)
	}
	return &inv, nil
}

func (r *InventoryRepository) Create(inv *model.Inventory) error {
	query := `INSERT INTO inventory (product_id, warehouse_id, quantity, locked_quantity) VALUES (?, ?, ?, ?)`
	result, err := r.db.Exec(query, inv.ProductID, inv.WarehouseID, inv.Quantity, inv.LockedQuantity)
	if err != nil {
		return fmt.Errorf("create inventory failed: %w", err)
	}
	id, _ := result.LastInsertId()
	inv.ID = id
	return nil
}

func (r *InventoryRepository) UpdateQuantity(id int64, quantity int) error {
	query := `UPDATE inventory SET quantity=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, quantity, id)
	return err
}

func (r *InventoryRepository) UpdateLockedQuantity(id int64, lockedQuantity int) error {
	query := `UPDATE inventory SET locked_quantity=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, lockedQuantity, id)
	return err
}

func (r *InventoryRepository) AddQuantity(productID, warehouseID int64, quantity int) error {
	inv, err := r.GetByProductAndWarehouse(productID, warehouseID)
	if err != nil {
		return err
	}
	if inv == nil {
		newInv := &model.Inventory{
			ProductID:      productID,
			WarehouseID:    warehouseID,
			Quantity:       quantity,
			LockedQuantity: 0,
		}
		return r.Create(newInv)
	}
	return r.UpdateQuantity(inv.ID, inv.Quantity+quantity)
}

func (r *InventoryRepository) SubtractQuantity(productID, warehouseID int64, quantity int) error {
	inv, err := r.GetByProductAndWarehouse(productID, warehouseID)
	if err != nil {
		return err
	}
	if inv == nil {
		return fmt.Errorf("inventory not found for product %d in warehouse %d", productID, warehouseID)
	}
	if inv.Quantity < quantity {
		return fmt.Errorf("insufficient stock: have %d, need %d", inv.Quantity, quantity)
	}
	return r.UpdateQuantity(inv.ID, inv.Quantity-quantity)
}

func (r *InventoryRepository) List(req *model.InventoryListRequest) ([]model.Inventory, int64, error) {
	var conditions []string
	var args []interface{}

	if req.ProductID > 0 {
		conditions = append(conditions, "i.product_id = ?")
		args = append(args, req.ProductID)
	}
	if req.WarehouseID > 0 {
		conditions = append(conditions, "i.warehouse_id = ?")
		args = append(args, req.WarehouseID)
	}
	if req.LowStock != nil && *req.LowStock {
		conditions = append(conditions, "i.quantity <= (SELECT min_stock FROM products WHERE id = i.product_id)")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM inventory i %s", whereClause)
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

	query := fmt.Sprintf("SELECT i.id, i.product_id, COALESCE(p.name,''), COALESCE(p.code,''), i.warehouse_id, COALESCE(w.name,''), i.quantity, i.locked_quantity, (i.quantity - i.locked_quantity), i.created_at, i.updated_at FROM inventory i LEFT JOIN products p ON i.product_id = p.id LEFT JOIN warehouses w ON i.warehouse_id = w.id %s ORDER BY i.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var inventories []model.Inventory
	for rows.Next() {
		var inv model.Inventory
		if err := rows.Scan(&inv.ID, &inv.ProductID, &inv.ProductName, &inv.ProductCode, &inv.WarehouseID, &inv.WarehouseName, &inv.Quantity, &inv.LockedQuantity, &inv.AvailableQty, &inv.CreatedAt, &inv.UpdatedAt); err != nil {
			return nil, 0, err
		}
		inventories = append(inventories, inv)
	}
	return inventories, total, nil
}

type StockMovementRepository struct {
	db *sql.DB
}

func NewStockMovementRepository(db *sql.DB) *StockMovementRepository {
	return &StockMovementRepository{db: db}
}

func (r *StockMovementRepository) Create(movement *model.StockMovement) error {
	query := `INSERT INTO stock_movements (movement_no, movement_type, product_id, warehouse_id, quantity, before_quantity, after_quantity, reference_no, reference_type, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, movement.MovementNo, movement.MovementType, movement.ProductID, movement.WarehouseID, movement.Quantity, movement.BeforeQuantity, movement.AfterQuantity, movement.ReferenceNo, movement.ReferenceType, movement.Operator, movement.Remark)
	if err != nil {
		return fmt.Errorf("create stock movement failed: %w", err)
	}
	id, _ := result.LastInsertId()
	movement.ID = id
	return nil
}

func (r *StockMovementRepository) List(req *model.StockMovementListRequest) ([]model.StockMovement, int64, error) {
	var conditions []string
	var args []interface{}

	if req.MovementType != "" {
		conditions = append(conditions, "sm.movement_type = ?")
		args = append(args, req.MovementType)
	}
	if req.ProductID > 0 {
		conditions = append(conditions, "sm.product_id = ?")
		args = append(args, req.ProductID)
	}
	if req.WarehouseID > 0 {
		conditions = append(conditions, "sm.warehouse_id = ?")
		args = append(args, req.WarehouseID)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "sm.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "sm.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM stock_movements sm %s", whereClause)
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

	query := fmt.Sprintf("SELECT sm.id, sm.movement_no, sm.movement_type, sm.product_id, COALESCE(p.name,''), sm.warehouse_id, COALESCE(w.name,''), sm.quantity, sm.before_quantity, sm.after_quantity, sm.reference_no, sm.reference_type, sm.operator, sm.remark, sm.created_at FROM stock_movements sm LEFT JOIN products p ON sm.product_id = p.id LEFT JOIN warehouses w ON sm.warehouse_id = w.id %s ORDER BY sm.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var movements []model.StockMovement
	for rows.Next() {
		var m model.StockMovement
		if err := rows.Scan(&m.ID, &m.MovementNo, &m.MovementType, &m.ProductID, &m.ProductName, &m.WarehouseID, &m.WarehouseName, &m.Quantity, &m.BeforeQuantity, &m.AfterQuantity, &m.ReferenceNo, &m.ReferenceType, &m.Operator, &m.Remark, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		movements = append(movements, m)
	}
	return movements, total, nil
}

type StockCheckRepository struct {
	db *sql.DB
}

func NewStockCheckRepository(db *sql.DB) *StockCheckRepository {
	return &StockCheckRepository{db: db}
}

func (r *StockCheckRepository) Create(check *model.StockCheck) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO stock_checks (check_no, warehouse_id, status, operator, remark) VALUES (?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, check.CheckNo, check.WarehouseID, check.Status, check.Operator, check.Remark)
	if err != nil {
		return fmt.Errorf("create stock check failed: %w", err)
	}
	checkID, _ := result.LastInsertId()
	check.ID = checkID

	for i := range check.Items {
		item := &check.Items[i]
		item.CheckID = checkID
		itemQuery := `INSERT INTO stock_check_items (check_id, product_id, system_quantity, actual_quantity, diff_quantity, remark) VALUES (?, ?, ?, ?, ?, ?)`
		itemResult, err := tx.Exec(itemQuery, item.CheckID, item.ProductID, item.SystemQuantity, item.ActualQuantity, item.DiffQuantity, item.Remark)
		if err != nil {
			return fmt.Errorf("create stock check item failed: %w", err)
		}
		itemID, _ := itemResult.LastInsertId()
		item.ID = itemID
	}

	return tx.Commit()
}

func (r *StockCheckRepository) GetByID(id int64) (*model.StockCheck, error) {
	query := `SELECT sc.id, sc.check_no, sc.warehouse_id, COALESCE(w.name,''), sc.status, sc.operator, sc.remark, sc.created_at, sc.updated_at FROM stock_checks sc LEFT JOIN warehouses w ON sc.warehouse_id = w.id WHERE sc.id = ?`
	var check model.StockCheck
	err := r.db.QueryRow(query, id).Scan(&check.ID, &check.CheckNo, &check.WarehouseID, &check.WarehouseName, &check.Status, &check.Operator, &check.Remark, &check.CreatedAt, &check.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get stock check by id failed: %w", err)
	}

	itemsQuery := `SELECT sci.id, sci.check_id, sci.product_id, COALESCE(p.name,''), sci.system_quantity, sci.actual_quantity, sci.diff_quantity, sci.remark, sci.created_at FROM stock_check_items sci LEFT JOIN products p ON sci.product_id = p.id WHERE sci.check_id = ?`
	rows, err := r.db.Query(itemsQuery, id)
	if err != nil {
		return &check, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.StockCheckItem
		if err := rows.Scan(&item.ID, &item.CheckID, &item.ProductID, &item.ProductName, &item.SystemQuantity, &item.ActualQuantity, &item.DiffQuantity, &item.Remark, &item.CreatedAt); err != nil {
			return &check, err
		}
		check.Items = append(check.Items, item)
	}
	return &check, nil
}

func (r *StockCheckRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE stock_checks SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *StockCheckRepository) List(req *model.StockCheckListRequest) ([]model.StockCheck, int64, error) {
	var conditions []string
	var args []interface{}

	if req.WarehouseID > 0 {
		conditions = append(conditions, "sc.warehouse_id = ?")
		args = append(args, req.WarehouseID)
	}
	if req.Status != "" {
		conditions = append(conditions, "sc.status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "sc.created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "sc.created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM stock_checks sc %s", whereClause)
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

	query := fmt.Sprintf("SELECT sc.id, sc.check_no, sc.warehouse_id, COALESCE(w.name,''), sc.status, sc.operator, sc.remark, sc.created_at, sc.updated_at FROM stock_checks sc LEFT JOIN warehouses w ON sc.warehouse_id = w.id %s ORDER BY sc.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var checks []model.StockCheck
	for rows.Next() {
		var check model.StockCheck
		if err := rows.Scan(&check.ID, &check.CheckNo, &check.WarehouseID, &check.WarehouseName, &check.Status, &check.Operator, &check.Remark, &check.CreatedAt, &check.UpdatedAt); err != nil {
			return nil, 0, err
		}
		checks = append(checks, check)
	}
	return checks, total, nil
}
