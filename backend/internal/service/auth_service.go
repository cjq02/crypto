package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"

	"crypto-api/internal/errors"
	"crypto-api/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

// EnsureSingleUser 首次启动时创建唯一的登录账号。
func (s *AuthService) EnsureSingleUser(username, password string) error {
	var count int64
	if err := s.db.Model(&model.User{}).Count(&count).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	if count > 0 {
		return nil
	}
	if username == "" {
		username = "admin"
	}
	if password == "" {
		password = randomPassword()
		log.Printf("未设置 ADMIN_PASSWORD，已生成初始密码: %s", password)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.NewInternalError("密码加密失败", err)
	}
	user := &model.User{Username: username, Password: string(hash), IsAdmin: true}
	if err := s.db.Create(user).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	log.Printf("已创建初始账号: %s", username)
	return nil
}

func randomPassword() string {
	buf := make([]byte, 9)
	if _, err := rand.Read(buf); err != nil {
		return "admin123456"
	}
	return hex.EncodeToString(buf)
}

func (s *AuthService) BuildUserInfo(user *model.User) model.UserInfo {
	return model.UserInfo{ID: user.ID, Username: user.Username, IsAdmin: user.IsAdmin}
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.User, error) {
	var user model.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewAuthError("用户名或密码错误")
		}
		return nil, errors.NewDatabaseError(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.NewAuthError("用户名或密码错误")
	}
	return &user, nil
}

func (s *AuthService) GetByID(id uint64) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("用户不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	return &user, nil
}

func (s *AuthService) ChangePassword(userID uint64, req *model.ChangePasswordRequest) error {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewNotFoundError("用户不存在")
		}
		return errors.NewDatabaseError(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.NewValidationError("旧密码不正确")
	}
	if req.OldPassword == req.NewPassword {
		return errors.NewValidationError("新密码不能与旧密码相同")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}
	if err := s.db.Model(&model.User{}).Where("id = ?", userID).Update("password", string(hash)).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	return nil
}
