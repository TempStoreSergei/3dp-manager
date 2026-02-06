package service

import (
	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/middleware"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) ValidateUser(login, password string) bool {
	var loginSetting model.Setting
	database.DB.Where("key = ?", "admin_login").First(&loginSetting)
	if loginSetting.Value != login {
		return false
	}

	var passSetting model.Setting
	database.DB.Where("key = ?", "admin_password").First(&passSetting)
	err := bcrypt.CompareHashAndPassword([]byte(passSetting.Value), []byte(password))
	return err == nil
}

func (s *AuthService) Login(login string) (string, error) {
	return middleware.GenerateToken(login)
}

func (s *AuthService) ChangePassword(newPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return database.DB.Model(&model.Setting{}).Where("key = ?", "admin_password").
		Update("value", string(hash)).Error
}

func (s *AuthService) UpdateProfile(login string, password *string) error {
	if err := database.DB.Model(&model.Setting{}).Where("key = ?", "admin_login").
		Update("value", login).Error; err != nil {
		return err
	}
	if password != nil && *password != "" {
		return s.ChangePassword(*password)
	}
	return nil
}
