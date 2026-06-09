package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type PurchaseHandler struct {
	purchaseService *service.PurchaseService
}

func NewPurchaseHandler(purchaseService *service.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{purchaseService: purchaseService}
}

func (h *PurchaseHandler) CreateOrder(c *gin.Context) {
	var req model.PurchaseOrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	order, err := h.purchaseService.CreateOrder(&req, operator.(string))
	if err != nil {
		response.Error(c, 4501, err.Error())
		return
	}

	response.Success(c, order)
}

func (h *PurchaseHandler) GetOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	order, err := h.purchaseService.GetOrder(id)
	if err != nil {
		response.InternalError(c, "获取采购订单失败")
		return
	}
	if order == nil {
		response.NotFound(c, "采购订单不存在")
		return
	}

	response.Success(c, order)
}

func (h *PurchaseHandler) SubmitOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.SubmitOrder(id); err != nil {
		response.Error(c, 4502, err.Error())
		return
	}

	response.SuccessWithMessage(c, "提交成功", nil)
}

func (h *PurchaseHandler) ApproveOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.ApproveOrder(id); err != nil {
		response.Error(c, 4503, err.Error())
		return
	}

	response.SuccessWithMessage(c, "审批成功", nil)
}

func (h *PurchaseHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.CancelOrder(id); err != nil {
		response.Error(c, 4504, err.Error())
		return
	}

	response.SuccessWithMessage(c, "取消成功", nil)
}

func (h *PurchaseHandler) DeleteOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.DeleteOrder(id); err != nil {
		response.Error(c, 4505, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *PurchaseHandler) ListOrders(c *gin.Context) {
	var req model.PurchaseOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	orders, total, err := h.purchaseService.ListOrders(&req)
	if err != nil {
		response.InternalError(c, "获取采购订单列表失败")
		return
	}

	response.SuccessPage(c, orders, total, req.Page, req.PageSize)
}

func (h *PurchaseHandler) CreateReturn(c *gin.Context) {
	var req model.PurchaseReturnCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	ret, err := h.purchaseService.CreateReturn(&req, operator.(string))
	if err != nil {
		response.Error(c, 4506, err.Error())
		return
	}

	response.Success(c, ret)
}

func (h *PurchaseHandler) GetReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	ret, err := h.purchaseService.GetReturn(id)
	if err != nil {
		response.InternalError(c, "获取采购退货单失败")
		return
	}
	if ret == nil {
		response.NotFound(c, "采购退货单不存在")
		return
	}

	response.Success(c, ret)
}

func (h *PurchaseHandler) SubmitReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.SubmitReturn(id); err != nil {
		response.Error(c, 4507, err.Error())
		return
	}

	response.SuccessWithMessage(c, "提交成功", nil)
}

func (h *PurchaseHandler) ApproveReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.purchaseService.ApproveReturn(id); err != nil {
		response.Error(c, 4508, err.Error())
		return
	}

	response.SuccessWithMessage(c, "审批成功", nil)
}

func (h *PurchaseHandler) ListReturns(c *gin.Context) {
	var req model.PurchaseReturnListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	returns, total, err := h.purchaseService.ListReturns(&req)
	if err != nil {
		response.InternalError(c, "获取采购退货列表失败")
		return
	}

	response.SuccessPage(c, returns, total, req.Page, req.PageSize)
}

type SalesHandler struct {
	salesService *service.SalesService
}

func NewSalesHandler(salesService *service.SalesService) *SalesHandler {
	return &SalesHandler{salesService: salesService}
}

func (h *SalesHandler) CreateOrder(c *gin.Context) {
	var req model.SalesOrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	order, err := h.salesService.CreateOrder(&req, operator.(string))
	if err != nil {
		response.Error(c, 4601, err.Error())
		return
	}

	response.Success(c, order)
}

func (h *SalesHandler) GetOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	order, err := h.salesService.GetOrder(id)
	if err != nil {
		response.InternalError(c, "获取销售订单失败")
		return
	}
	if order == nil {
		response.NotFound(c, "销售订单不存在")
		return
	}

	response.Success(c, order)
}

func (h *SalesHandler) SubmitOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.SubmitOrder(id); err != nil {
		response.Error(c, 4602, err.Error())
		return
	}

	response.SuccessWithMessage(c, "提交成功", nil)
}

func (h *SalesHandler) ApproveOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.ApproveOrder(id); err != nil {
		response.Error(c, 4603, err.Error())
		return
	}

	response.SuccessWithMessage(c, "审批成功", nil)
}

func (h *SalesHandler) ShipOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.ShipOrder(id); err != nil {
		response.Error(c, 4604, err.Error())
		return
	}

	response.SuccessWithMessage(c, "出库成功", nil)
}

func (h *SalesHandler) CompleteOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.CompleteOrder(id); err != nil {
		response.Error(c, 4605, err.Error())
		return
	}

	response.SuccessWithMessage(c, "完成成功", nil)
}

func (h *SalesHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.CancelOrder(id); err != nil {
		response.Error(c, 4606, err.Error())
		return
	}

	response.SuccessWithMessage(c, "取消成功", nil)
}

func (h *SalesHandler) DeleteOrder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.DeleteOrder(id); err != nil {
		response.Error(c, 4607, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *SalesHandler) ListOrders(c *gin.Context) {
	var req model.SalesOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	orders, total, err := h.salesService.ListOrders(&req)
	if err != nil {
		response.InternalError(c, "获取销售订单列表失败")
		return
	}

	response.SuccessPage(c, orders, total, req.Page, req.PageSize)
}

func (h *SalesHandler) CreateReturn(c *gin.Context) {
	var req model.SalesReturnCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	ret, err := h.salesService.CreateReturn(&req, operator.(string))
	if err != nil {
		response.Error(c, 4608, err.Error())
		return
	}

	response.Success(c, ret)
}

func (h *SalesHandler) GetReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	ret, err := h.salesService.GetReturn(id)
	if err != nil {
		response.InternalError(c, "获取销售退货单失败")
		return
	}
	if ret == nil {
		response.NotFound(c, "销售退货单不存在")
		return
	}

	response.Success(c, ret)
}

func (h *SalesHandler) SubmitReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.SubmitReturn(id); err != nil {
		response.Error(c, 4609, err.Error())
		return
	}

	response.SuccessWithMessage(c, "提交成功", nil)
}

func (h *SalesHandler) ApproveReturn(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.salesService.ApproveReturn(id); err != nil {
		response.Error(c, 4610, err.Error())
		return
	}

	response.SuccessWithMessage(c, "审批成功", nil)
}

func (h *SalesHandler) ListReturns(c *gin.Context) {
	var req model.SalesReturnListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	returns, total, err := h.salesService.ListReturns(&req)
	if err != nil {
		response.InternalError(c, "获取销售退货列表失败")
		return
	}

	response.SuccessPage(c, returns, total, req.Page, req.PageSize)
}
