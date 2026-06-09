package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
	"erp-system_zzl/config"
)

var (
	db   *sql.DB
	once sync.Once
)

func Init(cfg *config.DatabaseConfig) (*sql.DB, error) {
	var err error
	once.Do(func() {
		dir := filepath.Dir(cfg.DSN)
		if err = os.MkdirAll(dir, 0755); err != nil {
			return
		}

		db, err = sql.Open(cfg.Driver, cfg.DSN+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
		if err != nil {
			return
		}

		db.SetMaxOpenConns(cfg.MaxOpenConns)
		db.SetMaxIdleConns(cfg.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

		if err = db.Ping(); err != nil {
			return
		}
	})
	return db, err
}

func GetDB() *sql.DB {
	return db
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username VARCHAR(64) NOT NULL UNIQUE,
			password VARCHAR(256) NOT NULL,
			real_name VARCHAR(64) DEFAULT '',
			email VARCHAR(128) DEFAULT '',
			phone VARCHAR(32) DEFAULT '',
			role VARCHAR(32) NOT NULL DEFAULT 'staff',
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS warehouses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			code VARCHAR(64) NOT NULL UNIQUE,
			address VARCHAR(256) DEFAULT '',
			manager VARCHAR(64) DEFAULT '',
			phone VARCHAR(32) DEFAULT '',
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS product_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			parent_id INTEGER DEFAULT 0,
			sort_order INTEGER DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(256) NOT NULL,
			code VARCHAR(64) NOT NULL UNIQUE,
			category_id INTEGER NOT NULL,
			unit VARCHAR(32) DEFAULT '',
			spec VARCHAR(128) DEFAULT '',
			purchase_price DECIMAL(12,2) DEFAULT 0,
			sale_price DECIMAL(12,2) DEFAULT 0,
			min_stock INTEGER DEFAULT 0,
			max_stock INTEGER DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (category_id) REFERENCES product_categories(id)
		)`,
		`CREATE TABLE IF NOT EXISTS inventory (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			locked_quantity INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(product_id, warehouse_id),
			FOREIGN KEY (product_id) REFERENCES products(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS suppliers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			code VARCHAR(64) NOT NULL UNIQUE,
			contact VARCHAR(64) DEFAULT '',
			phone VARCHAR(32) DEFAULT '',
			email VARCHAR(128) DEFAULT '',
			address VARCHAR(256) DEFAULT '',
			bank_name VARCHAR(128) DEFAULT '',
			bank_account VARCHAR(64) DEFAULT '',
			tax_number VARCHAR(64) DEFAULT '',
			status INTEGER NOT NULL DEFAULT 1,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(128) NOT NULL,
			code VARCHAR(64) NOT NULL UNIQUE,
			contact VARCHAR(64) DEFAULT '',
			phone VARCHAR(32) DEFAULT '',
			email VARCHAR(128) DEFAULT '',
			address VARCHAR(256) DEFAULT '',
			bank_name VARCHAR(128) DEFAULT '',
			bank_account VARCHAR(64) DEFAULT '',
			tax_number VARCHAR(64) DEFAULT '',
			level VARCHAR(32) DEFAULT 'normal',
			credit_limit DECIMAL(12,2) DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_no VARCHAR(64) NOT NULL UNIQUE,
			supplier_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			total_amount DECIMAL(12,2) DEFAULT 0,
			discount_amount DECIMAL(12,2) DEFAULT 0,
			pay_amount DECIMAL(12,2) DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'draft',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			unit_price DECIMAL(12,2) DEFAULT 0,
			amount DECIMAL(12,2) DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES purchase_orders(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_returns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			return_no VARCHAR(64) NOT NULL UNIQUE,
			order_id INTEGER NOT NULL,
			supplier_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			total_amount DECIMAL(12,2) DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'draft',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES purchase_orders(id),
			FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_return_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			return_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			unit_price DECIMAL(12,2) DEFAULT 0,
			amount DECIMAL(12,2) DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (return_id) REFERENCES purchase_returns(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS sales_orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_no VARCHAR(64) NOT NULL UNIQUE,
			customer_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			total_amount DECIMAL(12,2) DEFAULT 0,
			discount_amount DECIMAL(12,2) DEFAULT 0,
			pay_amount DECIMAL(12,2) DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'draft',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (customer_id) REFERENCES customers(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS sales_order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			unit_price DECIMAL(12,2) DEFAULT 0,
			amount DECIMAL(12,2) DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES sales_orders(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS sales_returns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			return_no VARCHAR(64) NOT NULL UNIQUE,
			order_id INTEGER NOT NULL,
			customer_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			total_amount DECIMAL(12,2) DEFAULT 0,
			status VARCHAR(32) NOT NULL DEFAULT 'draft',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES sales_orders(id),
			FOREIGN KEY (customer_id) REFERENCES customers(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS sales_return_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			return_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			unit_price DECIMAL(12,2) DEFAULT 0,
			amount DECIMAL(12,2) DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (return_id) REFERENCES sales_returns(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS stock_movements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			movement_no VARCHAR(64) NOT NULL UNIQUE,
			movement_type VARCHAR(32) NOT NULL,
			product_id INTEGER NOT NULL,
			warehouse_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL,
			before_quantity INTEGER NOT NULL DEFAULT 0,
			after_quantity INTEGER NOT NULL DEFAULT 0,
			reference_no VARCHAR(64) DEFAULT '',
			reference_type VARCHAR(32) DEFAULT '',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (product_id) REFERENCES products(id),
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS stock_checks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			check_no VARCHAR(64) NOT NULL UNIQUE,
			warehouse_id INTEGER NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'draft',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (warehouse_id) REFERENCES warehouses(id)
		)`,
		`CREATE TABLE IF NOT EXISTS stock_check_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			check_id INTEGER NOT NULL,
			product_id INTEGER NOT NULL,
			system_quantity INTEGER NOT NULL DEFAULT 0,
			actual_quantity INTEGER NOT NULL DEFAULT 0,
			diff_quantity INTEGER NOT NULL DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (check_id) REFERENCES stock_checks(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			payment_no VARCHAR(64) NOT NULL UNIQUE,
			payment_type VARCHAR(32) NOT NULL,
			related_id INTEGER NOT NULL,
			related_no VARCHAR(64) DEFAULT '',
			counterparty_type VARCHAR(32) NOT NULL,
			counterparty_id INTEGER NOT NULL,
			counterparty_name VARCHAR(128) DEFAULT '',
			amount DECIMAL(12,2) NOT NULL DEFAULT 0,
			payment_method VARCHAR(32) DEFAULT '',
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS receipts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			receipt_no VARCHAR(64) NOT NULL UNIQUE,
			receipt_type VARCHAR(32) NOT NULL,
			related_id INTEGER NOT NULL,
			related_no VARCHAR(64) DEFAULT '',
			counterparty_type VARCHAR(32) NOT NULL,
			counterparty_id INTEGER NOT NULL,
			counterparty_name VARCHAR(128) DEFAULT '',
			amount DECIMAL(12,2) NOT NULL DEFAULT 0,
			receipt_method VARCHAR(32) DEFAULT '',
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			operator VARCHAR(64) DEFAULT '',
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS accounts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			account_type VARCHAR(32) NOT NULL,
			related_type VARCHAR(32) NOT NULL,
			related_id INTEGER NOT NULL,
			direction VARCHAR(8) NOT NULL,
			amount DECIMAL(12,2) NOT NULL DEFAULT 0,
			balance DECIMAL(12,2) NOT NULL DEFAULT 0,
			remark TEXT DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS operation_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			username VARCHAR(64) DEFAULT '',
			module VARCHAR(64) DEFAULT '',
			action VARCHAR(128) DEFAULT '',
			detail TEXT DEFAULT '',
			ip VARCHAR(64) DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS number_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			prefix VARCHAR(32) NOT NULL UNIQUE,
			current_value INTEGER NOT NULL DEFAULT 0,
			date_format VARCHAR(32) DEFAULT '20060102',
			reset_rule VARCHAR(32) DEFAULT 'daily',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_product ON inventory(product_id)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_warehouse ON inventory(warehouse_id)`,
		`CREATE INDEX IF NOT EXISTS idx_purchase_orders_supplier ON purchase_orders(supplier_id)`,
		`CREATE INDEX IF NOT EXISTS idx_purchase_orders_status ON purchase_orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_orders_customer ON sales_orders(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_orders_status ON sales_orders(status)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_movements_product ON stock_movements(product_id)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_movements_type ON stock_movements(movement_type)`,
		`CREATE INDEX IF NOT EXISTS idx_payments_type ON payments(payment_type)`,
		`CREATE INDEX IF NOT EXISTS idx_receipts_type ON receipts(receipt_type)`,
		`CREATE INDEX IF NOT EXISTS idx_operation_logs_user ON operation_logs(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_operation_logs_module ON operation_logs(module)`,
	}

	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	return seedData(db)
}

func seedData(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'admin'").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO users (username, password, real_name, email, role, status) VALUES ('admin', '722ada2923c02164a7391e403a09b87e2bf39899ba0b31a2c0e5cac5fa1e00ad', '系统管理员', 'admin@erp.com', 'admin', 1)`)
	if err != nil {
		return err
	}

	rules := []struct {
		prefix     string
		dateFormat string
		resetRule  string
	}{
		{"PO", "20060102", "daily"},
		{"PR", "20060102", "daily"},
		{"SO", "20060102", "daily"},
		{"SR", "20060102", "daily"},
		{"SM", "20060102", "daily"},
		{"SC", "20060102", "daily"},
		{"PAY", "20060102", "daily"},
		{"REC", "20060102", "daily"},
	}

	for _, r := range rules {
		_, err = tx.Exec(`INSERT INTO number_rules (prefix, date_format, reset_rule) VALUES (?, ?, ?)`, r.prefix, r.dateFormat, r.resetRule)
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(`INSERT INTO warehouses (name, code, address, manager, phone) VALUES ('默认仓库', 'WH001', '默认仓库地址', '管理员', '13800138000')`)
	if err != nil {
		return err
	}

	categories := []struct {
		name      string
		parentID  int
		sortOrder int
	}{
		{"电子产品", 0, 1},
		{"办公用品", 0, 2},
		{"日用百货", 0, 3},
		{"食品饮料", 0, 4},
		{"服装鞋帽", 0, 5},
	}

	for _, c := range categories {
		_, err = tx.Exec(`INSERT INTO product_categories (name, parent_id, sort_order) VALUES (?, ?, ?)`, c.name, c.parentID, c.sortOrder)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
