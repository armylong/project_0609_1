package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(product *model.Product) error {
	query := `INSERT INTO products (name, code, category_id, unit, spec, purchase_price, sale_price, min_stock, max_stock, status, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, product.Name, product.Code, product.CategoryID, product.Unit, product.Spec, product.PurchasePrice, product.SalePrice, product.MinStock, product.MaxStock, product.Status, product.Remark)
	if err != nil {
		return fmt.Errorf("create product failed: %w", err)
	}
	id, _ := result.LastInsertId()
	product.ID = id
	return nil
}

func (r *ProductRepository) GetByID(id int64) (*model.Product, error) {
	query := `SELECT p.id, p.name, p.code, p.category_id, pc.name as category_name, p.unit, p.spec, p.purchase_price, p.sale_price, p.min_stock, p.max_stock, p.status, p.remark, p.created_at, p.updated_at FROM products p LEFT JOIN product_categories pc ON p.category_id = pc.id WHERE p.id = ?`
	var product model.Product
	err := r.db.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Code, &product.CategoryID, &product.CategoryName, &product.Unit, &product.Spec, &product.PurchasePrice, &product.SalePrice, &product.MinStock, &product.MaxStock, &product.Status, &product.Remark, &product.CreatedAt, &product.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by id failed: %w", err)
	}
	return &product, nil
}

func (r *ProductRepository) GetByCode(code string) (*model.Product, error) {
	query := `SELECT id, name, code, category_id, unit, spec, purchase_price, sale_price, min_stock, max_stock, status, remark, created_at, updated_at FROM products WHERE code = ?`
	var product model.Product
	err := r.db.QueryRow(query, code).Scan(&product.ID, &product.Name, &product.Code, &product.CategoryID, &product.Unit, &product.Spec, &product.PurchasePrice, &product.SalePrice, &product.MinStock, &product.MaxStock, &product.Status, &product.Remark, &product.CreatedAt, &product.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by code failed: %w", err)
	}
	return &product, nil
}

func (r *ProductRepository) Update(product *model.Product) error {
	query := `UPDATE products SET name=?, category_id=?, unit=?, spec=?, purchase_price=?, sale_price=?, min_stock=?, max_stock=?, status=?, remark=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, product.Name, product.CategoryID, product.Unit, product.Spec, product.PurchasePrice, product.SalePrice, product.MinStock, product.MaxStock, product.Status, product.Remark, product.ID)
	if err != nil {
		return fmt.Errorf("update product failed: %w", err)
	}
	return nil
}

func (r *ProductRepository) Delete(id int64) error {
	query := `DELETE FROM products WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete product failed: %w", err)
	}
	return nil
}

func (r *ProductRepository) List(req *model.ProductListRequest) ([]model.Product, int64, error) {
	var conditions []string
	var args []interface{}

	if req.Keyword != "" {
		conditions = append(conditions, "(p.name LIKE ? OR p.code LIKE ?)")
		args = append(args, "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.CategoryID > 0 {
		conditions = append(conditions, "p.category_id = ?")
		args = append(args, req.CategoryID)
	}
	if req.Status != nil {
		conditions = append(conditions, "p.status = ?")
		args = append(args, *req.Status)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products p %s", whereClause)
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

	query := fmt.Sprintf("SELECT p.id, p.name, p.code, p.category_id, COALESCE(pc.name,'') as category_name, p.unit, p.spec, p.purchase_price, p.sale_price, p.min_stock, p.max_stock, p.status, p.remark, p.created_at, p.updated_at FROM products p LEFT JOIN product_categories pc ON p.category_id = pc.id %s ORDER BY p.id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Code, &p.CategoryID, &p.CategoryName, &p.Unit, &p.Spec, &p.PurchasePrice, &p.SalePrice, &p.MinStock, &p.MaxStock, &p.Status, &p.Remark, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *ProductRepository) GetAll() ([]model.Product, error) {
	query := `SELECT id, name, code, category_id, unit, spec, purchase_price, sale_price, min_stock, max_stock, status, remark, created_at, updated_at FROM products WHERE status = 1 ORDER BY id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Code, &p.CategoryID, &p.Unit, &p.Spec, &p.PurchasePrice, &p.SalePrice, &p.MinStock, &p.MaxStock, &p.Status, &p.Remark, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(cat *model.ProductCategory) error {
	query := `INSERT INTO product_categories (name, parent_id, sort_order, status) VALUES (?, ?, ?, ?)`
	result, err := r.db.Exec(query, cat.Name, cat.ParentID, cat.SortOrder, cat.Status)
	if err != nil {
		return fmt.Errorf("create category failed: %w", err)
	}
	id, _ := result.LastInsertId()
	cat.ID = id
	return nil
}

func (r *CategoryRepository) GetByID(id int64) (*model.ProductCategory, error) {
	query := `SELECT id, name, parent_id, sort_order, status, created_at, updated_at FROM product_categories WHERE id = ?`
	var cat model.ProductCategory
	err := r.db.QueryRow(query, id).Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.SortOrder, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get category by id failed: %w", err)
	}
	return &cat, nil
}

func (r *CategoryRepository) Update(cat *model.ProductCategory) error {
	query := `UPDATE product_categories SET name=?, parent_id=?, sort_order=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, cat.Name, cat.ParentID, cat.SortOrder, cat.Status, cat.ID)
	if err != nil {
		return fmt.Errorf("update category failed: %w", err)
	}
	return nil
}

func (r *CategoryRepository) Delete(id int64) error {
	query := `DELETE FROM product_categories WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete category failed: %w", err)
	}
	return nil
}

func (r *CategoryRepository) List() ([]model.ProductCategory, error) {
	query := `SELECT id, name, parent_id, sort_order, status, created_at, updated_at FROM product_categories ORDER BY sort_order, id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.ProductCategory
	for rows.Next() {
		var cat model.ProductCategory
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.SortOrder, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil
}

func (r *CategoryRepository) GetByParentID(parentID int64) ([]model.ProductCategory, error) {
	query := `SELECT id, name, parent_id, sort_order, status, created_at, updated_at FROM product_categories WHERE parent_id = ? ORDER BY sort_order, id`
	rows, err := r.db.Query(query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.ProductCategory
	for rows.Next() {
		var cat model.ProductCategory
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.SortOrder, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil
}
