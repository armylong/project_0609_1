package handler

import (
	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type ReportHandler struct {
	reportService *service.ReportService
}

func NewReportHandler(reportService *service.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

func (h *ReportHandler) GetDashboard(c *gin.Context) {
	stats, err := h.reportService.GetDashboard()
	if err != nil {
		response.InternalError(c, "获取仪表盘数据失败")
		return
	}

	response.Success(c, stats)
}

func (h *ReportHandler) GetSalesReport(c *gin.Context) {
	var req model.ReportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	reports, err := h.reportService.GetSalesReport(&req)
	if err != nil {
		response.InternalError(c, "获取销售报表失败")
		return
	}

	response.Success(c, reports)
}

func (h *ReportHandler) GetPurchaseReport(c *gin.Context) {
	var req model.ReportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	reports, err := h.reportService.GetPurchaseReport(&req)
	if err != nil {
		response.InternalError(c, "获取采购报表失败")
		return
	}

	response.Success(c, reports)
}

func (h *ReportHandler) GetInventoryReport(c *gin.Context) {
	reports, err := h.reportService.GetInventoryReport()
	if err != nil {
		response.InternalError(c, "获取库存报表失败")
		return
	}

	response.Success(c, reports)
}
