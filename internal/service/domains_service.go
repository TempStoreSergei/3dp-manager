package service

import (
	"fmt"
	"strings"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
)

type DomainsService struct{}

func NewDomainsService() *DomainsService {
	return &DomainsService{}
}

type PaginatedDomains struct {
	Data  []model.Domain `json:"data"`
	Total int64          `json:"total"`
}

// isValidDomain validates that a string is a properly formatted domain name.
func isValidDomain(name string) bool {
	if len(name) == 0 || len(name) > 253 {
		return false
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if len(part) == 0 || len(part) > 63 {
			return false
		}
		for i, c := range part {
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || (c == '-' && i > 0 && i < len(part)-1)) {
				return false
			}
		}
	}
	return true
}

// normalizeDomain trims, lowercases, and validates a domain name.
// Returns the normalized name and an error if invalid.
func normalizeDomain(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return "", fmt.Errorf("domain name cannot be empty")
	}
	if !isValidDomain(name) {
		return "", fmt.Errorf("invalid domain format: %s", name)
	}
	return name, nil
}

func (s *DomainsService) Create(name string) (*model.Domain, error) {
	name, err := normalizeDomain(name)
	if err != nil {
		return nil, err
	}

	var existing model.Domain
	result := database.DB.Where("name = ?", name).First(&existing)
	if result.RowsAffected > 0 {
		return nil, fmt.Errorf("domain already exists: %s", name)
	}

	domain := model.Domain{Name: name, IsEnabled: true}
	if err := database.DB.Create(&domain).Error; err != nil {
		return nil, err
	}
	return &domain, nil
}

func (s *DomainsService) FindAll(page, limit int) (*PaginatedDomains, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	var domains []model.Domain
	var total int64

	database.DB.Model(&model.Domain{}).Count(&total)
	offset := (page - 1) * limit
	if err := database.DB.Offset(offset).Limit(limit).Find(&domains).Error; err != nil {
		return nil, err
	}

	return &PaginatedDomains{Data: domains, Total: total}, nil
}

func (s *DomainsService) FindOne(id uint) (*model.Domain, error) {
	var domain model.Domain
	if err := database.DB.First(&domain, id).Error; err != nil {
		return nil, err
	}
	return &domain, nil
}

func (s *DomainsService) Remove(id uint) error {
	return database.DB.Delete(&model.Domain{}, id).Error
}

func (s *DomainsService) RemoveAll() error {
	return database.DB.Where("1 = 1").Delete(&model.Domain{}).Error
}

func (s *DomainsService) CreateMany(names []string) (int, error) {
	count := 0
	seen := make(map[string]bool)

	for _, raw := range names {
		name, err := normalizeDomain(raw)
		if err != nil || seen[name] {
			continue
		}
		seen[name] = true

		var existing model.Domain
		result := database.DB.Where("name = ?", name).First(&existing)
		if result.RowsAffected == 0 {
			domain := model.Domain{Name: name, IsEnabled: true}
			if err := database.DB.Create(&domain).Error; err == nil {
				count++
			}
		}
	}
	return count, nil
}

func (s *DomainsService) GetAllEnabled() []model.Domain {
	var domains []model.Domain
	database.DB.Where("is_enabled = ?", true).Find(&domains)
	return domains
}
