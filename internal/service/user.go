package service

import (
	"errors"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Create(req *model.UserCreateRequest) (*model.User, error) {
	existing, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("用户名已存在")
	}

	if !utils.InStringSlice(model.ValidRoles, req.Role) {
		return nil, errors.New("无效的用户角色")
	}

	user := &model.User{
		Username: req.Username,
		Password: utils.HashPassword(req.Password),
		RealName: req.RealName,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     req.Role,
		Status:   model.UserStatusActive,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByID(id int64) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) Update(id int64, req *model.UserUpdateRequest) (*model.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}

	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Role != "" {
		if !utils.InStringSlice(model.ValidRoles, req.Role) {
			return nil, errors.New("无效的用户角色")
		}
		user.Role = req.Role
	}
	if req.Status != nil {
		user.Status = *req.Status
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Delete(id int64) error {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}
	if user.Role == model.RoleAdmin {
		return errors.New("不能删除管理员用户")
	}
	return s.userRepo.Delete(id)
}

func (s *UserService) List(req *model.UserListRequest) ([]model.User, int64, error) {
	return s.userRepo.List(req)
}

func (s *UserService) ResetPassword(id int64, newPassword string) error {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}
	return s.userRepo.UpdatePassword(id, utils.HashPassword(newPassword))
}
