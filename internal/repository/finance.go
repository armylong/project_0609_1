package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *model.Payment) error {
	query := `INSERT INTO payments (payment_no, payment_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, payment_method, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, payment.PaymentNo, payment.PaymentType, payment.RelatedID, payment.RelatedNo, payment.CounterpartyType, payment.CounterpartyID, payment.CounterpartyName, payment.Amount, payment.PaymentMethod, payment.Status, payment.Operator, payment.Remark)
	if err != nil {
		return fmt.Errorf("create payment failed: %w", err)
	}
	id, _ := result.LastInsertId()
	payment.ID = id
	return nil
}

func (r *PaymentRepository) GetByID(id int64) (*model.Payment, error) {
	query := `SELECT id, payment_no, payment_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, payment_method, status, operator, remark, created_at, updated_at FROM payments WHERE id = ?`
	var p model.Payment
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.PaymentNo, &p.PaymentType, &p.RelatedID, &p.RelatedNo, &p.CounterpartyType, &p.CounterpartyID, &p.CounterpartyName, &p.Amount, &p.PaymentMethod, &p.Status, &p.Operator, &p.Remark, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE payments SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *PaymentRepository) List(req *model.PaymentListRequest) ([]model.Payment, int64, error) {
	var conditions []string
	var args []interface{}

	if req.PaymentType != "" {
		conditions = append(conditions, "payment_type = ?")
		args = append(args, req.PaymentType)
	}
	if req.CounterpartyType != "" {
		conditions = append(conditions, "counterparty_type = ?")
		args = append(args, req.CounterpartyType)
	}
	if req.CounterpartyID > 0 {
		conditions = append(conditions, "counterparty_id = ?")
		args = append(args, req.CounterpartyID)
	}
	if req.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM payments %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, payment_no, payment_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, payment_method, status, operator, remark, created_at, updated_at FROM payments %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []model.Payment
	for rows.Next() {
		var p model.Payment
		if err := rows.Scan(&p.ID, &p.PaymentNo, &p.PaymentType, &p.RelatedID, &p.RelatedNo, &p.CounterpartyType, &p.CounterpartyID, &p.CounterpartyName, &p.Amount, &p.PaymentMethod, &p.Status, &p.Operator, &p.Remark, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		payments = append(payments, p)
	}
	return payments, total, nil
}

type ReceiptRepository struct {
	db *sql.DB
}

func NewReceiptRepository(db *sql.DB) *ReceiptRepository {
	return &ReceiptRepository{db: db}
}

func (r *ReceiptRepository) Create(receipt *model.Receipt) error {
	query := `INSERT INTO receipts (receipt_no, receipt_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, receipt_method, status, operator, remark) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, receipt.ReceiptNo, receipt.ReceiptType, receipt.RelatedID, receipt.RelatedNo, receipt.CounterpartyType, receipt.CounterpartyID, receipt.CounterpartyName, receipt.Amount, receipt.ReceiptMethod, receipt.Status, receipt.Operator, receipt.Remark)
	if err != nil {
		return fmt.Errorf("create receipt failed: %w", err)
	}
	id, _ := result.LastInsertId()
	receipt.ID = id
	return nil
}

func (r *ReceiptRepository) GetByID(id int64) (*model.Receipt, error) {
	query := `SELECT id, receipt_no, receipt_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, receipt_method, status, operator, remark, created_at, updated_at FROM receipts WHERE id = ?`
	var rec model.Receipt
	err := r.db.QueryRow(query, id).Scan(&rec.ID, &rec.ReceiptNo, &rec.ReceiptType, &rec.RelatedID, &rec.RelatedNo, &rec.CounterpartyType, &rec.CounterpartyID, &rec.CounterpartyName, &rec.Amount, &rec.ReceiptMethod, &rec.Status, &rec.Operator, &rec.Remark, &rec.CreatedAt, &rec.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *ReceiptRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE receipts SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *ReceiptRepository) List(req *model.ReceiptListRequest) ([]model.Receipt, int64, error) {
	var conditions []string
	var args []interface{}

	if req.ReceiptType != "" {
		conditions = append(conditions, "receipt_type = ?")
		args = append(args, req.ReceiptType)
	}
	if req.CounterpartyType != "" {
		conditions = append(conditions, "counterparty_type = ?")
		args = append(args, req.CounterpartyType)
	}
	if req.CounterpartyID > 0 {
		conditions = append(conditions, "counterparty_id = ?")
		args = append(args, req.CounterpartyID)
	}
	if req.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, req.Status)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM receipts %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, receipt_no, receipt_type, related_id, related_no, counterparty_type, counterparty_id, counterparty_name, amount, receipt_method, status, operator, remark, created_at, updated_at FROM receipts %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var receipts []model.Receipt
	for rows.Next() {
		var rec model.Receipt
		if err := rows.Scan(&rec.ID, &rec.ReceiptNo, &rec.ReceiptType, &rec.RelatedID, &rec.RelatedNo, &rec.CounterpartyType, &rec.CounterpartyID, &rec.CounterpartyName, &rec.Amount, &rec.ReceiptMethod, &rec.Status, &rec.Operator, &rec.Remark, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, 0, err
		}
		receipts = append(receipts, rec)
	}
	return receipts, total, nil
}

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(account *model.Account) error {
	query := `INSERT INTO accounts (account_type, related_type, related_id, direction, amount, balance, remark) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, account.AccountType, account.RelatedType, account.RelatedID, account.Direction, account.Amount, account.Balance, account.Remark)
	if err != nil {
		return fmt.Errorf("create account failed: %w", err)
	}
	id, _ := result.LastInsertId()
	account.ID = id
	return nil
}

func (r *AccountRepository) List(req *model.AccountListRequest) ([]model.Account, int64, error) {
	var conditions []string
	var args []interface{}

	if req.AccountType != "" {
		conditions = append(conditions, "account_type = ?")
		args = append(args, req.AccountType)
	}
	if req.RelatedType != "" {
		conditions = append(conditions, "related_type = ?")
		args = append(args, req.RelatedType)
	}
	if req.Direction != "" {
		conditions = append(conditions, "direction = ?")
		args = append(args, req.Direction)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM accounts %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, account_type, related_type, related_id, direction, amount, balance, remark, created_at FROM accounts %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var accounts []model.Account
	for rows.Next() {
		var a model.Account
		if err := rows.Scan(&a.ID, &a.AccountType, &a.RelatedType, &a.RelatedID, &a.Direction, &a.Amount, &a.Balance, &a.Remark, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, a)
	}
	return accounts, total, nil
}

func (r *AccountRepository) GetBalance(accountType, relatedType string, relatedID int64) (float64, error) {
	var balance float64
	query := `SELECT COALESCE(SUM(CASE WHEN direction='credit' THEN amount ELSE -amount END), 0) FROM accounts WHERE account_type=? AND related_type=? AND related_id=?`
	err := r.db.QueryRow(query, accountType, relatedType, relatedID).Scan(&balance)
	return balance, err
}

type OperationLogRepository struct {
	db *sql.DB
}

func NewOperationLogRepository(db *sql.DB) *OperationLogRepository {
	return &OperationLogRepository{db: db}
}

func (r *OperationLogRepository) Create(log *model.OperationLog) error {
	query := `INSERT INTO operation_logs (user_id, username, module, action, detail, ip) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, log.UserID, log.Username, log.Module, log.Action, log.Detail, log.IP)
	if err != nil {
		return fmt.Errorf("create operation log failed: %w", err)
	}
	id, _ := result.LastInsertId()
	log.ID = id
	return nil
}

func (r *OperationLogRepository) List(req *model.OperationLogListRequest) ([]model.OperationLog, int64, error) {
	var conditions []string
	var args []interface{}

	if req.UserID > 0 {
		conditions = append(conditions, "user_id = ?")
		args = append(args, req.UserID)
	}
	if req.Module != "" {
		conditions = append(conditions, "module = ?")
		args = append(args, req.Module)
	}
	if req.StartDate != "" {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, req.StartDate+" 00:00:00")
	}
	if req.EndDate != "" {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, req.EndDate+" 23:59:59")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM operation_logs %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, user_id, username, module, action, detail, ip, created_at FROM operation_logs %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []model.OperationLog
	for rows.Next() {
		var l model.OperationLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Username, &l.Module, &l.Action, &l.Detail, &l.IP, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}
