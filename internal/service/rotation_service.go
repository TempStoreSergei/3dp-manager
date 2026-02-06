package service

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"time"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
)

type RotationService struct {
	xuiService     *XUIService
	domainsService *DomainsService
	builder        *InboundBuilderService
}

func NewRotationService() *RotationService {
	return &RotationService{
		xuiService:     NewXUIService(),
		domainsService: NewDomainsService(),
		builder:        NewInboundBuilderService(),
	}
}

func (s *RotationService) HandleTicker() {
	status := GetSetting("rotation_status")
	if status != "active" {
		return
	}

	intervalStr := GetSetting("rotation_interval")
	interval, err := strconv.Atoi(intervalStr)
	if err != nil || interval <= 0 {
		return
	}

	lastStr := GetSetting("last_rotation_timestamp")
	last, _ := strconv.ParseInt(lastStr, 10, 64)

	now := time.Now().UnixMilli()
	elapsed := (now - last) / 60000

	if elapsed >= int64(interval) {
		log.Println("Rotation: interval elapsed, performing rotation...")
		if err := s.PerformRotation(); err != nil {
			log.Printf("Rotation error: %v", err)
		}
	}
}

func (s *RotationService) PerformRotation() error {
	log.Println("Rotation: starting...")

	if err := s.xuiService.Login(); err != nil {
		return fmt.Errorf("failed to login to XUI: %w", err)
	}

	var subscriptions []model.Subscription
	database.DB.Where("is_enabled = ?", true).Preload("Inbounds").Find(&subscriptions)

	if len(subscriptions) == 0 {
		log.Println("Rotation: no active subscriptions found")
		return nil
	}

	domains := s.domainsService.GetAllEnabled()
	if len(domains) == 0 {
		return fmt.Errorf("no enabled domains available")
	}

	host := GetSetting("xui_ip")
	if host == "" {
		host = GetSetting("xui_host")
	}
	flag := GetSetting("xui_geo_flag")
	if flag == "" {
		flag = "🌍"
	}

	for _, sub := range subscriptions {
		log.Printf("Rotation: processing subscription %s (%s)", sub.Name, sub.UUID)

		for _, inbound := range sub.Inbounds {
			if inbound.XuiID > 0 {
				if err := s.xuiService.DeleteInbound(inbound.XuiID); err != nil {
					log.Printf("Warning: failed to delete inbound %d: %v", inbound.XuiID, err)
				}
			}
		}
		database.DB.Where("subscription_id = ?", sub.ID).Delete(&model.Inbound{})

		if err := s.createInboundsForSubscription(&sub, domains, host, flag); err != nil {
			log.Printf("Error creating inbounds for %s: %v", sub.Name, err)
			continue
		}
	}

	SaveSetting("last_rotation_timestamp", fmt.Sprintf("%d", time.Now().UnixMilli()))
	log.Println("Rotation: completed successfully")
	return nil
}

func (s *RotationService) createInboundsForSubscription(sub *model.Subscription, domains []model.Domain, host, flag string) error {
	cert, err := s.xuiService.GetNewX25519Cert()
	if err != nil {
		return fmt.Errorf("failed to get X25519 cert: %w", err)
	}

	type inboundSpec struct {
		builder func() map[string]interface{}
	}

	randomDomain := func() string {
		if len(domains) == 0 {
			return "ya.ru"
		}
		n, _ := randomInt(int64(len(domains)))
		return domains[n].Name
	}

	preferredPorts := []int{8443, 443}
	usedPorts := make(map[int]bool)

	getPort := func(index int) int {
		if index < len(preferredPorts) {
			p := preferredPorts[index]
			usedPorts[p] = true
			return p
		}
		for {
			p := RandomPort()
			if !usedPorts[p] {
				usedPorts[p] = true
				return p
			}
		}
	}

	specs := []inboundSpec{
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityTCP(getPort(0), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityTCP(getPort(1), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityTCP(getPort(2), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityTCP(getPort(3), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityXHTTP(getPort(4), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessRealityGRPC(getPort(5), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVlessWS(getPort(6), sub.UUID, randomDomain())
		}},
		{func() map[string]interface{} {
			return s.builder.BuildVmessTCP(getPort(7), sub.UUID)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildShadowsocksTCP(getPort(8), sub.UUID)
		}},
		{func() map[string]interface{} {
			return s.builder.BuildTrojanRealityTCP(getPort(9), sub.UUID, randomDomain(), cert.PrivateKey, cert.PublicKey)
		}},
	}

	for _, spec := range specs {
		config := spec.builder()
		xuiID, err := s.xuiService.AddInbound(config)
		if err != nil {
			log.Printf("Warning: failed to add inbound: %v", err)
			continue
		}

		protocol, _ := config["protocol"].(string)
		remark, _ := config["remark"].(string)
		port := int(config["port"].(int))

		idOrPass := sub.UUID
		if protocol == "shadowsocks" {
			settings, _ := config["settings"].(map[string]interface{})
			if pw, ok := settings["password"].(string); ok {
				idOrPass = pw
			}
		}

		link := s.builder.BuildInboundLink(config, host, idOrPass, flag)

		inbound := model.Inbound{
			XuiID:          xuiID,
			Port:           port,
			Protocol:       protocol,
			Remark:         remark,
			Link:           link,
			SubscriptionID: sub.ID,
		}
		database.DB.Create(&inbound)
	}

	return nil
}

func randomInt(max int64) (int64, error) {
	if max <= 0 {
		return 0, nil
	}
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		return 0, err
	}
	return n.Int64(), nil
}
