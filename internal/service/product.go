package service

import (
	"errors"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
)

type ProductService struct {
	productRepo  *repository.ProductRepository
	categoryRepo *repository.CategoryRepository
}

func NewProductService(productRepo *repository.ProductRepository, categoryRepo *repository.CategoryRepository) *ProductService {
	return &ProductService{productRepo: productRepo, categoryRepo: categoryRepo}
}

func (s *ProductService) CreateProduct(req *model.ProductCreateRequest) (*model.Product, error) {
	existing, err := s.productRepo.GetByCode(req.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("产品编码已存在")
	}

	cat, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("产品分类不存在")
	}

	product := &model.Product{
		Name:          req.Name,
		Code:          req.Code,
		CategoryID:    req.CategoryID,
		Unit:          req.Unit,
		Spec:          req.Spec,
		PurchasePrice: req.PurchasePrice,
		SalePrice:     req.SalePrice,
		MinStock:      req.MinStock,
		MaxStock:      req.MaxStock,
		Status:        model.ProductStatusActive,
		Remark:        req.Remark,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}
	return s.productRepo.GetByID(product.ID)
}

func (s *ProductService) GetProduct(id int64) (*model.Product, error) {
	return s.productRepo.GetByID(id)
}

func (s *ProductService) UpdateProduct(id int64, req *model.ProductUpdateRequest) (*model.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("产品不存在")
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.CategoryID > 0 {
		cat, err := s.categoryRepo.GetByID(req.CategoryID)
		if err != nil {
			return nil, err
		}
		if cat == nil {
			return nil, errors.New("产品分类不存在")
		}
		product.CategoryID = req.CategoryID
	}
	if req.Unit != "" {
		product.Unit = req.Unit
	}
	if req.Spec != "" {
		product.Spec = req.Spec
	}
	product.PurchasePrice = req.PurchasePrice
	product.SalePrice = req.SalePrice
	product.MinStock = req.MinStock
	product.MaxStock = req.MaxStock
	if req.Status != nil {
		product.Status = *req.Status
	}
	if req.Remark != "" {
		product.Remark = req.Remark
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}
	return s.productRepo.GetByID(id)
}

func (s *ProductService) DeleteProduct(id int64) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("产品不存在")
	}
	return s.productRepo.Delete(id)
}

func (s *ProductService) ListProducts(req *model.ProductListRequest) ([]model.Product, int64, error) {
	return s.productRepo.List(req)
}

func (s *ProductService) GetAllProducts() ([]model.Product, error) {
	return s.productRepo.GetAll()
}

func (s *ProductService) CreateCategory(req *model.CategoryCreateRequest) (*model.ProductCategory, error) {
	cat := &model.ProductCategory{
		Name:      req.Name,
		ParentID:  req.ParentID,
		SortOrder: req.SortOrder,
		Status:    model.CategoryStatusActive,
	}
	if err := s.categoryRepo.Create(cat); err != nil {
		return nil, err
	}
	return s.categoryRepo.GetByID(cat.ID)
}

func (s *ProductService) GetCategory(id int64) (*model.ProductCategory, error) {
	return s.categoryRepo.GetByID(id)
}

func (s *ProductService) UpdateCategory(id int64, req *model.CategoryUpdateRequest) (*model.ProductCategory, error) {
	cat, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("分类不存在")
	}
	if req.Name != "" {
		cat.Name = req.Name
	}
	cat.ParentID = req.ParentID
	cat.SortOrder = req.SortOrder
	if req.Status != nil {
		cat.Status = *req.Status
	}
	if err := s.categoryRepo.Update(cat); err != nil {
		return nil, err
	}
	return s.categoryRepo.GetByID(id)
}

func (s *ProductService) DeleteCategory(id int64) error {
	cat, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return err
	}
	if cat == nil {
		return errors.New("分类不存在")
	}
	children, err := s.categoryRepo.GetByParentID(id)
	if err != nil {
		return err
	}
	if len(children) > 0 {
		return errors.New("该分类下有子分类，不能删除")
	}
	return s.categoryRepo.Delete(id)
}

func (s *ProductService) ListCategories() ([]model.ProductCategory, error) {
	return s.categoryRepo.List()
}

func (s *ProductService) GetCategoryTree() ([]model.ProductCategory, error) {
	categories, err := s.categoryRepo.List()
	if err != nil {
		return nil, err
	}

	catMap := make(map[int64]*model.ProductCategory)
	for i := range categories {
		catMap[categories[i].ID] = &categories[i]
	}

	var roots []model.ProductCategory
	for i := range categories {
		if categories[i].ParentID == 0 {
			s.buildCategoryTree(&categories[i], catMap)
			roots = append(roots, categories[i])
		}
	}
	return roots, nil
}

func (s *ProductService) buildCategoryTree(cat *model.ProductCategory, catMap map[int64]*model.ProductCategory) {
	for _, c := range catMap {
		if c.ParentID == cat.ID {
			s.buildCategoryTree(c, catMap)
			cat.Children = append(cat.Children, *c)
		}
	}
}
