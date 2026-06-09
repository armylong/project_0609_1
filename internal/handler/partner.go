package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type SupplierHandler struct {
	supplierService *service.SupplierService
}

func NewSupplierHandler(supplierService *service.SupplierService) *SupplierHandler {
	return &SupplierHandler{supplierService: supplierService}
}

func (h *SupplierHandler) Create(c *gin.Context) {
	var req model.SupplierCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	sup, err := h.supplierService.Create(&req)
	if err != nil {
		response.Error(c, 4301, err.Error())
		return
	}

	response.Success(c, sup)
}

func (h *SupplierHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	sup, err := h.supplierService.GetByID(id)
	if err != nil {
		response.InternalError(c, "获取供应商失败")
		return
	}
	if sup == nil {
		response.NotFound(c, "供应商不存在")
		return
	}

	response.Success(c, sup)
}

func (h *SupplierHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.SupplierUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	sup, err := h.supplierService.Update(id, &req)
	if err != nil {
		response.Error(c, 4302, err.Error())
		return
	}

	response.Success(c, sup)
}

func (h *SupplierHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.supplierService.Delete(id); err != nil {
		response.Error(c, 4303, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *SupplierHandler) List(c *gin.Context) {
	var req model.SupplierListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	suppliers, total, err := h.supplierService.List(&req)
	if err != nil {
		response.InternalError(c, "获取供应商列表失败")
		return
	}

	response.SuccessPage(c, suppliers, total, req.Page, req.PageSize)
}

type CustomerHandler struct {
	customerService *service.CustomerService
}

func NewCustomerHandler(customerService *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{customerService: customerService}
}

func (h *CustomerHandler) Create(c *gin.Context) {
	var req model.CustomerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	cus, err := h.customerService.Create(&req)
	if err != nil {
		response.Error(c, 4401, err.Error())
		return
	}

	response.Success(c, cus)
}

func (h *CustomerHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	cus, err := h.customerService.GetByID(id)
	if err != nil {
		response.InternalError(c, "获取客户失败")
		return
	}
	if cus == nil {
		response.NotFound(c, "客户不存在")
		return
	}

	response.Success(c, cus)
}

func (h *CustomerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.CustomerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	cus, err := h.customerService.Update(id, &req)
	if err != nil {
		response.Error(c, 4402, err.Error())
		return
	}

	response.Success(c, cus)
}

func (h *CustomerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.customerService.Delete(id); err != nil {
		response.Error(c, 4403, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *CustomerHandler) List(c *gin.Context) {
	var req model.CustomerListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	customers, total, err := h.customerService.List(&req)
	if err != nil {
		response.InternalError(c, "获取客户列表失败")
		return
	}

	response.SuccessPage(c, customers, total, req.Page, req.PageSize)
}
