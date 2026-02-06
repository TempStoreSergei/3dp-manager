package service

import (
	"fmt"
	"time"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"golang.org/x/crypto/ssh"
)

type TunnelsService struct{}

func NewTunnelsService() *TunnelsService {
	return &TunnelsService{}
}

func (s *TunnelsService) Create(tunnel *model.Tunnel) error {
	return database.DB.Create(tunnel).Error
}

func (s *TunnelsService) FindAll() ([]model.Tunnel, error) {
	var tunnels []model.Tunnel
	if err := database.DB.Find(&tunnels).Error; err != nil {
		return nil, err
	}
	return tunnels, nil
}

func (s *TunnelsService) Remove(id uint) error {
	return database.DB.Delete(&model.Tunnel{}, id).Error
}

func (s *TunnelsService) InstallScript(id uint) (string, error) {
	var tunnel model.Tunnel
	if err := database.DB.First(&tunnel, id).Error; err != nil {
		return "", fmt.Errorf("tunnel not found: %w", err)
	}

	mainServerIP := GetSetting("xui_host")
	if mainServerIP == "" {
		return "", fmt.Errorf("xui_host not configured")
	}

	command := fmt.Sprintf(
		`export ORIGIN_IP="%s" && bash <(curl -fsSL https://raw.githubusercontent.com/denpiligrim/3dp-manager/main/forwarding_install.sh)`,
		mainServerIP,
	)

	output, err := executeSSHCommand(tunnel.IP, tunnel.SSHPort, tunnel.Username, tunnel.Password, command)
	if err != nil {
		return "", fmt.Errorf("SSH execution failed: %w", err)
	}

	database.DB.Model(&tunnel).Update("is_installed", true)
	return output, nil
}

func executeSSHCommand(host string, port int, username, password, command string) (string, error) {
	// InsecureIgnoreHostKey is used because users connect to their own managed
	// servers where host keys are not pre-known. This is acceptable for this use case.
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", host, port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return "", fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w\nOutput: %s", err, string(output))
	}

	return string(output), nil
}
