package model

import "time"

type Product struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Code          string    `json:"code"`
	CategoryID    int64     `json:"category_id"`
	CategoryName  string    `json:"category_name,omitempty"`
	Unit          string    `json:"unit"`
	Spec          string    `json:"spec"`
	PurchasePrice float64   `json:"purchase_price"`
	SalePrice     float64   `json:"sale_price"`
	MinStock      int       `json:"min_stock"`
	MaxStock      int       `json:"max_stock"`
	Status        int       `json:"status"`
	Remark        string    `json:"remark"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ProductCategory struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ParentID  int64     `json:"parent_id"`
	SortOrder int       `json:"sort_order"`
	Status    int       `json:"status"`
	Children  []ProductCategory `json:"children,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProductCreateRequest struct {
	Name          string  `json:"name" validate:"required"`
	Code          string  `json:"code" validate:"required"`
	CategoryID    int64   `json:"category_id" validate:"required"`
	Unit          string  `json:"unit"`
	Spec          string  `json:"spec"`
	PurchasePrice float64 `json:"purchase_price"`
	SalePrice     float64 `json:"sale_price"`
	MinStock      int     `json:"min_stock"`
	MaxStock      int     `json:"max_stock"`
	Remark        string  `json:"remark"`
}

type ProductUpdateRequest struct {
	Name          string  `json:"name"`
	CategoryID    int64   `json:"category_id"`
	Unit          string  `json:"unit"`
	Spec          string  `json:"spec"`
	PurchasePrice float64 `json:"purchase_price"`
	SalePrice     float64 `json:"sale_price"`
	MinStock      int     `json:"min_stock"`
	MaxStock      int     `json:"max_stock"`
	Status        *int    `json:"status"`
	Remark        string  `json:"remark"`
}

type ProductListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	Keyword    string `json:"keyword" form:"keyword"`
	CategoryID int64  `json:"category_id" form:"category_id"`
	Status     *int   `json:"status" form:"status"`
}

type CategoryCreateRequest struct {
	Name      string `json:"name" validate:"required"`
	ParentID  int64  `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
}

type CategoryUpdateRequest struct {
	Name      string `json:"name"`
	ParentID  int64  `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
	Status    *int   `json:"status"`
}

const (
	ProductStatusActive   = 1
	ProductStatusDisabled = 0
)

const (
	CategoryStatusActive   = 1
	CategoryStatusDisabled = 0
)
