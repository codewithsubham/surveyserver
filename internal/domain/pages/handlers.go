package pages

import (
	"log"
	"time"

	"github.com/avct/uasurfer"
	"github.com/gin-gonic/gin"
)

func TestSurveyPanel(c *gin.Context) {
	// IP
	ip := c.ClientIP()

	// User-Agent
	userAgent := c.Request.UserAgent()

	// Parse browser details
	info := uasurfer.Parse(userAgent)

	browser := info.Browser.Name.String()
	os := info.OS.Name.String()
	device := info.DeviceType.String()

	// Time
	timestamp := time.Now().Format(time.RFC3339)

	log.Printf(`
	[PAGE HIT]
	IP: %s
	UserAgent: %s
	Browser: %s
	OS: %s
	Device: %s
	Time: %s
	`, ip, userAgent, browser, os, device, timestamp)

	c.HTML(200, "index.html", gin.H{
		"ip":        ip,
		"userAgent": userAgent,
		"browser":   browser,
		"os":        os,
		"device":    device,
		"timestamp": timestamp,
	})
}
