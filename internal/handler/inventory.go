package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type InventoryHandler struct {
	inventoryService *service.InventoryService
}

func NewInventoryHandler(inventoryService *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: inventoryService}
}

func (h *InventoryHandler) ListInventory(c *gin.Context) {
	var req model.InventoryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	inventories, total, err := h.inventoryService.ListInventory(&req)
	if err != nil {
		response.InternalError(c, "获取库存列表失败")
		return
	}

	response.SuccessPage(c, inventories, total, req.Page, req.PageSize)
}

func (h *InventoryHandler) GetInventory(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Query("product_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的产品ID")
		return
	}
	warehouseID, err := strconv.ParseInt(c.Query("warehouse_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的仓库ID")
		return
	}

	inv, err := h.inventoryService.GetInventory(productID, warehouseID)
	if err != nil {
		response.InternalError(c, "获取库存失败")
		return
	}
	if inv == nil {
		response.NotFound(c, "库存记录不存在")
		return
	}

	response.Success(c, inv)
}

func (h *InventoryHandler) ListMovements(c *gin.Context) {
	var req model.StockMovementListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	movements, total, err := h.inventoryService.ListMovements(&req)
	if err != nil {
		response.InternalError(c, "获取库存流水失败")
		return
	}

	response.SuccessPage(c, movements, total, req.Page, req.PageSize)
}

func (h *InventoryHandler) CreateStockCheck(c *gin.Context) {
	var req model.StockCheckCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	check, err := h.inventoryService.CreateStockCheck(&req, operator.(string))
	if err != nil {
		response.Error(c, 4701, err.Error())
		return
	}

	response.Success(c, check)
}

func (h *InventoryHandler) GetStockCheck(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	check, err := h.inventoryService.GetStockCheck(id)
	if err != nil {
		response.InternalError(c, "获取盘点单失败")
		return
	}
	if check == nil {
		response.NotFound(c, "盘点单不存在")
		return
	}

	response.Success(c, check)
}

func (h *InventoryHandler) CompleteStockCheck(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.inventoryService.CompleteStockCheck(id); err != nil {
		response.Error(c, 4702, err.Error())
		return
	}

	response.SuccessWithMessage(c, "盘点完成", nil)
}

func (h *InventoryHandler) CancelStockCheck(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.inventoryService.CancelStockCheck(id); err != nil {
		response.Error(c, 4703, err.Error())
		return
	}

	response.SuccessWithMessage(c, "取消成功", nil)
}

func (h *InventoryHandler) ListStockChecks(c *gin.Context) {
	var req model.StockCheckListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	checks, total, err := h.inventoryService.ListStockChecks(&req)
	if err != nil {
		response.InternalError(c, "获取盘点单列表失败")
		return
	}

	response.SuccessPage(c, checks, total, req.Page, req.PageSize)
}

type FinanceHandler struct {
	financeService *service.FinanceService
}

func NewFinanceHandler(financeService *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{financeService: financeService}
}

func (h *FinanceHandler) CreatePayment(c *gin.Context) {
	var req model.PaymentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	payment, err := h.financeService.CreatePayment(&req, operator.(string))
	if err != nil {
		response.Error(c, 4801, err.Error())
		return
	}

	response.Success(c, payment)
}

func (h *FinanceHandler) GetPayment(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	payment, err := h.financeService.GetPayment(id)
	if err != nil {
		response.InternalError(c, "获取付款记录失败")
		return
	}
	if payment == nil {
		response.NotFound(c, "付款记录不存在")
		return
	}

	response.Success(c, payment)
}

func (h *FinanceHandler) ListPayments(c *gin.Context) {
	var req model.PaymentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	payments, total, err := h.financeService.ListPayments(&req)
	if err != nil {
		response.InternalError(c, "获取付款列表失败")
		return
	}

	response.SuccessPage(c, payments, total, req.Page, req.PageSize)
}

func (h *FinanceHandler) CreateReceipt(c *gin.Context) {
	var req model.ReceiptCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	operator, _ := c.Get("username")
	receipt, err := h.financeService.CreateReceipt(&req, operator.(string))
	if err != nil {
		response.Error(c, 4802, err.Error())
		return
	}

	response.Success(c, receipt)
}

func (h *FinanceHandler) GetReceipt(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	receipt, err := h.financeService.GetReceipt(id)
	if err != nil {
		response.InternalError(c, "获取收款记录失败")
		return
	}
	if receipt == nil {
		response.NotFound(c, "收款记录不存在")
		return
	}

	response.Success(c, receipt)
}

func (h *FinanceHandler) ListReceipts(c *gin.Context) {
	var req model.ReceiptListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	receipts, total, err := h.financeService.ListReceipts(&req)
	if err != nil {
		response.InternalError(c, "获取收款列表失败")
		return
	}

	response.SuccessPage(c, receipts, total, req.Page, req.PageSize)
}

func (h *FinanceHandler) ListAccounts(c *gin.Context) {
	var req model.AccountListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	accounts, total, err := h.financeService.ListAccounts(&req)
	if err != nil {
		response.InternalError(c, "获取账目列表失败")
		return
	}

	response.SuccessPage(c, accounts, total, req.Page, req.PageSize)
}

func (h *FinanceHandler) GetFinanceReport(c *gin.Context) {
	report, err := h.financeService.GetFinanceReport()
	if err != nil {
		response.InternalError(c, "获取财务报表失败")
		return
	}

	response.Success(c, report)
}

func (h *FinanceHandler) ListOperationLogs(c *gin.Context) {
	var req model.OperationLogListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	logs, total, err := h.financeService.ListOperationLogs(&req)
	if err != nil {
		response.InternalError(c, "获取操作日志失败")
		return
	}

	response.SuccessPage(c, logs, total, req.Page, req.PageSize)
}
