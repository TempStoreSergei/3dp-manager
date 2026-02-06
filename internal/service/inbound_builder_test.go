package service

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildVlessRealityTCP(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildVlessRealityTCP(8443, "test-uuid", "ya.ru", "privkey", "pubkey")

	if config["protocol"] != "vless" {
		t.Errorf("expected protocol vless, got %v", config["protocol"])
	}
	if config["port"] != 8443 {
		t.Errorf("expected port 8443, got %v", config["port"])
	}
	if config["enable"] != true {
		t.Error("expected enable true")
	}

	ss := config["streamSettings"].(map[string]interface{})
	if ss["network"] != "tcp" {
		t.Errorf("expected network tcp, got %v", ss["network"])
	}
	if ss["security"] != "reality" {
		t.Errorf("expected security reality, got %v", ss["security"])
	}
}

func TestBuildVmessTCP(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildVmessTCP(12345, "test-uuid")

	if config["protocol"] != "vmess" {
		t.Errorf("expected protocol vmess, got %v", config["protocol"])
	}
	if config["port"] != 12345 {
		t.Errorf("expected port 12345, got %v", config["port"])
	}
}

func TestBuildShadowsocksTCP(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildShadowsocksTCP(23456, "test-uuid")

	if config["protocol"] != "shadowsocks" {
		t.Errorf("expected protocol shadowsocks, got %v", config["protocol"])
	}

	settings := config["settings"].(map[string]interface{})
	if settings["method"] != "chacha20-ietf-poly1305" {
		t.Errorf("expected method chacha20-ietf-poly1305, got %v", settings["method"])
	}
	if settings["password"] == "" {
		t.Error("expected non-empty password")
	}
}

func TestBuildTrojanRealityTCP(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildTrojanRealityTCP(34567, "test-uuid", "vk.com", "privkey", "pubkey")

	if config["protocol"] != "trojan" {
		t.Errorf("expected protocol trojan, got %v", config["protocol"])
	}

	settings := config["settings"].(map[string]interface{})
	clients := settings["clients"].([]map[string]interface{})
	if clients[0]["password"] != "test-uuid" {
		t.Errorf("expected password test-uuid, got %v", clients[0]["password"])
	}
}

func TestBuildVlessLink(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildVlessRealityTCP(8443, "test-uuid", "ya.ru", "privkey", "pubkey")
	link := builder.BuildInboundLink(config, "1.2.3.4", "test-uuid", "🇷🇺")

	if !strings.HasPrefix(link, "vless://") {
		t.Errorf("expected vless:// prefix, got %s", link)
	}
	if !strings.Contains(link, "test-uuid") {
		t.Error("expected link to contain UUID")
	}
	if !strings.Contains(link, "1.2.3.4") {
		t.Error("expected link to contain host")
	}
	if !strings.Contains(link, "8443") {
		t.Error("expected link to contain port")
	}
}

func TestBuildVmessLink(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildVmessTCP(12345, "test-uuid")
	link := builder.BuildInboundLink(config, "1.2.3.4", "test-uuid", "🇷🇺")

	if !strings.HasPrefix(link, "vmess://") {
		t.Errorf("expected vmess:// prefix, got %s", link)
	}

	// Decode and verify
	encoded := strings.TrimPrefix(link, "vmess://")
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("failed to decode vmess link: %v", err)
	}

	var vmessConfig map[string]interface{}
	if err := json.Unmarshal(decoded, &vmessConfig); err != nil {
		t.Fatalf("failed to parse vmess config: %v", err)
	}

	if vmessConfig["add"] != "1.2.3.4" {
		t.Errorf("expected add 1.2.3.4, got %v", vmessConfig["add"])
	}
	if vmessConfig["id"] != "test-uuid" {
		t.Errorf("expected id test-uuid, got %v", vmessConfig["id"])
	}
}

func TestBuildShadowsocksLink(t *testing.T) {
	builder := NewInboundBuilderService()
	config := builder.BuildShadowsocksTCP(23456, "test-uuid")
	settings := config["settings"].(map[string]interface{})
	password := settings["password"].(string)

	link := builder.BuildInboundLink(config, "1.2.3.4", password, "🇷🇺")

	if !strings.HasPrefix(link, "ss://") {
		t.Errorf("expected ss:// prefix, got %s", link)
	}
	if !strings.Contains(link, "1.2.3.4") {
		t.Error("expected link to contain host")
	}
}

func TestGenerateUUID(t *testing.T) {
	uuid1 := GenerateUUID()
	uuid2 := GenerateUUID()

	if uuid1 == "" {
		t.Error("expected non-empty UUID")
	}
	if uuid1 == uuid2 {
		t.Error("expected different UUIDs")
	}
	if len(uuid1) != 36 {
		t.Errorf("expected UUID length 36, got %d", len(uuid1))
	}
}

func TestRandomPort(t *testing.T) {
	port := RandomPort()
	if port < 10000 || port > 60000 {
		t.Errorf("expected port in range 10000-60000, got %d", port)
	}
}
