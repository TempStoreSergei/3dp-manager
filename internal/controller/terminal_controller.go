package controller

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"
)

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// TerminalController handles WebSocket SSH terminal sessions.
type TerminalController struct{}

func NewTerminalController() *TerminalController {
	return &TerminalController{}
}

func (ctrl *TerminalController) RegisterRoutes(r *gin.Engine) {
	r.GET("/ws/terminal", ctrl.HandleTerminal)
}

func (ctrl *TerminalController) HandleTerminal(c *gin.Context) {
	tunnelIDStr := c.Query("tunnelId")
	if tunnelIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tunnelId required"})
		return
	}
	tunnelID, err := strconv.ParseUint(tunnelIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tunnelId"})
		return
	}

	var tunnel model.Tunnel
	if err := database.DB.First(&tunnel, uint(tunnelID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tunnel not found"})
		return
	}

	ws, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer ws.Close()

	// InsecureIgnoreHostKey is used because users connect to their own managed
	// servers where host keys are not pre-known.
	sshConfig := &ssh.ClientConfig{
		User: tunnel.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(tunnel.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", tunnel.IP, tunnel.SSHPort)
	sshClient, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("\r\n\033[31mFailed to connect: %v\033[0m\r\n", err)))
		return
	}
	defer sshClient.Close()

	session, err := sshClient.NewSession()
	if err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("\r\n\033[31mFailed to create session: %v\033[0m\r\n", err)))
		return
	}
	defer session.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("xterm-256color", 24, 80, modes); err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("\r\n\033[31mFailed to request PTY: %v\033[0m\r\n", err)))
		return
	}

	stdinPipe, err := session.StdinPipe()
	if err != nil {
		return
	}

	stdoutPipe, err := session.StdoutPipe()
	if err != nil {
		return
	}

	if err := session.Shell(); err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("\r\n\033[31mFailed to start shell: %v\033[0m\r\n", err)))
		return
	}

	// SSH stdout -> WebSocket
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 8192)
		for {
			n, err := stdoutPipe.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				if writeErr := ws.WriteMessage(websocket.TextMessage, buf[:n]); writeErr != nil {
					return
				}
			}
		}
	}()

	// WebSocket -> SSH stdin
	go func() {
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				session.Close()
				return
			}
			if _, err := stdinPipe.Write(msg); err != nil {
				return
			}
		}
	}()

	session.Wait()
	<-done
}
