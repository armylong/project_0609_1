package service

import (
	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type InventoryService struct {
	inventoryRepo *repository.InventoryRepository
	movementRepo  *repository.StockMovementRepository
	stockCheckRepo *repository.StockCheckRepository
	productRepo   *repository.ProductRepository
	warehouseRepo *repository.WarehouseRepository
}

func NewInventoryService(
	inventoryRepo *repository.InventoryRepository,
	movementRepo *repository.StockMovementRepository,
	stockCheckRepo *repository.StockCheckRepository,
	productRepo *repository.ProductRepository,
	warehouseRepo *repository.WarehouseRepository,
) *InventoryService {
	return &InventoryService{
		inventoryRepo:  inventoryRepo,
		movementRepo:   movementRepo,
		stockCheckRepo: stockCheckRepo,
		productRepo:    productRepo,
		warehouseRepo:  warehouseRepo,
	}
}

func (s *InventoryService) ListInventory(req *model.InventoryListRequest) ([]model.Inventory, int64, error) {
	return s.inventoryRepo.List(req)
}

func (s *InventoryService) GetInventory(productID, warehouseID int64) (*model.Inventory, error) {
	return s.inventoryRepo.GetByProductAndWarehouse(productID, warehouseID)
}

func (s *InventoryService) ListMovements(req *model.StockMovementListRequest) ([]model.StockMovement, int64, error) {
	return s.movementRepo.List(req)
}

func (s *InventoryService) CreateStockCheck(req *model.StockCheckCreateRequest, operator string) (*model.StockCheck, error) {
	warehouse, err := s.warehouseRepo.GetByID(req.WarehouseID)
	if err != nil {
		return nil, err
	}
	if warehouse == nil {
		return nil, ErrWarehouseNotFound
	}

	if len(req.Items) == 0 {
		return nil, ErrOrderItemsEmpty
	}

	var items []model.StockCheckItem
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(itemReq.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, ErrProductNotFound
		}

		inv, err := s.inventoryRepo.GetByProductAndWarehouse(itemReq.ProductID, req.WarehouseID)
		systemQty := 0
		if inv != nil {
			systemQty = inv.Quantity
		}

		diffQty := itemReq.ActualQuantity - systemQty

		items = append(items, model.StockCheckItem{
			ProductID:      itemReq.ProductID,
			SystemQuantity: systemQty,
			ActualQuantity: itemReq.ActualQuantity,
			DiffQuantity:   diffQty,
			Remark:         itemReq.Remark,
		})
	}

	check := &model.StockCheck{
		CheckNo:     utils.GenerateOrderNo("SC"),
		WarehouseID: req.WarehouseID,
		Status:      model.StockCheckStatusDraft,
		Operator:    operator,
		Remark:      req.Remark,
		Items:       items,
	}

	if err := s.stockCheckRepo.Create(check); err != nil {
		return nil, err
	}
	return s.stockCheckRepo.GetByID(check.ID)
}

func (s *InventoryService) GetStockCheck(id int64) (*model.StockCheck, error) {
	return s.stockCheckRepo.GetByID(id)
}

func (s *InventoryService) CompleteStockCheck(id int64) error {
	check, err := s.stockCheckRepo.GetByID(id)
	if err != nil {
		return err
	}
	if check == nil {
		return ErrStockCheckNotFound
	}
	if check.Status != model.StockCheckStatusDraft {
		return ErrInvalidStatusTransition
	}

	for _, item := range check.Items {
		if item.DiffQuantity == 0 {
			continue
		}

		inv, err := s.inventoryRepo.GetByProductAndWarehouse(item.ProductID, check.WarehouseID)
		if err != nil {
			return err
		}
		beforeQty := 0
		if inv != nil {
			beforeQty = inv.Quantity
		}

		if item.DiffQuantity > 0 {
			if err := s.inventoryRepo.AddQuantity(item.ProductID, check.WarehouseID, item.DiffQuantity); err != nil {
				return err
			}
		} else {
			if err := s.inventoryRepo.SubtractQuantity(item.ProductID, check.WarehouseID, -item.DiffQuantity); err != nil {
				return err
			}
		}

		movementType := model.MovementTypeCheckIn
		if item.DiffQuantity < 0 {
			movementType = model.MovementTypeCheckOut
		}

		movement := &model.StockMovement{
			MovementNo:     utils.GenerateOrderNo("SM"),
			MovementType:   movementType,
			ProductID:      item.ProductID,
			WarehouseID:    check.WarehouseID,
			Quantity:       item.DiffQuantity,
			BeforeQuantity: beforeQty,
			AfterQuantity:  beforeQty + item.DiffQuantity,
			ReferenceNo:    check.CheckNo,
			ReferenceType:  "stock_check",
			Operator:       check.Operator,
		}
		if err := s.movementRepo.Create(movement); err != nil {
			return err
		}
	}

	return s.stockCheckRepo.UpdateStatus(id, model.StockCheckStatusCompleted)
}

func (s *InventoryService) ListStockChecks(req *model.StockCheckListRequest) ([]model.StockCheck, int64, error) {
	return s.stockCheckRepo.List(req)
}

func (s *InventoryService) CancelStockCheck(id int64) error {
	check, err := s.stockCheckRepo.GetByID(id)
	if err != nil {
		return err
	}
	if check == nil {
		return ErrStockCheckNotFound
	}
	if check.Status != model.StockCheckStatusDraft {
		return ErrInvalidStatusTransition
	}
	return s.stockCheckRepo.UpdateStatus(id, model.StockCheckStatusCancelled)
}

var (
	ErrStockCheckNotFound = &ServiceError{Code: 6001, Message: "盘点单不存在"}
)
