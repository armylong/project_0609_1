package service

import (
	"errors"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type WarehouseService struct {
	warehouseRepo *repository.WarehouseRepository
}

func NewWarehouseService(warehouseRepo *repository.WarehouseRepository) *WarehouseService {
	return &WarehouseService{warehouseRepo: warehouseRepo}
}

func (s *WarehouseService) Create(req *model.WarehouseCreateRequest) (*model.Warehouse, error) {
	existing, err := s.warehouseRepo.GetByCode(req.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("仓库编码已存在")
	}

	wh := &model.Warehouse{
		Name:    req.Name,
		Code:    req.Code,
		Address: req.Address,
		Manager: req.Manager,
		Phone:   req.Phone,
		Status:  model.WarehouseStatusActive,
	}

	if err := s.warehouseRepo.Create(wh); err != nil {
		return nil, err
	}
	return wh, nil
}

func (s *WarehouseService) GetByID(id int64) (*model.Warehouse, error) {
	return s.warehouseRepo.GetByID(id)
}

func (s *WarehouseService) Update(id int64, req *model.WarehouseUpdateRequest) (*model.Warehouse, error) {
	wh, err := s.warehouseRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if wh == nil {
		return nil, errors.New("仓库不存在")
	}

	if req.Name != "" {
		wh.Name = req.Name
	}
	if req.Address != "" {
		wh.Address = req.Address
	}
	if req.Manager != "" {
		wh.Manager = req.Manager
	}
	if req.Phone != "" {
		wh.Phone = req.Phone
	}
	if req.Status != nil {
		wh.Status = *req.Status
	}

	if err := s.warehouseRepo.Update(wh); err != nil {
		return nil, err
	}
	return wh, nil
}

func (s *WarehouseService) Delete(id int64) error {
	wh, err := s.warehouseRepo.GetByID(id)
	if err != nil {
		return err
	}
	if wh == nil {
		return errors.New("仓库不存在")
	}
	return s.warehouseRepo.Delete(id)
}

func (s *WarehouseService) List(req *model.WarehouseListRequest) ([]model.Warehouse, int64, error) {
	return s.warehouseRepo.List(req)
}

func (s *WarehouseService) GetAll() ([]model.Warehouse, error) {
	return s.warehouseRepo.GetAll()
}

type SupplierService struct {
	supplierRepo *repository.SupplierRepository
}

func NewSupplierService(supplierRepo *repository.SupplierRepository) *SupplierService {
	return &SupplierService{supplierRepo: supplierRepo}
}

func (s *SupplierService) Create(req *model.SupplierCreateRequest) (*model.Supplier, error) {
	sup := &model.Supplier{
		Name:        req.Name,
		Code:        req.Code,
		Contact:     req.Contact,
		Phone:       req.Phone,
		Email:       req.Email,
		Address:     req.Address,
		BankName:    req.BankName,
		BankAccount: req.BankAccount,
		TaxNumber:   req.TaxNumber,
		Status:      model.SupplierStatusActive,
		Remark:      req.Remark,
	}

	if err := s.supplierRepo.Create(sup); err != nil {
		return nil, err
	}
	return sup, nil
}

func (s *SupplierService) GetByID(id int64) (*model.Supplier, error) {
	return s.supplierRepo.GetByID(id)
}

func (s *SupplierService) Update(id int64, req *model.SupplierUpdateRequest) (*model.Supplier, error) {
	sup, err := s.supplierRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if sup == nil {
		return nil, errors.New("供应商不存在")
	}

	if req.Name != "" {
		sup.Name = req.Name
	}
	if req.Contact != "" {
		sup.Contact = req.Contact
	}
	if req.Phone != "" {
		sup.Phone = req.Phone
	}
	if req.Email != "" {
		sup.Email = req.Email
	}
	if req.Address != "" {
		sup.Address = req.Address
	}
	if req.BankName != "" {
		sup.BankName = req.BankName
	}
	if req.BankAccount != "" {
		sup.BankAccount = req.BankAccount
	}
	if req.TaxNumber != "" {
		sup.TaxNumber = req.TaxNumber
	}
	if req.Status != nil {
		sup.Status = *req.Status
	}
	if req.Remark != "" {
		sup.Remark = req.Remark
	}

	if err := s.supplierRepo.Update(sup); err != nil {
		return nil, err
	}
	return sup, nil
}

func (s *SupplierService) Delete(id int64) error {
	return s.supplierRepo.Delete(id)
}

func (s *SupplierService) List(req *model.SupplierListRequest) ([]model.Supplier, int64, error) {
	return s.supplierRepo.List(req)
}

type CustomerService struct {
	customerRepo *repository.CustomerRepository
}

func NewCustomerService(customerRepo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{customerRepo: customerRepo}
}

func (s *CustomerService) Create(req *model.CustomerCreateRequest) (*model.Customer, error) {
	level := req.Level
	if level == "" {
		level = model.CustomerLevelNormal
	}
	if !utils.InStringSlice(model.CustomerLevels, level) {
		return nil, errors.New("无效的客户等级")
	}

	cus := &model.Customer{
		Name:        req.Name,
		Code:        req.Code,
		Contact:     req.Contact,
		Phone:       req.Phone,
		Email:       req.Email,
		Address:     req.Address,
		BankName:    req.BankName,
		BankAccount: req.BankAccount,
		TaxNumber:   req.TaxNumber,
		Level:       level,
		CreditLimit: req.CreditLimit,
		Status:      model.CustomerStatusActive,
		Remark:      req.Remark,
	}

	if err := s.customerRepo.Create(cus); err != nil {
		return nil, err
	}
	return cus, nil
}

func (s *CustomerService) GetByID(id int64) (*model.Customer, error) {
	return s.customerRepo.GetByID(id)
}

func (s *CustomerService) Update(id int64, req *model.CustomerUpdateRequest) (*model.Customer, error) {
	cus, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if cus == nil {
		return nil, errors.New("客户不存在")
	}

	if req.Name != "" {
		cus.Name = req.Name
	}
	if req.Contact != "" {
		cus.Contact = req.Contact
	}
	if req.Phone != "" {
		cus.Phone = req.Phone
	}
	if req.Email != "" {
		cus.Email = req.Email
	}
	if req.Address != "" {
		cus.Address = req.Address
	}
	if req.BankName != "" {
		cus.BankName = req.BankName
	}
	if req.BankAccount != "" {
		cus.BankAccount = req.BankAccount
	}
	if req.TaxNumber != "" {
		cus.TaxNumber = req.TaxNumber
	}
	if req.Level != "" {
		if !utils.InStringSlice(model.CustomerLevels, req.Level) {
			return nil, errors.New("无效的客户等级")
		}
		cus.Level = req.Level
	}
	cus.CreditLimit = req.CreditLimit
	if req.Status != nil {
		cus.Status = *req.Status
	}
	if req.Remark != "" {
		cus.Remark = req.Remark
	}

	if err := s.customerRepo.Update(cus); err != nil {
		return nil, err
	}
	return cus, nil
}

func (s *CustomerService) Delete(id int64) error {
	return s.customerRepo.Delete(id)
}

func (s *CustomerService) List(req *model.CustomerListRequest) ([]model.Customer, int64, error) {
	return s.customerRepo.List(req)
}
