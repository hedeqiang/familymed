package service

import (
	"errors"
	"github.com/hedeqiang/familymed/internal/dto/request"
	"github.com/hedeqiang/familymed/internal/dto/response"

	"github.com/hedeqiang/familymed/internal/entity"
	"github.com/hedeqiang/familymed/internal/repository"
	"github.com/hedeqiang/familymed/pkg/utils"
	"gorm.io/gorm"
)

// UserService 用户业务逻辑接口
type UserService interface {
	Login(openid string, unionID string) (*response.UserLoginResponse, error)
	GetUserProfile(userID uint) (*entity.User, error)
	UpdateUserProfile(userID uint, req *request.UserProfileRequest) error
}

// userService 用户业务逻辑实现
type userService struct {
	userRepo repository.UserRepository
}

// NewUserService 创建用户Service
func NewUserService() UserService {
	return &userService{
		userRepo: repository.NewUserRepository(),
	}
}

// Login 用户登录/注册
func (s *userService) Login(openid string, unionID string) (*response.UserLoginResponse, error) {
	// 查找用户
	user, err := s.userRepo.FindByOpenID(openid)

	// 用户不存在则创建
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = &entity.User{
				OpenID:  openid,
				UnionID: unionID,
				Status:  1,
			}
			if err := s.userRepo.Create(user); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// 生成Token
	token, err := utils.GenerateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, err
	}

	return &response.UserLoginResponse{
		Token:    token,
		UserInfo: user,
	}, nil
}

// GetUserProfile 获取用户信息
func (s *userService) GetUserProfile(userID uint) (*entity.User, error) {
	return s.userRepo.FindByID(userID)
}

// UpdateUserProfile 更新用户信息
func (s *userService) UpdateUserProfile(userID uint, req *request.UserProfileRequest) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	// 更新字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender > 0 {
		user.Gender = req.Gender
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}

	return s.userRepo.Update(user)
}
