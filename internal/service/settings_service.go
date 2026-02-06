package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
)

type SettingsService struct{}

func NewSettingsService() *SettingsService {
	return &SettingsService{}
}

func (s *SettingsService) GetAll() map[string]string {
	var settings []model.Setting
	database.DB.Find(&settings)
	result := make(map[string]string)
	for _, setting := range settings {
		if setting.Key == "admin_password" {
			continue
		}
		result[setting.Key] = setting.Value
	}
	return result
}

func (s *SettingsService) Get(key string) string {
	var setting model.Setting
	database.DB.Where("key = ?", key).First(&setting)
	return setting.Value
}

func (s *SettingsService) Save(data map[string]string) error {
	if xuiURL, ok := data["xui_url"]; ok && xuiURL != "" {
		parsedURL, err := url.Parse(xuiURL)
		if err == nil {
			hostname := parsedURL.Hostname()
			data["xui_host"] = hostname

			ips, err := net.LookupIP(hostname)
			if err == nil && len(ips) > 0 {
				ip := ips[0].String()
				data["xui_ip"] = ip

				geo := lookupGeoIP(ip)
				if geo != nil {
					if country, ok := geo["country"]; ok {
						data["xui_geo_country"] = fmt.Sprintf("%v", country)
					}
					if flag, ok := geo["countryFlag"]; ok {
						data["xui_geo_flag"] = fmt.Sprintf("%v", flag)
					}
				}
			}
		}
	}

	for key, value := range data {
		database.DB.Where("key = ?", key).Assign(model.Setting{Value: value}).
			FirstOrCreate(&model.Setting{Key: key})
	}
	return nil
}

func lookupGeoIP(ip string) map[string]interface{} {
	resp, err := http.Get(fmt.Sprintf("http://ip-api.com/json/%s?fields=country", ip))
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}
	return result
}

func (s *SettingsService) CheckXUIConnection(xuiURL, login, password string) bool {
	xuiService := NewXUIService()
	return xuiService.CheckConnection(xuiURL, login, password)
}

func GetSetting(key string) string {
	var setting model.Setting
	database.DB.Where("key = ?", key).First(&setting)
	return setting.Value
}

func SaveSetting(key, value string) {
	database.DB.Where("key = ?", key).Assign(model.Setting{Value: value}).
		FirstOrCreate(&model.Setting{Key: key})
}

func lookupCountryFlag(country string) string {
	country = strings.ToUpper(country)
	flags := map[string]string{
		"RU": "🇷🇺", "US": "🇺🇸", "DE": "🇩🇪", "NL": "🇳🇱", "FR": "🇫🇷",
		"GB": "🇬🇧", "FI": "🇫🇮", "SE": "🇸🇪", "NO": "🇳🇴", "CA": "🇨🇦",
		"JP": "🇯🇵", "SG": "🇸🇬", "AU": "🇦🇺", "KR": "🇰🇷", "IN": "🇮🇳",
	}
	if flag, ok := flags[country]; ok {
		return flag
	}
	return "🌍"
}
