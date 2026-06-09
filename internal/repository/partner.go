package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type WarehouseRepository struct {
	db *sql.DB
}

func NewWarehouseRepository(db *sql.DB) *WarehouseRepository {
	return &WarehouseRepository{db: db}
}

func (r *WarehouseRepository) Create(wh *model.Warehouse) error {
	query := `INSERT INTO warehouses (name, code, address, manager, phone, status) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, wh.Name, wh.Code, wh.Address, wh.Manager, wh.Phone, wh.Status)
	if err != nil {
		return fmt.Errorf("create warehouse failed: %w", err)
	}
	id, _ := result.LastInsertId()
	wh.ID = id
	return nil
}

func (r *WarehouseRepository) GetByID(id int64) (*model.Warehouse, error) {
	query := `SELECT id, name, code, address, manager, phone, status, created_at, updated_at FROM warehouses WHERE id = ?`
	var wh model.Warehouse
	err := r.db.QueryRow(query, id).Scan(&wh.ID, &wh.Name, &wh.Code, &wh.Address, &wh.Manager, &wh.Phone, &wh.Status, &wh.CreatedAt, &wh.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get warehouse by id failed: %w", err)
	}
	return &wh, nil
}

func (r *WarehouseRepository) GetByCode(code string) (*model.Warehouse, error) {
	query := `SELECT id, name, code, address, manager, phone, status, created_at, updated_at FROM warehouses WHERE code = ?`
	var wh model.Warehouse
	err := r.db.QueryRow(query, code).Scan(&wh.ID, &wh.Name, &wh.Code, &wh.Address, &wh.Manager, &wh.Phone, &wh.Status, &wh.CreatedAt, &wh.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get warehouse by code failed: %w", err)
	}
	return &wh, nil
}

func (r *WarehouseRepository) Update(wh *model.Warehouse) error {
	query := `UPDATE warehouses SET name=?, address=?, manager=?, phone=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, wh.Name, wh.Address, wh.Manager, wh.Phone, wh.Status, wh.ID)
	if err != nil {
		return fmt.Errorf("update warehouse failed: %w", err)
	}
	return nil
}

func (r *WarehouseRepository) Delete(id int64) error {
	query := `DELETE FROM warehouses WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete warehouse failed: %w", err)
	}
	return nil
}

func (r *WarehouseRepository) List(req *model.WarehouseListRequest) ([]model.Warehouse, int64, error) {
	var conditions []string
	var args []interface{}

	if req.Keyword != "" {
		conditions = append(conditions, "(name LIKE ? OR code LIKE ?)")
		args = append(args, "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *req.Status)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM warehouses %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, name, code, address, manager, phone, status, created_at, updated_at FROM warehouses %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var warehouses []model.Warehouse
	for rows.Next() {
		var wh model.Warehouse
		if err := rows.Scan(&wh.ID, &wh.Name, &wh.Code, &wh.Address, &wh.Manager, &wh.Phone, &wh.Status, &wh.CreatedAt, &wh.UpdatedAt); err != nil {
			return nil, 0, err
		}
		warehouses = append(warehouses, wh)
	}
	return warehouses, total, nil
}

func (r *WarehouseRepository) GetAll() ([]model.Warehouse, error) {
	query := `SELECT id, name, code, address, manager, phone, status, created_at, updated_at FROM warehouses WHERE status = 1 ORDER BY id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var warehouses []model.Warehouse
	for rows.Next() {
		var wh model.Warehouse
		if err := rows.Scan(&wh.ID, &wh.Name, &wh.Code, &wh.Address, &wh.Manager, &wh.Phone, &wh.Status, &wh.CreatedAt, &wh.UpdatedAt); err != nil {
			return nil, err
		}
		warehouses = append(warehouses, wh)
	}
	return warehouses, nil
}

type SupplierRepository struct {
	db *sql.DB
}

func NewSupplierRepository(db *sql.DB) *SupplierRepository {
	return &SupplierRepository{db: db}
}

func (r *SupplierRepository) Create(s *model.Supplier) error {
	query := `INSERT INTO suppliers (name, code, contact, phone, email, address, bank_name, bank_account, tax_number, status, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, s.Name, s.Code, s.Contact, s.Phone, s.Email, s.Address, s.BankName, s.BankAccount, s.TaxNumber, s.Status, s.Remark)
	if err != nil {
		return fmt.Errorf("create supplier failed: %w", err)
	}
	id, _ := result.LastInsertId()
	s.ID = id
	return nil
}

func (r *SupplierRepository) GetByID(id int64) (*model.Supplier, error) {
	query := `SELECT id, name, code, contact, phone, email, address, bank_name, bank_account, tax_number, status, remark, created_at, updated_at FROM suppliers WHERE id = ?`
	var s model.Supplier
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.Name, &s.Code, &s.Contact, &s.Phone, &s.Email, &s.Address, &s.BankName, &s.BankAccount, &s.TaxNumber, &s.Status, &s.Remark, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get supplier by id failed: %w", err)
	}
	return &s, nil
}

func (r *SupplierRepository) Update(s *model.Supplier) error {
	query := `UPDATE suppliers SET name=?, contact=?, phone=?, email=?, address=?, bank_name=?, bank_account=?, tax_number=?, status=?, remark=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, s.Name, s.Contact, s.Phone, s.Email, s.Address, s.BankName, s.BankAccount, s.TaxNumber, s.Status, s.Remark, s.ID)
	if err != nil {
		return fmt.Errorf("update supplier failed: %w", err)
	}
	return nil
}

func (r *SupplierRepository) Delete(id int64) error {
	query := `DELETE FROM suppliers WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete supplier failed: %w", err)
	}
	return nil
}

func (r *SupplierRepository) List(req *model.SupplierListRequest) ([]model.Supplier, int64, error) {
	var conditions []string
	var args []interface{}

	if req.Keyword != "" {
		conditions = append(conditions, "(name LIKE ? OR code LIKE ? OR contact LIKE ?)")
		args = append(args, "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *req.Status)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM suppliers %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, name, code, contact, phone, email, address, bank_name, bank_account, tax_number, status, remark, created_at, updated_at FROM suppliers %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var suppliers []model.Supplier
	for rows.Next() {
		var s model.Supplier
		if err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.Contact, &s.Phone, &s.Email, &s.Address, &s.BankName, &s.BankAccount, &s.TaxNumber, &s.Status, &s.Remark, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, 0, err
		}
		suppliers = append(suppliers, s)
	}
	return suppliers, total, nil
}

type CustomerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Create(c *model.Customer) error {
	query := `INSERT INTO customers (name, code, contact, phone, email, address, bank_name, bank_account, tax_number, level, credit_limit, status, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, c.Name, c.Code, c.Contact, c.Phone, c.Email, c.Address, c.BankName, c.BankAccount, c.TaxNumber, c.Level, c.CreditLimit, c.Status, c.Remark)
	if err != nil {
		return fmt.Errorf("create customer failed: %w", err)
	}
	id, _ := result.LastInsertId()
	c.ID = id
	return nil
}

func (r *CustomerRepository) GetByID(id int64) (*model.Customer, error) {
	query := `SELECT id, name, code, contact, phone, email, address, bank_name, bank_account, tax_number, level, credit_limit, status, remark, created_at, updated_at FROM customers WHERE id = ?`
	var c model.Customer
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.Name, &c.Code, &c.Contact, &c.Phone, &c.Email, &c.Address, &c.BankName, &c.BankAccount, &c.TaxNumber, &c.Level, &c.CreditLimit, &c.Status, &c.Remark, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get customer by id failed: %w", err)
	}
	return &c, nil
}

func (r *CustomerRepository) Update(c *model.Customer) error {
	query := `UPDATE customers SET name=?, contact=?, phone=?, email=?, address=?, bank_name=?, bank_account=?, tax_number=?, level=?, credit_limit=?, status=?, remark=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, c.Name, c.Contact, c.Phone, c.Email, c.Address, c.BankName, c.BankAccount, c.TaxNumber, c.Level, c.CreditLimit, c.Status, c.Remark, c.ID)
	if err != nil {
		return fmt.Errorf("update customer failed: %w", err)
	}
	return nil
}

func (r *CustomerRepository) Delete(id int64) error {
	query := `DELETE FROM customers WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete customer failed: %w", err)
	}
	return nil
}

func (r *CustomerRepository) List(req *model.CustomerListRequest) ([]model.Customer, int64, error) {
	var conditions []string
	var args []interface{}

	if req.Keyword != "" {
		conditions = append(conditions, "(name LIKE ? OR code LIKE ? OR contact LIKE ?)")
		args = append(args, "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Level != "" {
		conditions = append(conditions, "level = ?")
		args = append(args, req.Level)
	}
	if req.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *req.Status)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM customers %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, name, code, contact, phone, email, address, bank_name, bank_account, tax_number, level, credit_limit, status, remark, created_at, updated_at FROM customers %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var customers []model.Customer
	for rows.Next() {
		var c model.Customer
		if err := rows.Scan(&c.ID, &c.Name, &c.Code, &c.Contact, &c.Phone, &c.Email, &c.Address, &c.BankName, &c.BankAccount, &c.TaxNumber, &c.Level, &c.CreditLimit, &c.Status, &c.Remark, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, err
		}
		customers = append(customers, c)
	}
	return customers, total, nil
}
