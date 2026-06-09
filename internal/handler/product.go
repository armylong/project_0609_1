package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req model.ProductCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	product, err := h.productService.CreateProduct(&req)
	if err != nil {
		response.Error(c, 4101, err.Error())
		return
	}

	response.Success(c, product)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	product, err := h.productService.GetProduct(id)
	if err != nil {
		response.InternalError(c, "获取产品失败")
		return
	}
	if product == nil {
		response.NotFound(c, "产品不存在")
		return
	}

	response.Success(c, product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.ProductUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	product, err := h.productService.UpdateProduct(id, &req)
	if err != nil {
		response.Error(c, 4102, err.Error())
		return
	}

	response.Success(c, product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.productService.DeleteProduct(id); err != nil {
		response.Error(c, 4103, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	var req model.ProductListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	products, total, err := h.productService.ListProducts(&req)
	if err != nil {
		response.InternalError(c, "获取产品列表失败")
		return
	}

	response.SuccessPage(c, products, total, req.Page, req.PageSize)
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	products, err := h.productService.GetAllProducts()
	if err != nil {
		response.InternalError(c, "获取产品列表失败")
		return
	}

	response.Success(c, products)
}

func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var req model.CategoryCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	cat, err := h.productService.CreateCategory(&req)
	if err != nil {
		response.Error(c, 4104, err.Error())
		return
	}

	response.Success(c, cat)
}

func (h *ProductHandler) GetCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	cat, err := h.productService.GetCategory(id)
	if err != nil {
		response.InternalError(c, "获取分类失败")
		return
	}
	if cat == nil {
		response.NotFound(c, "分类不存在")
		return
	}

	response.Success(c, cat)
}

func (h *ProductHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.CategoryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	cat, err := h.productService.UpdateCategory(id, &req)
	if err != nil {
		response.Error(c, 4105, err.Error())
		return
	}

	response.Success(c, cat)
}

func (h *ProductHandler) DeleteCategory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.productService.DeleteCategory(id); err != nil {
		response.Error(c, 4106, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *ProductHandler) ListCategories(c *gin.Context) {
	categories, err := h.productService.ListCategories()
	if err != nil {
		response.InternalError(c, "获取分类列表失败")
		return
	}

	response.Success(c, categories)
}

func (h *ProductHandler) GetCategoryTree(c *gin.Context) {
	tree, err := h.productService.GetCategoryTree()
	if err != nil {
		response.InternalError(c, "获取分类树失败")
		return
	}

	response.Success(c, tree)
}

type WarehouseHandler struct {
	warehouseService *service.WarehouseService
}

func NewWarehouseHandler(warehouseService *service.WarehouseService) *WarehouseHandler {
	return &WarehouseHandler{warehouseService: warehouseService}
}

func (h *WarehouseHandler) Create(c *gin.Context) {
	var req model.WarehouseCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	wh, err := h.warehouseService.Create(&req)
	if err != nil {
		response.Error(c, 4201, err.Error())
		return
	}

	response.Success(c, wh)
}

func (h *WarehouseHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	wh, err := h.warehouseService.GetByID(id)
	if err != nil {
		response.InternalError(c, "获取仓库失败")
		return
	}
	if wh == nil {
		response.NotFound(c, "仓库不存在")
		return
	}

	response.Success(c, wh)
}

func (h *WarehouseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.WarehouseUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	wh, err := h.warehouseService.Update(id, &req)
	if err != nil {
		response.Error(c, 4202, err.Error())
		return
	}

	response.Success(c, wh)
}

func (h *WarehouseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.warehouseService.Delete(id); err != nil {
		response.Error(c, 4203, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *WarehouseHandler) List(c *gin.Context) {
	var req model.WarehouseListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	warehouses, total, err := h.warehouseService.List(&req)
	if err != nil {
		response.InternalError(c, "获取仓库列表失败")
		return
	}

	response.SuccessPage(c, warehouses, total, req.Page, req.PageSize)
}

func (h *WarehouseHandler) GetAll(c *gin.Context) {
	warehouses, err := h.warehouseService.GetAll()
	if err != nil {
		response.InternalError(c, "获取仓库列表失败")
		return
	}

	response.Success(c, warehouses)
}
