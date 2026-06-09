package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/service"
	"erp-system_zzl/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
	userService *service.UserService
}

func NewAuthHandler(authService *service.AuthService, userService *service.UserService) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	result, err := h.authService.Login(&req)
	if err != nil {
		response.Error(c, 4001, err.Error())
		return
	}

	response.Success(c, result)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt64("user_id")
	user, err := h.userService.GetByID(userID)
	if err != nil {
		response.InternalError(c, "获取用户信息失败")
		return
	}
	if user == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	response.Success(c, user)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	userID := c.GetInt64("user_id")
	if err := h.authService.ChangePassword(userID, &req); err != nil {
		response.Error(c, 4002, err.Error())
		return
	}

	response.SuccessWithMessage(c, "密码修改成功", nil)
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) Create(c *gin.Context) {
	var req model.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	user, err := h.userService.Create(&req)
	if err != nil {
		response.Error(c, 4003, err.Error())
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	user, err := h.userService.GetByID(id)
	if err != nil {
		response.InternalError(c, "获取用户失败")
		return
	}
	if user == nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req model.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	user, err := h.userService.Update(id, &req)
	if err != nil {
		response.Error(c, 4004, err.Error())
		return
	}

	response.Success(c, user)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	if err := h.userService.Delete(id); err != nil {
		response.Error(c, 4005, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *UserHandler) List(c *gin.Context) {
	var req model.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	users, total, err := h.userService.List(&req)
	if err != nil {
		response.InternalError(c, "获取用户列表失败")
		return
	}

	response.SuccessPage(c, users, total, req.Page, req.PageSize)
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的ID")
		return
	}

	var req struct {
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	if err := h.userService.ResetPassword(id, req.NewPassword); err != nil {
		response.Error(c, 4006, err.Error())
		return
	}

	response.SuccessWithMessage(c, "密码重置成功", nil)
}
