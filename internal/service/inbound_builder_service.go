package service

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"

	"github.com/google/uuid"
)

type InboundBuilderService struct{}

func NewInboundBuilderService() *InboundBuilderService {
	return &InboundBuilderService{}
}

type InboundConfig struct {
	Enable         bool                   `json:"enable"`
	Port           int                    `json:"port"`
	Protocol       string                 `json:"protocol"`
	Remark         string                 `json:"remark"`
	Settings       map[string]interface{} `json:"settings"`
	StreamSettings map[string]interface{} `json:"streamSettings"`
	Sniffing       map[string]interface{} `json:"sniffing"`
}

func defaultSniffing() map[string]interface{} {
	return map[string]interface{}{
		"enabled":      true,
		"destOverride": []string{"http", "tls", "quic", "fakedns"},
		"metadataOnly": false,
		"routeOnly":    false,
	}
}

func (s *InboundBuilderService) BuildVlessRealityTCP(port int, clientUUID, domain, privateKey, publicKey string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "vless",
		"remark":   fmt.Sprintf("vless-reality-tcp-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"id": clientUUID, "flow": "xtls-rprx-vision"},
			},
			"decryption": "none",
		},
		"streamSettings": map[string]interface{}{
			"network":  "tcp",
			"security": "reality",
			"realitySettings": map[string]interface{}{
				"show":        false,
				"dest":        fmt.Sprintf("%s:443", domain),
				"xver":        0,
				"serverNames": []string{domain},
				"privateKey":  privateKey,
				"shortIds":    []string{""},
				"settings": map[string]interface{}{
					"publicKey":   publicKey,
					"fingerprint": "chrome",
					"serverName":  domain,
					"spiderX":     "/",
				},
			},
			"tcpSettings": map[string]interface{}{
				"header": map[string]interface{}{"type": "none"},
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildVlessRealityXHTTP(port int, clientUUID, domain, privateKey, publicKey string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "vless",
		"remark":   fmt.Sprintf("vless-reality-xhttp-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"id": clientUUID, "flow": ""},
			},
			"decryption": "none",
		},
		"streamSettings": map[string]interface{}{
			"network":  "xhttp",
			"security": "reality",
			"realitySettings": map[string]interface{}{
				"show":        false,
				"dest":        fmt.Sprintf("%s:443", domain),
				"xver":        0,
				"serverNames": []string{domain},
				"privateKey":  privateKey,
				"shortIds":    []string{""},
				"settings": map[string]interface{}{
					"publicKey":   publicKey,
					"fingerprint": "chrome",
					"serverName":  domain,
					"spiderX":     "/",
				},
			},
			"xhttpSettings": map[string]interface{}{
				"path": "/",
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildVlessRealityGRPC(port int, clientUUID, domain, privateKey, publicKey string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "vless",
		"remark":   fmt.Sprintf("vless-reality-grpc-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"id": clientUUID, "flow": ""},
			},
			"decryption": "none",
		},
		"streamSettings": map[string]interface{}{
			"network":  "grpc",
			"security": "reality",
			"realitySettings": map[string]interface{}{
				"show":        false,
				"dest":        fmt.Sprintf("%s:443", domain),
				"xver":        0,
				"serverNames": []string{domain},
				"privateKey":  privateKey,
				"shortIds":    []string{""},
				"settings": map[string]interface{}{
					"publicKey":   publicKey,
					"fingerprint": "chrome",
					"serverName":  domain,
					"spiderX":     "/",
				},
			},
			"grpcSettings": map[string]interface{}{
				"serviceName": "grpc",
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildVlessWS(port int, clientUUID, domain string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "vless",
		"remark":   fmt.Sprintf("vless-ws-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"id": clientUUID, "flow": ""},
			},
			"decryption": "none",
		},
		"streamSettings": map[string]interface{}{
			"network":  "ws",
			"security": "none",
			"wsSettings": map[string]interface{}{
				"path":    "/",
				"headers": map[string]interface{}{"Host": domain},
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildVmessTCP(port int, clientUUID string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "vmess",
		"remark":   fmt.Sprintf("vmess-tcp-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"id": clientUUID, "alterId": 0},
			},
		},
		"streamSettings": map[string]interface{}{
			"network":  "tcp",
			"security": "none",
			"tcpSettings": map[string]interface{}{
				"header": map[string]interface{}{"type": "none"},
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildShadowsocksTCP(port int, _ string) map[string]interface{} {
	password := generateRandomPassword(16)
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "shadowsocks",
		"remark":   fmt.Sprintf("ss-tcp-%d", port),
		"settings": map[string]interface{}{
			"method":   "chacha20-ietf-poly1305",
			"password": password,
			"network":  "tcp,udp",
			"clients":  []map[string]interface{}{},
		},
		"streamSettings": map[string]interface{}{
			"network":  "tcp",
			"security": "none",
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildTrojanRealityTCP(port int, clientUUID, domain, privateKey, publicKey string) map[string]interface{} {
	return map[string]interface{}{
		"enable":   true,
		"port":     port,
		"protocol": "trojan",
		"remark":   fmt.Sprintf("trojan-reality-tcp-%d", port),
		"settings": map[string]interface{}{
			"clients": []map[string]interface{}{
				{"password": clientUUID},
			},
		},
		"streamSettings": map[string]interface{}{
			"network":  "tcp",
			"security": "reality",
			"realitySettings": map[string]interface{}{
				"show":        false,
				"dest":        fmt.Sprintf("%s:443", domain),
				"xver":        0,
				"serverNames": []string{domain},
				"privateKey":  privateKey,
				"shortIds":    []string{""},
				"settings": map[string]interface{}{
					"publicKey":   publicKey,
					"fingerprint": "chrome",
					"serverName":  domain,
					"spiderX":     "/",
				},
			},
			"tcpSettings": map[string]interface{}{
				"header": map[string]interface{}{"type": "none"},
			},
		},
		"sniffing": defaultSniffing(),
	}
}

func (s *InboundBuilderService) BuildInboundLink(config map[string]interface{}, host, idOrPass, flagEmoji string) string {
	protocol, _ := config["protocol"].(string)
	port := int(config["port"].(int))
	remark, _ := config["remark"].(string)

	streamSettings, _ := config["streamSettings"].(map[string]interface{})
	network, _ := streamSettings["network"].(string)
	security, _ := streamSettings["security"].(string)

	switch protocol {
	case "vless":
		return s.buildVlessLink(host, idOrPass, port, remark, network, security, streamSettings, flagEmoji)
	case "vmess":
		return s.buildVmessLink(host, idOrPass, port, remark, flagEmoji)
	case "shadowsocks":
		return s.buildShadowsocksLink(host, port, remark, config, flagEmoji)
	case "trojan":
		return s.buildTrojanLink(host, idOrPass, port, remark, network, security, streamSettings, flagEmoji)
	}
	return ""
}

func (s *InboundBuilderService) buildVlessLink(host, id string, port int, remark, network, security string, streamSettings map[string]interface{}, flag string) string {
	params := url.Values{}
	params.Set("type", network)
	params.Set("security", security)

	if security == "reality" {
		if rs, ok := streamSettings["realitySettings"].(map[string]interface{}); ok {
			if serverNames, ok := rs["serverNames"].([]string); ok && len(serverNames) > 0 {
				params.Set("sni", serverNames[0])
			}
			if settings, ok := rs["settings"].(map[string]interface{}); ok {
				if pk, ok := settings["publicKey"].(string); ok {
					params.Set("pbk", pk)
				}
				if fp, ok := settings["fingerprint"].(string); ok {
					params.Set("fp", fp)
				}
				if spx, ok := settings["spiderX"].(string); ok {
					params.Set("spx", spx)
				}
			}
		}

		if network == "tcp" {
			params.Set("flow", "xtls-rprx-vision")
		}
	}

	if network == "ws" {
		if ws, ok := streamSettings["wsSettings"].(map[string]interface{}); ok {
			if path, ok := ws["path"].(string); ok {
				params.Set("path", path)
			}
		}
	}

	if network == "grpc" {
		if grpc, ok := streamSettings["grpcSettings"].(map[string]interface{}); ok {
			if sn, ok := grpc["serviceName"].(string); ok {
				params.Set("serviceName", sn)
			}
		}
	}

	encodedRemark := url.QueryEscape(fmt.Sprintf("%s %s", flag, remark))
	return fmt.Sprintf("vless://%s@%s:%d?%s#%s", id, host, port, params.Encode(), encodedRemark)
}

func (s *InboundBuilderService) buildVmessLink(host, id string, port int, remark, flag string) string {
	vmessConfig := map[string]interface{}{
		"v":    "2",
		"ps":   fmt.Sprintf("%s %s", flag, remark),
		"add":  host,
		"port": port,
		"id":   id,
		"aid":  0,
		"net":  "tcp",
		"type": "none",
		"tls":  "",
	}
	jsonBytes, _ := json.Marshal(vmessConfig)
	encoded := base64.StdEncoding.EncodeToString(jsonBytes)
	return fmt.Sprintf("vmess://%s", encoded)
}

func (s *InboundBuilderService) buildShadowsocksLink(host string, port int, remark string, config map[string]interface{}, flag string) string {
	settings, _ := config["settings"].(map[string]interface{})
	method, _ := settings["method"].(string)
	password, _ := settings["password"].(string)

	userInfo := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", method, password)))
	encodedRemark := url.QueryEscape(fmt.Sprintf("%s %s", flag, remark))
	return fmt.Sprintf("ss://%s@%s:%d#%s", userInfo, host, port, encodedRemark)
}

func (s *InboundBuilderService) buildTrojanLink(host, password string, port int, remark, network, security string, streamSettings map[string]interface{}, flag string) string {
	params := url.Values{}
	params.Set("type", network)
	params.Set("security", security)

	if security == "reality" {
		if rs, ok := streamSettings["realitySettings"].(map[string]interface{}); ok {
			if serverNames, ok := rs["serverNames"].([]string); ok && len(serverNames) > 0 {
				params.Set("sni", serverNames[0])
			}
			if settings, ok := rs["settings"].(map[string]interface{}); ok {
				if pk, ok := settings["publicKey"].(string); ok {
					params.Set("pbk", pk)
				}
				if fp, ok := settings["fingerprint"].(string); ok {
					params.Set("fp", fp)
				}
			}
		}
	}

	encodedRemark := url.QueryEscape(fmt.Sprintf("%s %s", flag, remark))
	return fmt.Sprintf("trojan://%s@%s:%d?%s#%s", password, host, port, params.Encode(), encodedRemark)
}

func GenerateUUID() string {
	return uuid.New().String()
}

func generateRandomPassword(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:length]
}

func RandomPort() int {
	n, _ := rand.Int(rand.Reader, big.NewInt(50000))
	return int(n.Int64()) + 10000
}
