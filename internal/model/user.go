package model

import "time"

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	RealName  string    `json:"real_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserCreateRequest struct {
	Username string `json:"username" validate:"required,min=3,max=64"`
	Password string `json:"password" validate:"required,min=6"`
	RealName string `json:"real_name"`
	Email    string `json:"email" validate:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role" validate:"required"`
}

type UserUpdateRequest struct {
	RealName string `json:"real_name"`
	Email    string `json:"email" validate:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   *int   `json:"status"`
}

type UserLoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

type UserListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Keyword  string `json:"keyword" form:"keyword"`
	Role     string `json:"role" form:"role"`
	Status   *int   `json:"status" form:"status"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	ExpireAt string `json:"expire_at"`
	User     User   `json:"user"`
}

const (
	RoleAdmin     = "admin"
	RoleManager   = "manager"
	RoleStaff     = "staff"
	RoleAccountant = "accountant"
	RoleWarehouse  = "warehouse"
)

var ValidRoles = []string{RoleAdmin, RoleManager, RoleStaff, RoleAccountant, RoleWarehouse}

const (
	UserStatusActive  = 1
	UserStatusDisabled = 0
)
