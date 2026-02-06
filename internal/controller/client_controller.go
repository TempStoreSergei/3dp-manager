package controller

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"github.com/gin-gonic/gin"
)

type ClientController struct{}

func NewClientController() *ClientController {
	return &ClientController{}
}

func (ctrl *ClientController) RegisterRoutes(r *gin.Engine) {
	r.GET("/bus/:uuid", ctrl.GetSubscription)
	r.GET("/bus/:uuid/:tunnelId", ctrl.GetSubscriptionViaTunnel)
}

func (ctrl *ClientController) GetSubscription(c *gin.Context) {
	uuid := c.Param("uuid")
	ctrl.serveSubscription(c, uuid, nil)
}

func (ctrl *ClientController) GetSubscriptionViaTunnel(c *gin.Context) {
	uuid := c.Param("uuid")
	tunnelID := c.Param("tunnelId")

	var tunnel model.Tunnel
	if err := database.DB.First(&tunnel, tunnelID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tunnel not found"})
		return
	}

	ctrl.serveSubscription(c, uuid, &tunnel)
}

func (ctrl *ClientController) serveSubscription(c *gin.Context, uuid string, tunnel *model.Tunnel) {
	var sub model.Subscription
	if err := database.DB.Where("uuid = ?", uuid).Preload("Inbounds").First(&sub).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	var links []string
	for _, inbound := range sub.Inbounds {
		link := inbound.Link
		if tunnel != nil {
			link = patchLink(link, tunnel)
		}
		if link != "" {
			links = append(links, link)
		}
	}

	userAgent := c.GetHeader("User-Agent")
	isBrowser := strings.Contains(userAgent, "Mozilla") || strings.Contains(userAgent, "Chrome") || strings.Contains(userAgent, "Safari")

	if isBrowser {
		ctrl.serveHTML(c, sub.Name, links)
	} else {
		encoded := base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n")))
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%s", sub.Name))
		c.String(http.StatusOK, encoded)
	}
}

func (ctrl *ClientController) serveHTML(c *gin.Context, name string, links []string) {
	encoded := base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n")))

	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s - 3DP Manager</title>
    <style>
        body { font-family: Arial, sans-serif; background: #1a1a2e; color: #eee; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .container { text-align: center; padding: 2rem; max-width: 600px; }
        h1 { color: #4fc3f7; margin-bottom: 1rem; }
        .qr { margin: 1.5rem auto; }
        .links { text-align: left; margin-top: 1rem; }
        .link { background: #16213e; padding: 0.5rem; border-radius: 4px; margin: 0.5rem 0; word-break: break-all; font-size: 12px; }
        .btn { background: #4fc3f7; color: #000; border: none; padding: 0.75rem 1.5rem; border-radius: 4px; cursor: pointer; font-size: 1rem; margin: 0.5rem; }
        .btn:hover { background: #29b6f6; }
    </style>
    <script src="https://cdn.jsdelivr.net/npm/qrcode@1.5.3/build/qrcode.min.js"></script>
</head>
<body>
    <div class="container">
        <h1>%s</h1>
        <div id="qrcode" class="qr"></div>
        <button class="btn" onclick="copyLink()">📋 Копировать ссылку</button>
        <div class="links" id="links"></div>
    </div>
    <script>
        var subUrl = window.location.href;
        QRCode.toCanvas(document.createElement('canvas'), subUrl, {width: 256, margin: 2, color: {dark: '#4fc3f7', light: '#1a1a2e'}}, function(error, canvas) {
            if (!error) document.getElementById('qrcode').appendChild(canvas);
        });
        function copyLink() {
            navigator.clipboard.writeText(subUrl).then(function() { alert('Ссылка скопирована!'); });
        }
        var configs = atob('%s').split('\n');
        var linksDiv = document.getElementById('links');
        configs.forEach(function(link) {
            if (link.trim()) {
                var div = document.createElement('div');
                div.className = 'link';
                div.textContent = link;
                linksDiv.appendChild(div);
            }
        });
    </script>
</body>
</html>`, name, name, encoded)

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

func patchLink(link string, tunnel *model.Tunnel) string {
	host := tunnel.IP
	if tunnel.Domain != "" {
		host = tunnel.Domain
	}

	if strings.HasPrefix(link, "vless://") || strings.HasPrefix(link, "trojan://") {
		parts := strings.SplitN(link, "@", 2)
		if len(parts) != 2 {
			return link
		}
		rest := parts[1]
		hostEnd := strings.Index(rest, ":")
		if hostEnd < 0 {
			return link
		}
		return parts[0] + "@" + host + rest[hostEnd:]
	}

	if strings.HasPrefix(link, "vmess://") {
		return patchVmessLink(link, host)
	}

	if strings.HasPrefix(link, "ss://") {
		parts := strings.SplitN(link, "@", 2)
		if len(parts) != 2 {
			return link
		}
		rest := parts[1]
		hostEnd := strings.Index(rest, ":")
		if hostEnd < 0 {
			return link
		}
		return parts[0] + "@" + host + rest[hostEnd:]
	}

	return link
}

func patchVmessLink(link, newHost string) string {
	encoded := strings.TrimPrefix(link, "vmess://")
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return link
	}

	config := string(decoded)
	config = strings.Replace(config, `"add":"`, `"add":"`+newHost+`","_old_add":"`, 1)

	reEncoded := base64.StdEncoding.EncodeToString([]byte(config))
	return "vmess://" + reEncoded
}
