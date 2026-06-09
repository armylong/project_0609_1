package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"erp-system_zzl/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	query := `INSERT INTO users (username, password, real_name, email, phone, role, status) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, user.Username, user.Password, user.RealName, user.Email, user.Phone, user.Role, user.Status)
	if err != nil {
		return fmt.Errorf("create user failed: %w", err)
	}
	id, _ := result.LastInsertId()
	user.ID = id
	return nil
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	query := `SELECT id, username, password, real_name, email, phone, role, status, created_at, updated_at FROM users WHERE id = ?`
	var user model.User
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Password, &user.RealName, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	query := `SELECT id, username, password, real_name, email, phone, role, status, created_at, updated_at FROM users WHERE username = ?`
	var user model.User
	err := r.db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Password, &user.RealName, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username failed: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) Update(user *model.User) error {
	query := `UPDATE users SET real_name=?, email=?, phone=?, role=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, user.RealName, user.Email, user.Phone, user.Role, user.Status, user.ID)
	if err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}
	return nil
}

func (r *UserRepository) UpdatePassword(id int64, password string) error {
	query := `UPDATE users SET password=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`
	_, err := r.db.Exec(query, password, id)
	if err != nil {
		return fmt.Errorf("update password failed: %w", err)
	}
	return nil
}

func (r *UserRepository) Delete(id int64) error {
	query := `DELETE FROM users WHERE id=?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete user failed: %w", err)
	}
	return nil
}

func (r *UserRepository) List(req *model.UserListRequest) ([]model.User, int64, error) {
	var conditions []string
	var args []interface{}

	if req.Keyword != "" {
		conditions = append(conditions, "(username LIKE ? OR real_name LIKE ? OR email LIKE ?)")
		args = append(args, "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Role != "" {
		conditions = append(conditions, "role = ?")
		args = append(args, req.Role)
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
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereClause)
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

	query := fmt.Sprintf("SELECT id, username, password, real_name, email, phone, role, status, created_at, updated_at FROM users %s ORDER BY id DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.RealName, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, nil
}
