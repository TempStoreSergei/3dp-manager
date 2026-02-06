package service

import (
	"fmt"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"github.com/google/uuid"
)

type SubscriptionsService struct {
	xuiService *XUIService
}

func NewSubscriptionsService() *SubscriptionsService {
	return &SubscriptionsService{
		xuiService: NewXUIService(),
	}
}

func (s *SubscriptionsService) FindAll() ([]model.Subscription, error) {
	var subs []model.Subscription
	if err := database.DB.Preload("Inbounds").Order("created_at DESC").Find(&subs).Error; err != nil {
		return nil, err
	}
	return subs, nil
}

func (s *SubscriptionsService) Create(name string) (*model.Subscription, error) {
	sub := model.Subscription{
		ID:        uuid.New().String(),
		Name:      name,
		UUID:      uuid.New().String(),
		IsEnabled: true,
	}
	if err := database.DB.Create(&sub).Error; err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *SubscriptionsService) Remove(id string) error {
	var sub model.Subscription
	if err := database.DB.Preload("Inbounds").First(&sub, "id = ?", id).Error; err != nil {
		return err
	}

	// Check if subscription has inbounds on the 3x-ui server
	hasXuiInbounds := false
	for _, inbound := range sub.Inbounds {
		if inbound.XuiID > 0 {
			hasXuiInbounds = true
			break
		}
	}

	if hasXuiInbounds {
		// Verify 3x-ui server is reachable before attempting deletion
		if err := s.xuiService.Login(); err != nil {
			return fmt.Errorf("3x-ui server is unreachable — cannot delete subscription with active inbounds: %w", err)
		}

		// Delete inbounds from 3x-ui server; fail if any deletion fails
		for _, inbound := range sub.Inbounds {
			if inbound.XuiID > 0 {
				if err := s.xuiService.DeleteInbound(inbound.XuiID); err != nil {
					return fmt.Errorf("failed to delete inbound %d from 3x-ui: %w", inbound.XuiID, err)
				}
			}
		}
	}

	return database.DB.Delete(&sub).Error
}
