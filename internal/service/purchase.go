package service

import (
	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type PurchaseService struct {
	purchaseOrderRepo  *repository.PurchaseOrderRepository
	purchaseReturnRepo *repository.PurchaseReturnRepository
	inventoryRepo      *repository.InventoryRepository
	movementRepo       *repository.StockMovementRepository
	supplierRepo       *repository.SupplierRepository
	warehouseRepo      *repository.WarehouseRepository
	productRepo        *repository.ProductRepository
}

func NewPurchaseService(
	purchaseOrderRepo *repository.PurchaseOrderRepository,
	purchaseReturnRepo *repository.PurchaseReturnRepository,
	inventoryRepo *repository.InventoryRepository,
	movementRepo *repository.StockMovementRepository,
	supplierRepo *repository.SupplierRepository,
	warehouseRepo *repository.WarehouseRepository,
	productRepo *repository.ProductRepository,
) *PurchaseService {
	return &PurchaseService{
		purchaseOrderRepo:  purchaseOrderRepo,
		purchaseReturnRepo: purchaseReturnRepo,
		inventoryRepo:      inventoryRepo,
		movementRepo:       movementRepo,
		supplierRepo:       supplierRepo,
		warehouseRepo:      warehouseRepo,
		productRepo:        productRepo,
	}
}

func (s *PurchaseService) CreateOrder(req *model.PurchaseOrderCreateRequest, operator string) (*model.PurchaseOrder, error) {
	supplier, err := s.supplierRepo.GetByID(req.SupplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, ErrSupplierNotFound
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
	var items []model.PurchaseOrderItem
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
			unitPrice = product.PurchasePrice
		}
		amount := float64(itemReq.Quantity) * unitPrice
		totalAmount += amount

		items = append(items, model.PurchaseOrderItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: unitPrice,
			Amount:    amount,
			Remark:    itemReq.Remark,
		})
	}

	payAmount := totalAmount - req.DiscountAmount

	order := &model.PurchaseOrder{
		OrderNo:        utils.GenerateOrderNo("PO"),
		SupplierID:     req.SupplierID,
		WarehouseID:    req.WarehouseID,
		TotalAmount:    totalAmount,
		DiscountAmount: req.DiscountAmount,
		PayAmount:      payAmount,
		Status:         model.PurchaseStatusDraft,
		Operator:       operator,
		Remark:         req.Remark,
		Items:          items,
	}

	if err := s.purchaseOrderRepo.Create(order); err != nil {
		return nil, err
	}
	return s.purchaseOrderRepo.GetByID(order.ID)
}

func (s *PurchaseService) GetOrder(id int64) (*model.PurchaseOrder, error) {
	return s.purchaseOrderRepo.GetByID(id)
}

func (s *PurchaseService) UpdateOrderStatus(id int64, status string) error {
	if !utils.InStringSlice(model.PurchaseStatuses, status) {
		return ErrInvalidStatus
	}
	return s.purchaseOrderRepo.UpdateStatus(id, status)
}

func (s *PurchaseService) ApproveOrder(id int64) error {
	order, err := s.purchaseOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.PurchaseStatusPending {
		return ErrInvalidStatusTransition
	}

	for _, item := range order.Items {
		inv, err := s.inventoryRepo.GetByProductAndWarehouse(item.ProductID, order.WarehouseID)
		if err != nil {
			return err
		}
		beforeQty := 0
		if inv != nil {
			beforeQty = inv.Quantity
		}

		if err := s.inventoryRepo.AddQuantity(item.ProductID, order.WarehouseID, item.Quantity); err != nil {
			return err
		}

		movement := &model.StockMovement{
			MovementNo:     utils.GenerateOrderNo("SM"),
			MovementType:   model.MovementTypePurchaseIn,
			ProductID:      item.ProductID,
			WarehouseID:    order.WarehouseID,
			Quantity:       item.Quantity,
			BeforeQuantity: beforeQty,
			AfterQuantity:  beforeQty + item.Quantity,
			ReferenceNo:    order.OrderNo,
			ReferenceType:  "purchase_order",
			Operator:       order.Operator,
		}
		if err := s.movementRepo.Create(movement); err != nil {
			return err
		}
	}

	return s.purchaseOrderRepo.UpdateStatus(id, model.PurchaseStatusCompleted)
}

func (s *PurchaseService) SubmitOrder(id int64) error {
	order, err := s.purchaseOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.PurchaseStatusDraft {
		return ErrInvalidStatusTransition
	}
	return s.purchaseOrderRepo.UpdateStatus(id, model.PurchaseStatusPending)
}

func (s *PurchaseService) CancelOrder(id int64) error {
	order, err := s.purchaseOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status == model.PurchaseStatusCompleted {
		return ErrCannotCancelCompleted
	}
	return s.purchaseOrderRepo.UpdateStatus(id, model.PurchaseStatusCancelled)
}

func (s *PurchaseService) ListOrders(req *model.PurchaseOrderListRequest) ([]model.PurchaseOrder, int64, error) {
	return s.purchaseOrderRepo.List(req)
}

func (s *PurchaseService) DeleteOrder(id int64) error {
	order, err := s.purchaseOrderRepo.GetByID(id)
	if err != nil {
		return err
	}
	if order == nil {
		return ErrOrderNotFound
	}
	if order.Status != model.PurchaseStatusDraft {
		return ErrCanOnlyDeleteDraft
	}
	return s.purchaseOrderRepo.Delete(id)
}

func (s *PurchaseService) CreateReturn(req *model.PurchaseReturnCreateRequest, operator string) (*model.PurchaseReturn, error) {
	order, err := s.purchaseOrderRepo.GetByID(req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}

	var totalAmount float64
	var items []model.PurchaseReturnItem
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
			unitPrice = product.PurchasePrice
		}
		amount := float64(itemReq.Quantity) * unitPrice
		totalAmount += amount

		items = append(items, model.PurchaseReturnItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: unitPrice,
			Amount:    amount,
			Remark:    itemReq.Remark,
		})
	}

	ret := &model.PurchaseReturn{
		ReturnNo:    utils.GenerateOrderNo("PR"),
		OrderID:     req.OrderID,
		SupplierID:  order.SupplierID,
		WarehouseID: order.WarehouseID,
		TotalAmount: totalAmount,
		Status:      model.PurchaseStatusDraft,
		Operator:    operator,
		Remark:      req.Remark,
		Items:       items,
	}

	if err := s.purchaseReturnRepo.Create(ret); err != nil {
		return nil, err
	}
	return s.purchaseReturnRepo.GetByID(ret.ID)
}

func (s *PurchaseService) GetReturn(id int64) (*model.PurchaseReturn, error) {
	return s.purchaseReturnRepo.GetByID(id)
}

func (s *PurchaseService) ApproveReturn(id int64) error {
	ret, err := s.purchaseReturnRepo.GetByID(id)
	if err != nil {
		return err
	}
	if ret == nil {
		return ErrReturnNotFound
	}
	if ret.Status != model.PurchaseStatusPending {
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

		if err := s.inventoryRepo.SubtractQuantity(item.ProductID, ret.WarehouseID, item.Quantity); err != nil {
			return err
		}

		movement := &model.StockMovement{
			MovementNo:     utils.GenerateOrderNo("SM"),
			MovementType:   model.MovementTypePurchaseOut,
			ProductID:      item.ProductID,
			WarehouseID:    ret.WarehouseID,
			Quantity:       item.Quantity,
			BeforeQuantity: beforeQty,
			AfterQuantity:  beforeQty - item.Quantity,
			ReferenceNo:    ret.ReturnNo,
			ReferenceType:  "purchase_return",
			Operator:       ret.Operator,
		}
		if err := s.movementRepo.Create(movement); err != nil {
			return err
		}
	}

	return s.purchaseReturnRepo.UpdateStatus(id, model.PurchaseStatusCompleted)
}

func (s *PurchaseService) SubmitReturn(id int64) error {
	ret, err := s.purchaseReturnRepo.GetByID(id)
	if err != nil {
		return err
	}
	if ret == nil {
		return ErrReturnNotFound
	}
	if ret.Status != model.PurchaseStatusDraft {
		return ErrInvalidStatusTransition
	}
	return s.purchaseReturnRepo.UpdateStatus(id, model.PurchaseStatusPending)
}

func (s *PurchaseService) ListReturns(req *model.PurchaseReturnListRequest) ([]model.PurchaseReturn, int64, error) {
	return s.purchaseReturnRepo.List(req)
}

var (
	ErrSupplierNotFound       = &ServiceError{Code: 4001, Message: "供应商不存在"}
	ErrWarehouseNotFound      = &ServiceError{Code: 4002, Message: "仓库不存在"}
	ErrProductNotFound        = &ServiceError{Code: 4003, Message: "产品不存在"}
	ErrOrderItemsEmpty        = &ServiceError{Code: 4004, Message: "订单明细不能为空"}
	ErrOrderNotFound          = &ServiceError{Code: 4005, Message: "订单不存在"}
	ErrReturnNotFound         = &ServiceError{Code: 4006, Message: "退货单不存在"}
	ErrInvalidStatus          = &ServiceError{Code: 4007, Message: "无效的状态"}
	ErrInvalidStatusTransition = &ServiceError{Code: 4008, Message: "状态流转不合法"}
	ErrCannotCancelCompleted  = &ServiceError{Code: 4009, Message: "已完成的订单不能取消"}
	ErrCanOnlyDeleteDraft     = &ServiceError{Code: 4010, Message: "只能删除草稿状态的订单"}
)

type ServiceError struct {
	Code    int
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
