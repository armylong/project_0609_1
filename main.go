package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/config"
	"erp-system_zzl/internal/handler"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/internal/router"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/database"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Printf("Warning: failed to load config file, using defaults: %v", err)
		cfg = config.Get()
	}

	db, err := database.Init(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	warehouseRepo := repository.NewWarehouseRepository(db)
	supplierRepo := repository.NewSupplierRepository(db)
	customerRepo := repository.NewCustomerRepository(db)
	purchaseOrderRepo := repository.NewPurchaseOrderRepository(db)
	purchaseReturnRepo := repository.NewPurchaseReturnRepository(db)
	salesOrderRepo := repository.NewSalesOrderRepository(db)
	salesReturnRepo := repository.NewSalesReturnRepository(db)
	inventoryRepo := repository.NewInventoryRepository(db)
	movementRepo := repository.NewStockMovementRepository(db)
	stockCheckRepo := repository.NewStockCheckRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	receiptRepo := repository.NewReceiptRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	logRepo := repository.NewOperationLogRepository(db)

	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	warehouseService := service.NewWarehouseService(warehouseRepo)
	supplierService := service.NewSupplierService(supplierRepo)
	customerService := service.NewCustomerService(customerRepo)
	purchaseService := service.NewPurchaseService(
		purchaseOrderRepo, purchaseReturnRepo, inventoryRepo,
		movementRepo, supplierRepo, warehouseRepo, productRepo,
	)
	salesService := service.NewSalesService(
		salesOrderRepo, salesReturnRepo, inventoryRepo,
		movementRepo, customerRepo, warehouseRepo, productRepo,
	)
	inventoryService := service.NewInventoryService(
		inventoryRepo, movementRepo, stockCheckRepo,
		productRepo, warehouseRepo,
	)
	financeService := service.NewFinanceService(paymentRepo, receiptRepo, accountRepo, logRepo)
	reportService := service.NewReportService(
		db, productRepo, supplierRepo, customerRepo,
		inventoryRepo, salesOrderRepo, purchaseOrderRepo,
	)

	authHandler := handler.NewAuthHandler(authService, userService)
	userHandler := handler.NewUserHandler(userService)
	productHandler := handler.NewProductHandler(productService)
	warehouseHandler := handler.NewWarehouseHandler(warehouseService)
	supplierHandler := handler.NewSupplierHandler(supplierService)
	customerHandler := handler.NewCustomerHandler(customerService)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService)
	salesHandler := handler.NewSalesHandler(salesService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	financeHandler := handler.NewFinanceHandler(financeService)
	reportHandler := handler.NewReportHandler(reportService)

	gin.SetMode(cfg.Server.Mode)
	engine := gin.New()

	r := router.NewRouter(
		engine, authService,
		authHandler, userHandler, productHandler,
		warehouseHandler, supplierHandler, customerHandler,
		purchaseHandler, salesHandler, inventoryHandler,
		financeHandler, reportHandler,
	)
	r.Setup()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("ERP System starting on %s", addr)

	go func() {
		if err := engine.Run(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("ERP System shutting down...")
}
