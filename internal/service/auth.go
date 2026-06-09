package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"erp-system_zzl/config"
	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type AuthService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (s *AuthService) Login(req *model.UserLoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户名或密码错误")
	}
	if user.Status != model.UserStatusActive {
		return nil, errors.New("用户已被禁用")
	}

	hashedPassword := utils.HashPassword(req.Password)
	if user.Password != hashedPassword {
		return nil, errors.New("用户名或密码错误")
	}

	expiration := s.cfg.JWT.Expiration
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.cfg.JWT.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.cfg.JWT.Secret))
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:    tokenString,
		ExpireAt: time.Now().Add(expiration).Format("2006-01-02 15:04:05"),
		User:     *user,
	}, nil
}

func (s *AuthService) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWT.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func (s *AuthService) ChangePassword(userID int64, req *model.ChangePasswordRequest) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("用户不存在")
	}

	oldHash := utils.HashPassword(req.OldPassword)
	if user.Password != oldHash {
		return errors.New("原密码错误")
	}

	newHash := utils.HashPassword(req.NewPassword)
	return s.userRepo.UpdatePassword(userID, newHash)
}
