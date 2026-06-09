package service

import (
	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type SalesService struct {
	salesOrderRepo  *repository.SalesOrderRepository
	salesReturnRepo *repository.SalesReturnRepository
	inventoryRepo   *repository.InventoryRepository
	movementRepo    *repository.StockMovementRepository
	customerRepo    *repository.CustomerRepository
	warehouseRepo   *repository.WarehouseRepository
	productRepo     *repository.ProductRepository
}

func NewSalesService(
	salesOrderRepo *repository.SalesOrderRepository,
	salesReturnRepo *repository.SalesReturnRepository,
	inventoryRepo *repository.InventoryRepository,
	movementRepo *repository.StockMovementRepository,
	customerRepo *repository.CustomerRepository,
	warehouseRepo *repository.WarehouseRepository,
	productRepo *repository.ProductRepository,
) *SalesService {
	return &SalesService{
		salesOrderRepo:  salesOrderRepo,
		salesReturnRepo: salesReturnRepo,
		inventoryRepo:   inventoryRepo,
		movementRepo:    movementRepo,
		customerRepo:    customerRepo,
		warehouseRepo:   warehouseRepo,
		productRepo:     productRepo,
	}
}

func (s *SalesService) CreateOrder(req *model.SalesOrderCreateRequest, operator string) (*model.SalesOrder, error) {
	customer, err := s.customerRepo.GetByID(req.CustomerID)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, ErrCustomerNotFound
	}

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

	var totalAmount float64
	var items []model.SalesOrderItem
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(itemReq.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, ErrProductNotFound
		}

		unitPrice := itemReq.UnitPrice
		if unitPrice == 0 {
			unitPrice = product.SalePrice
		}
		amount := float64(itemReq.Quantity) * unitPrice
		totalAmount += amount

		items = append(items, model.SalesOrderItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: unitPrice,
			Amount:    amount,
			Remark:    itemReq.Remark,
		})
	}

	payAmount := totalAmount - req.DiscountAmount

	order := &model.SalesOrder{
		OrderNo:        utils.GenerateOrderNo("SO"),
		CustomerID:     req.CustomerID,
		WarehouseID:    req.WarehouseID,
		TotalAmount:    totalAmount,
		DiscountAmount: req.DiscountAmount,
		PayAmount:      payAmount,
		Status:         model.SalesStatusDraft,
		Operator:       operator,
		Remark:         req.Remark,
		Items:          items,
	}

	if err := s.salesOrderRepo.Create(order); err != nil {
		return nil, err
	}
	return s.salesOrderRepo.GetByID(order.ID)
}

func (s *SalesService) GetOrder(id int64) (*model.SalesOrder, error) {
	return s.salesOrderRepo.GetByID(id)
}

func (s *SalesService) SubmitOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.SalesStatusDraft {
		return ErrInvalidStatusTransition
	}
	return s.salesOrderRepo.UpdateStatus(id, model.SalesStatusPending)
}

func (s *SalesService) ApproveOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.SalesStatusPending {
		return ErrInvalidStatusTransition
	}
	return s.salesOrderRepo.UpdateStatus(id, model.SalesStatusApproved)
}

func (s *SalesService) ShipOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.SalesStatusApproved {
		return ErrInvalidStatusTransition
	}

	for _, item := range order.Items {
		inv, err := s.inventoryRepo.GetByProductAndWarehouse(item.ProductID, order.WarehouseID)
		if err != nil {
			return err
		}
		if inv == nil {
			return ErrInsufficientStock
		}
		availableQty := inv.Quantity - inv.LockedQuantity
		if availableQty < item.Quantity {
			return ErrInsufficientStock
		}
	}

	for _, item := range order.Items {
		inv, err := s.inventoryRepo.GetByProductAndWarehouse(item.ProductID, order.WarehouseID)
		if err != nil {
			return err
		}
		beforeQty := inv.Quantity

		if err := s.inventoryRepo.SubtractQuantity(item.ProductID, order.WarehouseID, item.Quantity); err != nil {
			return err
		}

		movement := &model.StockMovement{
			MovementNo:     utils.GenerateOrderNo("SM"),
			MovementType:   model.MovementTypeSalesOut,
			ProductID:      item.ProductID,
			WarehouseID:    order.WarehouseID,
			Quantity:       item.Quantity,
			BeforeQuantity: beforeQty,
			AfterQuantity:  beforeQty - item.Quantity,
			ReferenceNo:    order.OrderNo,
			ReferenceType:  "sales_order",
			Operator:       order.Operator,
		}
		if err := s.movementRepo.Create(movement); err != nil {
			return err
		}
	}

	return s.salesOrderRepo.UpdateStatus(id, model.SalesStatusShipped)
}

func (s *SalesService) CompleteOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.SalesStatusShipped {
		return ErrInvalidStatusTransition
	}
	return s.salesOrderRepo.UpdateStatus(id, model.SalesStatusCompleted)
}

func (s *SalesService) CancelOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status == model.SalesStatusCompleted || order.Status == model.SalesStatusShipped {
		return ErrCannotCancelCompleted
	}
	return s.salesOrderRepo.UpdateStatus(id, model.SalesStatusCancelled)
}

func (s *SalesService) ListOrders(req *model.SalesOrderListRequest) ([]model.SalesOrder, int64, error) {
	return s.salesOrderRepo.List(req)
}

func (s *SalesService) DeleteOrder(id int64) error {
	order, err := s.salesOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.SalesStatusDraft {
		return ErrCanOnlyDeleteDraft
	}
	return s.salesOrderRepo.Delete(id)
}

func (s *SalesService) CreateReturn(req *model.SalesReturnCreateRequest, operator string) (*model.SalesReturn, error) {
	order, err := s.salesOrderRepo.GetByID(req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}

	var totalAmount float64
	var items []model.SalesReturnItem
	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetByID(itemReq.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, ErrProductNotFound
		}

		unitPrice := itemReq.UnitPrice
		if unitPrice == 0 {
			unitPrice = product.SalePrice
		}
		amount := float64(itemReq.Quantity) * unitPrice
		totalAmount += amount

		items = append(items, model.SalesReturnItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: unitPrice,
			Amount:    amount,
			Remark:    itemReq.Remark,
		})
	}

	ret := &model.SalesReturn{
		ReturnNo:    utils.GenerateOrderNo("SR"),
		OrderID:     req.OrderID,
		CustomerID:  order.CustomerID,
		WarehouseID: order.WarehouseID,
		TotalAmount: totalAmount,
		Status:      model.SalesStatusDraft,
		Operator:    operator,
		Remark:      req.Remark,
		Items:       items,
	}

	if err := s.salesReturnRepo.Create(ret); err != nil {
		return nil, err
	}
	return s.salesReturnRepo.GetByID(ret.ID)
}

func (s *SalesService) GetReturn(id int64) (*model.SalesReturn, error) {
	return s.salesReturnRepo.GetByID(id)
}

func (s *SalesService) ApproveReturn(id int64) error {
	ret, err := s.salesReturnRepo.GetByID(id)
	if err != nil {
		return err
	}
	if ret == nil {
		return ErrReturnNotFound
	}
	if ret.Status != model.SalesStatusPending {
		return ErrInvalidStatusTransition
	}

	for _, item := range ret.Items {
		inv, err := s.inventoryRepo.GetByProductAndWarehouse(item.ProductID, ret.WarehouseID)
		if err != nil {
			return err
		}
		beforeQty := 0
		if inv != nil {
			beforeQty = inv.Quantity
		}

		if err := s.inventoryRepo.AddQuantity(item.ProductID, ret.WarehouseID, item.Quantity); err != nil {
			return err
		}

		movement := &model.StockMovement{
			MovementNo:     utils.GenerateOrderNo("SM"),
			MovementType:   model.MovementTypeSalesIn,
			ProductID:      item.ProductID,
			WarehouseID:    ret.WarehouseID,
			Quantity:       item.Quantity,
			BeforeQuantity: beforeQty,
			AfterQuantity:  beforeQty + item.Quantity,
			ReferenceNo:    ret.ReturnNo,
			ReferenceType:  "sales_return",
			Operator:       ret.Operator,
		}
		if err := s.movementRepo.Create(movement); err != nil {
			return err
		}
	}

	return s.salesReturnRepo.UpdateStatus(id, model.SalesStatusCompleted)
}

func (s *SalesService) SubmitReturn(id int64) error {
	ret, err := s.salesReturnRepo.GetByID(id)
	if err != nil {
		return err
	}
	if ret == nil {
		return ErrReturnNotFound
	}
	if ret.Status != model.SalesStatusDraft {
		return ErrInvalidStatusTransition
	}
	return s.salesReturnRepo.UpdateStatus(id, model.SalesStatusPending)
}

func (s *SalesService) ListReturns(req *model.SalesReturnListRequest) ([]model.SalesReturn, int64, error) {
	return s.salesReturnRepo.List(req)
}

var (
	ErrCustomerNotFound   = &ServiceError{Code: 5001, Message: "客户不存在"}
	ErrInsufficientStock  = &ServiceError{Code: 5002, Message: "库存不足"}
)
