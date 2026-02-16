package dashboard

import (
	"context"
	"net/http"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/plugins"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Plugin represents the dashboard plugin
type Plugin struct {
	*plugins.BasePlugin
	client *supabase.Client
	logger *logger.Logger
}

// NewDashboardPlugin creates a new dashboard plugin
func NewDashboardPlugin() plugins.Plugin {
	return &Plugin{
		BasePlugin: plugins.NewBasePlugin(
			"dashboard",
			"1.0.0",
			"Main dashboard for the SaaS platform",
			"Enterprise Team",
		),
	}
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(ctx context.Context, cfg *config.Config, client *supabase.Client, logger *logger.Logger) error {
	p.client = client
	p.logger = logger
	p.logger.Info("Dashboard plugin initialized")
	return nil
}

// Shutdown shuts down the plugin
func (p *Plugin) Shutdown(ctx context.Context) error {
	p.logger.Info("Dashboard plugin shutdown")
	return nil
}

// RegisterRoutes registers the plugin routes
func (p *Plugin) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	router.GET("/stats", authMiddleware, p.getStats)
	router.GET("/activity", authMiddleware, p.getActivity)
	router.GET("/widgets", authMiddleware, p.getWidgets)
}

// GetMenuItems returns the plugin menu items
func (p *Plugin) GetMenuItems() []plugins.MenuItem {
	return []plugins.MenuItem{
		{
			ID:       "dashboard",
			Label:    "Dashboard",
			Icon:     "layout-dashboard",
			Route:    "/dashboard",
			Position: 1,
		},
	}
}

// GetPermissions returns the plugin permissions
func (p *Plugin) GetPermissions() []plugins.Permission {
	return []plugins.Permission{
		{
			ID:          "dashboard.view",
			Name:        "View Dashboard",
			Description: "Access the main dashboard",
			Category:    "Dashboard",
		},
		{
			ID:          "dashboard.widgets.manage",
			Name:        "Manage Widgets",
			Description: "Add, remove, and configure dashboard widgets",
			Category:    "Dashboard",
		},
	}
}

// GetHooks returns the plugin hooks
func (p *Plugin) GetHooks() []plugins.Hook {
	return []plugins.Hook{
		{
			Name:     "user.login",
			Priority: 10,
			Handler: func(data interface{}) error {
				p.logger.Info("User logged in, updating dashboard stats")
				return nil
			},
		},
	}
}

// Handler methods

func (p *Plugin) getStats(c *gin.Context) {
	// Get user from context
	userID, _ := c.Get("user_id")

	// Mock stats data - in production, fetch from database
	stats := gin.H{
		"total_users":      1250,
		"active_users":     890,
		"new_users_today":  45,
		"revenue_month":    12500.00,
		"revenue_growth":   12.5,
		"user_growth":      8.3,
		"sessions_today":   3240,
		"avg_session_time": "12m 30s",
	}

	// Check if HTMX request
	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/dashboard/stats.html", gin.H{
			"stats": stats,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (p *Plugin) getActivity(c *gin.Context) {
	// Mock activity data
	activities := []gin.H{
		{
			"id":        "1",
			"type":      "user_signup",
			"message":   "New user signed up",
			"user":      "john@example.com",
			"timestamp": "2024-01-15T10:30:00Z",
		},
		{
			"id":        "2",
			"type":      "subscription_created",
			"message":   "New subscription created",
			"user":      "jane@example.com",
			"timestamp": "2024-01-15T09:15:00Z",
		},
		{
			"id":        "3",
			"type":      "payment_received",
			"message":   "Payment received",
			"user":      "acme@example.com",
			"amount":    99.00,
			"timestamp": "2024-01-15T08:45:00Z",
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/dashboard/activity.html", gin.H{
			"activities": activities,
		})
		return
	}

	c.JSON(http.StatusOK, activities)
}

func (p *Plugin) getWidgets(c *gin.Context) {
	widgets := []gin.H{
		{
			"id":       "users",
			"name":     "User Statistics",
			"type":     "chart",
			"position": 1,
			"config": gin.H{
				"chartType": "line",
				"data":      "user_growth",
			},
		},
		{
			"id":       "revenue",
			"name":     "Revenue Overview",
			"type":     "chart",
			"position": 2,
			"config": gin.H{
				"chartType": "bar",
				"data":      "monthly_revenue",
			},
		},
		{
			"id":       "activity",
			"name":     "Recent Activity",
			"type":     "list",
			"position": 3,
			"config": gin.H{
				"limit": 10,
			},
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/dashboard/widgets.html", gin.H{
			"widgets": widgets,
		})
		return
	}

	c.JSON(http.StatusOK, widgets)
}
