package service

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

type XUIService struct {
	client  *http.Client
	baseURL string
	cookie  string
}

func NewXUIService() *XUIService {
	jar, _ := cookiejar.New(nil)
	// InsecureSkipVerify is required because 3x-ui panels commonly use
	// self-signed TLS certificates for their admin interface.
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &XUIService{
		client: &http.Client{
			Jar:       jar,
			Timeout:   15 * time.Second,
			Transport: tr,
		},
	}
}

func (s *XUIService) Login() error {
	xuiURL := GetSetting("xui_url")
	login := GetSetting("xui_login")
	password := GetSetting("xui_password")

	s.baseURL = strings.TrimRight(xuiURL, "/")

	body := fmt.Sprintf(`{"username":"%s","password":"%s"}`, login, password)
	resp, err := s.client.Post(s.baseURL+"/login", "application/json", strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("xui login failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("xui login returned status %d", resp.StatusCode)
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "3x-ui" || cookie.Name == "session" {
			s.cookie = cookie.Value
		}
	}

	return nil
}

func (s *XUIService) doRequest(method, path string, bodyStr string) ([]byte, error) {
	url := s.baseURL + path

	var bodyReader io.Reader
	if bodyStr != "" {
		bodyReader = strings.NewReader(bodyStr)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.cookie != "" {
		req.Header.Set("Cookie", fmt.Sprintf("3x-ui=%s", s.cookie))
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		if err := s.Login(); err != nil {
			return nil, err
		}
		return s.doRequest(method, path, bodyStr)
	}

	return io.ReadAll(resp.Body)
}

type XUIResponse struct {
	Success bool        `json:"success"`
	Msg     string      `json:"msg"`
	Obj     interface{} `json:"obj"`
}

func (s *XUIService) AddInbound(config map[string]interface{}) (int, error) {
	settingsJSON, _ := json.Marshal(config["settings"])
	streamSettingsJSON, _ := json.Marshal(config["streamSettings"])
	sniffingJSON, _ := json.Marshal(config["sniffing"])

	body := map[string]interface{}{
		"enable":         config["enable"],
		"remark":         config["remark"],
		"port":           config["port"],
		"protocol":       config["protocol"],
		"settings":       string(settingsJSON),
		"streamSettings": string(streamSettingsJSON),
		"sniffing":       string(sniffingJSON),
		"listen":         "",
		"expiryTime":     0,
		"up":             0,
		"down":           0,
		"total":          0,
	}

	bodyJSON, _ := json.Marshal(body)

	for attempt := 0; attempt < 3; attempt++ {
		respBody, err := s.doRequest("POST", "/panel/api/inbounds/add", string(bodyJSON))
		if err != nil {
			return 0, err
		}

		var resp XUIResponse
		if err := json.Unmarshal(respBody, &resp); err != nil {
			return 0, fmt.Errorf("failed to parse response: %w", err)
		}

		if resp.Success {
			if obj, ok := resp.Obj.(map[string]interface{}); ok {
				if id, ok := obj["id"].(float64); ok {
					return int(id), nil
				}
			}
			return 0, nil
		}

		if strings.Contains(resp.Msg, "port") {
			log.Printf("Port conflict, retrying (attempt %d/3)", attempt+1)
			continue
		}

		return 0, fmt.Errorf("add inbound failed: %s", resp.Msg)
	}

	return 0, fmt.Errorf("failed after 3 attempts")
}

func (s *XUIService) DeleteInbound(id int) error {
	_, err := s.doRequest("POST", fmt.Sprintf("/panel/api/inbounds/del/%d", id), "")
	return err
}

type X25519Cert struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

func (s *XUIService) GetNewX25519Cert() (*X25519Cert, error) {
	respBody, err := s.doRequest("GET", "/panel/api/server/getNewX25519Cert", "")
	if err != nil {
		return nil, err
	}

	var resp struct {
		Success bool       `json:"success"`
		Obj     X25519Cert `json:"obj"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("failed to get X25519 cert")
	}

	return &resp.Obj, nil
}

func (s *XUIService) CheckConnection(xuiURL, login, password string) bool {
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Jar:       jar,
		Timeout:   10 * time.Second,
		Transport: tr,
	}

	baseURL := strings.TrimRight(xuiURL, "/")
	body := fmt.Sprintf(`{"username":"%s","password":"%s"}`, login, password)
	resp, err := client.Post(baseURL+"/login", "application/json", strings.NewReader(body))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
