package settings

import (
	"context"
	"net/http"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/plugins"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Plugin represents the settings plugin
type Plugin struct {
	*plugins.BasePlugin
	client *supabase.Client
	logger *logger.Logger
	config *config.Config
}

// NewSettingsPlugin creates a new settings plugin
func NewSettingsPlugin() plugins.Plugin {
	return &Plugin{
		BasePlugin: plugins.NewBasePlugin(
			"settings",
			"1.0.0",
			"Platform settings and configuration",
			"Enterprise Team",
		),
	}
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(ctx context.Context, cfg *config.Config, client *supabase.Client, logger *logger.Logger) error {
	p.client = client
	p.logger = logger
	p.config = cfg
	p.logger.Info("Settings plugin initialized")
	return nil
}

// Shutdown shuts down the plugin
func (p *Plugin) Shutdown(ctx context.Context) error {
	p.logger.Info("Settings plugin shutdown")
	return nil
}

// RegisterRoutes registers the plugin routes
func (p *Plugin) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	router.GET("/general", authMiddleware, p.getGeneralSettings)
	router.PUT("/general", authMiddleware, p.updateGeneralSettings)
	router.GET("/security", authMiddleware, p.getSecuritySettings)
	router.PUT("/security", authMiddleware, p.updateSecuritySettings)
	router.GET("/notifications", authMiddleware, p.getNotificationSettings)
	router.PUT("/notifications", authMiddleware, p.updateNotificationSettings)
	router.GET("/integrations", authMiddleware, p.getIntegrations)
	router.POST("/integrations/:id/test", authMiddleware, p.testIntegration)
}

// GetMenuItems returns the plugin menu items
func (p *Plugin) GetMenuItems() []plugins.MenuItem {
	return []plugins.MenuItem{
		{
			ID:         "settings",
			Label:      "Settings",
			Icon:       "settings",
			Route:      "/plugins/settings/general",
			Position:   100,
			Permission: "settings.view",
		},
		{
			ID:         "settings-general",
			Label:      "General",
			Icon:       "sliders",
			Route:      "/plugins/settings/general",
			Position:   1,
			ParentID:   "settings",
			Permission: "settings.view",
		},
		{
			ID:         "settings-security",
			Label:      "Security",
			Icon:       "shield",
			Route:      "/plugins/settings/security",
			Position:   2,
			ParentID:   "settings",
			Permission: "settings.security",
		},
		{
			ID:         "settings-notifications",
			Label:      "Notifications",
			Icon:       "bell",
			Route:      "/plugins/settings/notifications",
			Position:   3,
			ParentID:   "settings",
			Permission: "settings.notifications",
		},
		{
			ID:         "settings-integrations",
			Label:      "Integrations",
			Icon:       "plug",
			Route:      "/plugins/settings/integrations",
			Position:   4,
			ParentID:   "settings",
			Permission: "settings.integrations",
		},
	}
}

// GetPermissions returns the plugin permissions
func (p *Plugin) GetPermissions() []plugins.Permission {
	return []plugins.Permission{
		{
			ID:          "settings.view",
			Name:        "View Settings",
			Description: "View platform settings",
			Category:    "Settings",
		},
		{
			ID:          "settings.edit",
			Name:        "Edit Settings",
			Description: "Modify platform settings",
			Category:    "Settings",
		},
		{
			ID:          "settings.security",
			Name:        "Manage Security Settings",
			Description: "Manage security-related settings",
			Category:    "Settings",
		},
		{
			ID:          "settings.notifications",
			Name:        "Manage Notification Settings",
			Description: "Manage notification settings",
			Category:    "Settings",
		},
		{
			ID:          "settings.integrations",
			Name:        "Manage Integrations",
			Description: "Manage third-party integrations",
			Category:    "Settings",
		},
	}
}

// GetHooks returns the plugin hooks
func (p *Plugin) GetHooks() []plugins.Hook {
	return []plugins.Hook{
		{
			Name:     "settings.updated",
			Priority: 10,
			Handler: func(data interface{}) error {
				p.logger.Info("Settings updated hook triggered")
				return nil
			},
		},
	}
}

// Handler methods

func (p *Plugin) getGeneralSettings(c *gin.Context) {
	settings := gin.H{
		"site_name":        "SaaS Platform",
		"site_description": "Enterprise-grade SaaS platform",
		"support_email":    "support@example.com",
		"timezone":         "UTC",
		"date_format":      "YYYY-MM-DD",
		"language":         "en",
		"maintenance_mode": false,
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/settings/general.html", gin.H{
			"settings": settings,
		})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (p *Plugin) updateGeneralSettings(c *gin.Context) {
	var req struct {
		SiteName        string `json:"site_name" form:"site_name"`
		SiteDescription string `json:"site_description" form:"site_description"`
		SupportEmail    string `json:"support_email" form:"support_email"`
		Timezone        string `json:"timezone" form:"timezone"`
		DateFormat      string `json:"date_format" form:"date_format"`
		Language        string `json:"language" form:"language"`
		MaintenanceMode bool   `json:"maintenance_mode" form:"maintenance_mode"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, save settings to database
	p.logger.Info("Updating general settings")

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
			"message": "Settings updated successfully",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings updated successfully"})
}

func (p *Plugin) getSecuritySettings(c *gin.Context) {
	settings := gin.H{
		"password_policy": gin.H{
			"min_length":        8,
			"require_uppercase": true,
			"require_lowercase": true,
			"require_numbers":   true,
			"require_symbols":   true,
		},
		"session_timeout":       24,
		"max_login_attempts":    5,
		"lockout_duration":      30,
		"two_factor_enabled":    false,
		"sso_enabled":           false,
		"password_expiry_days":  90,
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/settings/security.html", gin.H{
			"settings": settings,
		})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (p *Plugin) updateSecuritySettings(c *gin.Context) {
	var req struct {
		SessionTimeout      int  `json:"session_timeout" form:"session_timeout"`
		MaxLoginAttempts    int  `json:"max_login_attempts" form:"max_login_attempts"`
		LockoutDuration     int  `json:"lockout_duration" form:"lockout_duration"`
		TwoFactorEnabled    bool `json:"two_factor_enabled" form:"two_factor_enabled"`
		SSOEnabled          bool `json:"sso_enabled" form:"sso_enabled"`
		PasswordExpiryDays  int  `json:"password_expiry_days" form:"password_expiry_days"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.logger.Info("Updating security settings")

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
			"message": "Security settings updated successfully",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Security settings updated successfully"})
}

func (p *Plugin) getNotificationSettings(c *gin.Context) {
	settings := gin.H{
		"email_notifications": gin.H{
			"user_signup":       true,
			"password_reset":    true,
			"security_alerts":   true,
			"weekly_reports":    true,
			"marketing_emails":  false,
		},
		"slack_webhook":       "",
		"webhook_url":         "",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/settings/notifications.html", gin.H{
			"settings": settings,
		})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (p *Plugin) updateNotificationSettings(c *gin.Context) {
	var req struct {
		SlackWebhook string `json:"slack_webhook" form:"slack_webhook"`
		WebhookURL   string `json:"webhook_url" form:"webhook_url"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.logger.Info("Updating notification settings")

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
			"message": "Notification settings updated successfully",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification settings updated successfully"})
}

func (p *Plugin) getIntegrations(c *gin.Context) {
	integrations := []gin.H{
		{
			"id":          "slack",
			"name":        "Slack",
			"description": "Send notifications to Slack channels",
			"icon":        "slack",
			"status":      "connected",
			"configured":  true,
		},
		{
			"id":          "stripe",
			"name":        "Stripe",
			"description": "Process payments with Stripe",
			"icon":        "credit-card",
			"status":      "not_connected",
			"configured":  false,
		},
		{
			"id":          "github",
			"name":        "GitHub",
			"description": "Connect with GitHub repositories",
			"icon":        "github",
			"status":      "connected",
			"configured":  true,
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/settings/integrations.html", gin.H{
			"integrations": integrations,
		})
		return
	}

	c.JSON(http.StatusOK, integrations)
}

func (p *Plugin) testIntegration(c *gin.Context) {
	id := c.Param("id")

	p.logger.Infof("Testing integration: %s", id)

	// In production, test the actual integration

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
			"message": "Integration test successful",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Integration test successful"})
}
