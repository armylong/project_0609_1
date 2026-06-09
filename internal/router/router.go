package router

import (
	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/handler"
	"erp-system_zzl/internal/middleware"
	"erp-system_zzl/internal/service"
)

type Router struct {
	engine          *gin.Engine
	authService     *service.AuthService
	authHandler     *handler.AuthHandler
	userHandler     *handler.UserHandler
	productHandler  *handler.ProductHandler
	warehouseHandler *handler.WarehouseHandler
	supplierHandler *handler.SupplierHandler
	customerHandler *handler.CustomerHandler
	purchaseHandler *handler.PurchaseHandler
	salesHandler    *handler.SalesHandler
	inventoryHandler *handler.InventoryHandler
	financeHandler  *handler.FinanceHandler
	reportHandler   *handler.ReportHandler
}

func NewRouter(
	engine *gin.Engine,
	authService *service.AuthService,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	warehouseHandler *handler.WarehouseHandler,
	supplierHandler *handler.SupplierHandler,
	customerHandler *handler.CustomerHandler,
	purchaseHandler *handler.PurchaseHandler,
	salesHandler *handler.SalesHandler,
	inventoryHandler *handler.InventoryHandler,
	financeHandler *handler.FinanceHandler,
	reportHandler *handler.ReportHandler,
) *Router {
	return &Router{
		engine:          engine,
		authService:     authService,
		authHandler:     authHandler,
		userHandler:     userHandler,
		productHandler:  productHandler,
		warehouseHandler: warehouseHandler,
		supplierHandler: supplierHandler,
		customerHandler: customerHandler,
		purchaseHandler: purchaseHandler,
		salesHandler:    salesHandler,
		inventoryHandler: inventoryHandler,
		financeHandler:  financeHandler,
		reportHandler:   reportHandler,
	}
}

func (r *Router) Setup() {
	r.engine.Use(middleware.CORSMiddleware())
	r.engine.Use(middleware.LoggerMiddleware())
	r.engine.Use(middleware.RecoveryMiddleware())

	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.engine.Group("/api/v1")
	{
		api.POST("/auth/login", r.authHandler.Login)

		authGroup := api.Group("").Use(middleware.AuthMiddleware(r.authService))
		{
			authGroup.GET("/auth/profile", r.authHandler.GetProfile)
			authGroup.PUT("/auth/password", r.authHandler.ChangePassword)
		}

		userGroup := api.Group("/users").Use(middleware.AuthMiddleware(r.authService))
		{
			userGroup.GET("", r.userHandler.List)
			userGroup.GET("/:id", r.userHandler.GetByID)
			userGroup.POST("", middleware.RoleMiddleware("admin", "manager"), r.userHandler.Create)
			userGroup.PUT("/:id", middleware.RoleMiddleware("admin", "manager"), r.userHandler.Update)
			userGroup.DELETE("/:id", middleware.RoleMiddleware("admin"), r.userHandler.Delete)
			userGroup.PUT("/:id/reset-password", middleware.RoleMiddleware("admin"), r.userHandler.ResetPassword)
		}

		productGroup := api.Group("/products").Use(middleware.AuthMiddleware(r.authService))
		{
			productGroup.GET("", r.productHandler.ListProducts)
			productGroup.GET("/all", r.productHandler.GetAllProducts)
			productGroup.GET("/:id", r.productHandler.GetProduct)
			productGroup.POST("", r.productHandler.CreateProduct)
			productGroup.PUT("/:id", r.productHandler.UpdateProduct)
			productGroup.DELETE("/:id", middleware.RoleMiddleware("admin", "manager"), r.productHandler.DeleteProduct)

			productGroup.GET("/categories", r.productHandler.ListCategories)
			productGroup.GET("/categories/tree", r.productHandler.GetCategoryTree)
			productGroup.GET("/categories/:id", r.productHandler.GetCategory)
			productGroup.POST("/categories", r.productHandler.CreateCategory)
			productGroup.PUT("/categories/:id", r.productHandler.UpdateCategory)
			productGroup.DELETE("/categories/:id", middleware.RoleMiddleware("admin", "manager"), r.productHandler.DeleteCategory)
		}

		warehouseGroup := api.Group("/warehouses").Use(middleware.AuthMiddleware(r.authService))
		{
			warehouseGroup.GET("", r.warehouseHandler.List)
			warehouseGroup.GET("/all", r.warehouseHandler.GetAll)
			warehouseGroup.GET("/:id", r.warehouseHandler.GetByID)
			warehouseGroup.POST("", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.warehouseHandler.Create)
			warehouseGroup.PUT("/:id", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.warehouseHandler.Update)
			warehouseGroup.DELETE("/:id", middleware.RoleMiddleware("admin"), r.warehouseHandler.Delete)
		}

		supplierGroup := api.Group("/suppliers").Use(middleware.AuthMiddleware(r.authService))
		{
			supplierGroup.GET("", r.supplierHandler.List)
			supplierGroup.GET("/:id", r.supplierHandler.GetByID)
			supplierGroup.POST("", r.supplierHandler.Create)
			supplierGroup.PUT("/:id", r.supplierHandler.Update)
			supplierGroup.DELETE("/:id", middleware.RoleMiddleware("admin", "manager"), r.supplierHandler.Delete)
		}

		customerGroup := api.Group("/customers").Use(middleware.AuthMiddleware(r.authService))
		{
			customerGroup.GET("", r.customerHandler.List)
			customerGroup.GET("/:id", r.customerHandler.GetByID)
			customerGroup.POST("", r.customerHandler.Create)
			customerGroup.PUT("/:id", r.customerHandler.Update)
			customerGroup.DELETE("/:id", middleware.RoleMiddleware("admin", "manager"), r.customerHandler.Delete)
		}

		purchaseGroup := api.Group("/purchases").Use(middleware.AuthMiddleware(r.authService))
		{
			purchaseGroup.GET("/orders", r.purchaseHandler.ListOrders)
			purchaseGroup.GET("/orders/:id", r.purchaseHandler.GetOrder)
			purchaseGroup.POST("/orders", r.purchaseHandler.CreateOrder)
			purchaseGroup.PUT("/orders/:id/submit", r.purchaseHandler.SubmitOrder)
			purchaseGroup.PUT("/orders/:id/approve", middleware.RoleMiddleware("admin", "manager"), r.purchaseHandler.ApproveOrder)
			purchaseGroup.PUT("/orders/:id/cancel", r.purchaseHandler.CancelOrder)
			purchaseGroup.DELETE("/orders/:id", r.purchaseHandler.DeleteOrder)

			purchaseGroup.GET("/returns", r.purchaseHandler.ListReturns)
			purchaseGroup.GET("/returns/:id", r.purchaseHandler.GetReturn)
			purchaseGroup.POST("/returns", r.purchaseHandler.CreateReturn)
			purchaseGroup.PUT("/returns/:id/submit", r.purchaseHandler.SubmitReturn)
			purchaseGroup.PUT("/returns/:id/approve", middleware.RoleMiddleware("admin", "manager"), r.purchaseHandler.ApproveReturn)
		}

		salesGroup := api.Group("/sales").Use(middleware.AuthMiddleware(r.authService))
		{
			salesGroup.GET("/orders", r.salesHandler.ListOrders)
			salesGroup.GET("/orders/:id", r.salesHandler.GetOrder)
			salesGroup.POST("/orders", r.salesHandler.CreateOrder)
			salesGroup.PUT("/orders/:id/submit", r.salesHandler.SubmitOrder)
			salesGroup.PUT("/orders/:id/approve", middleware.RoleMiddleware("admin", "manager"), r.salesHandler.ApproveOrder)
			salesGroup.PUT("/orders/:id/ship", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.salesHandler.ShipOrder)
			salesGroup.PUT("/orders/:id/complete", r.salesHandler.CompleteOrder)
			salesGroup.PUT("/orders/:id/cancel", r.salesHandler.CancelOrder)
			salesGroup.DELETE("/orders/:id", r.salesHandler.DeleteOrder)

			salesGroup.GET("/returns", r.salesHandler.ListReturns)
			salesGroup.GET("/returns/:id", r.salesHandler.GetReturn)
			salesGroup.POST("/returns", r.salesHandler.CreateReturn)
			salesGroup.PUT("/returns/:id/submit", r.salesHandler.SubmitReturn)
			salesGroup.PUT("/returns/:id/approve", middleware.RoleMiddleware("admin", "manager"), r.salesHandler.ApproveReturn)
		}

		inventoryGroup := api.Group("/inventory").Use(middleware.AuthMiddleware(r.authService))
		{
			inventoryGroup.GET("", r.inventoryHandler.ListInventory)
			inventoryGroup.GET("/detail", r.inventoryHandler.GetInventory)
			inventoryGroup.GET("/movements", r.inventoryHandler.ListMovements)

			inventoryGroup.GET("/checks", r.inventoryHandler.ListStockChecks)
			inventoryGroup.GET("/checks/:id", r.inventoryHandler.GetStockCheck)
			inventoryGroup.POST("/checks", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.inventoryHandler.CreateStockCheck)
			inventoryGroup.PUT("/checks/:id/complete", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.inventoryHandler.CompleteStockCheck)
			inventoryGroup.PUT("/checks/:id/cancel", middleware.RoleMiddleware("admin", "manager", "warehouse"), r.inventoryHandler.CancelStockCheck)
		}

		financeGroup := api.Group("/finance").Use(middleware.AuthMiddleware(r.authService))
		{
			financeGroup.GET("/payments", r.financeHandler.ListPayments)
			financeGroup.GET("/payments/:id", r.financeHandler.GetPayment)
			financeGroup.POST("/payments", middleware.RoleMiddleware("admin", "manager", "accountant"), r.financeHandler.CreatePayment)

			financeGroup.GET("/receipts", r.financeHandler.ListReceipts)
			financeGroup.GET("/receipts/:id", r.financeHandler.GetReceipt)
			financeGroup.POST("/receipts", middleware.RoleMiddleware("admin", "manager", "accountant"), r.financeHandler.CreateReceipt)

			financeGroup.GET("/accounts", r.financeHandler.ListAccounts)
			financeGroup.GET("/report", r.financeHandler.GetFinanceReport)
		}

		reportGroup := api.Group("/reports").Use(middleware.AuthMiddleware(r.authService))
		{
			reportGroup.GET("/dashboard", r.reportHandler.GetDashboard)
			reportGroup.GET("/sales", r.reportHandler.GetSalesReport)
			reportGroup.GET("/purchases", r.reportHandler.GetPurchaseReport)
			reportGroup.GET("/inventory", r.reportHandler.GetInventoryReport)
		}

		logGroup := api.Group("/logs").Use(middleware.AuthMiddleware(r.authService), middleware.RoleMiddleware("admin"))
		{
			logGroup.GET("/operations", r.financeHandler.ListOperationLogs)
		}
	}
}
