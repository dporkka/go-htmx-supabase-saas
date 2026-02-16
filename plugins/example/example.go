package example

import (
	"context"
	"net/http"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/plugins"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Plugin represents the example plugin
type Plugin struct {
	*plugins.BasePlugin
	client *supabase.Client
	logger *logger.Logger
	config map[string]interface{}
}

// NewExamplePlugin creates a new example plugin
func NewExamplePlugin() plugins.Plugin {
	return &Plugin{
		BasePlugin: plugins.NewBasePlugin(
			"example",
			"1.0.0",
			"Example plugin demonstrating the plugin architecture",
			"Enterprise Team",
		),
		config: make(map[string]interface{}),
	}
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(ctx context.Context, cfg *config.Config, client *supabase.Client, logger *logger.Logger) error {
	p.client = client
	p.logger = logger
	
	// Load plugin-specific configuration
	p.config["feature_enabled"] = true
	p.config["max_items"] = 100
	
	p.logger.Info("Example plugin initialized")
	p.logger.Infof("Configuration: %+v", p.config)
	
	return nil
}

// Shutdown shuts down the plugin
func (p *Plugin) Shutdown(ctx context.Context) error {
	p.logger.Info("Example plugin shutdown")
	return nil
}

// RegisterRoutes registers the plugin routes
func (p *Plugin) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// Main page
	router.GET("", authMiddleware, p.index)
	
	// API endpoints
	router.GET("/data", authMiddleware, p.getData)
	router.POST("/action", authMiddleware, p.performAction)
	router.GET("/items", authMiddleware, p.listItems)
	router.POST("/items", authMiddleware, p.createItem)
	router.GET("/items/:id", authMiddleware, p.getItem)
	router.PUT("/items/:id", authMiddleware, p.updateItem)
	router.DELETE("/items/:id", authMiddleware, p.deleteItem)
}

// GetMenuItems returns the plugin menu items
func (p *Plugin) GetMenuItems() []plugins.MenuItem {
	return []plugins.MenuItem{
		{
			ID:         "example",
			Label:      "Example Plugin",
			Icon:       "star",
			Route:      "/plugins/example",
			Position:   50,
			Permission: "example.view",
		},
		{
			ID:         "example-items",
			Label:      "Items",
			Icon:       "list",
			Route:      "/plugins/example/items",
			Position:   1,
			ParentID:   "example",
			Permission: "example.view",
		},
		{
			ID:         "example-create",
			Label:      "Create Item",
			Icon:       "plus",
			Route:      "/plugins/example/items/new",
			Position:   2,
			ParentID:   "example",
			Permission: "example.create",
		},
	}
}

// GetPermissions returns the plugin permissions
func (p *Plugin) GetPermissions() []plugins.Permission {
	return []plugins.Permission{
		{
			ID:          "example.view",
			Name:        "View Example Plugin",
			Description: "Access the example plugin",
			Category:    "Example",
		},
		{
			ID:          "example.create",
			Name:        "Create Items",
			Description: "Create new items in the example plugin",
			Category:    "Example",
		},
		{
			ID:          "example.edit",
			Name:        "Edit Items",
			Description: "Edit existing items",
			Category:    "Example",
		},
		{
			ID:          "example.delete",
			Name:        "Delete Items",
			Description: "Delete items from the example plugin",
			Category:    "Example",
		},
		{
			ID:          "example.admin",
			Name:        "Admin Access",
			Description: "Full administrative access to the example plugin",
			Category:    "Example",
		},
	}
}

// GetHooks returns the plugin hooks
func (p *Plugin) GetHooks() []plugins.Hook {
	return []plugins.Hook{
		{
			Name:     "user.created",
			Priority: 5,
			Handler: func(data interface{}) error {
				p.logger.Info("Example plugin: User created hook triggered")
				// Perform actions when a user is created
				return nil
			},
		},
		{
			Name:     "user.login",
			Priority: 5,
			Handler: func(data interface{}) error {
				p.logger.Info("Example plugin: User login hook triggered")
				// Perform actions when a user logs in
				return nil
			},
		},
		{
			Name:     "settings.updated",
			Priority: 10,
			Handler: func(data interface{}) error {
				p.logger.Info("Example plugin: Settings updated hook triggered")
				// React to settings changes
				return nil
			},
		},
	}
}

// Handler methods

func (p *Plugin) index(c *gin.Context) {
	data := gin.H{
		"title":       "Example Plugin",
		"description": "This is an example plugin demonstrating the plugin architecture",
		"version":     p.Version(),
		"config":      p.config,
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/example/content.html", data)
		return
	}

	c.HTML(http.StatusOK, "pages/example.html", data)
}

func (p *Plugin) getData(c *gin.Context) {
	data := gin.H{
		"plugin_name":    p.Name(),
		"plugin_version": p.Version(),
		"feature_enabled": p.config["feature_enabled"],
		"max_items":      p.config["max_items"],
		"status":         "running",
	}

	c.JSON(http.StatusOK, data)
}

func (p *Plugin) performAction(c *gin.Context) {
	var req struct {
		Action string `json:"action" form:"action"`
		Data   string `json:"data" form:"data"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.logger.Infof("Performing action: %s with data: %s", req.Action, req.Data)

	// Perform the action
	result := gin.H{
		"action":  req.Action,
		"status":  "completed",
		"message": "Action performed successfully",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/example/action-result.html", result)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (p *Plugin) listItems(c *gin.Context) {
	// Mock items - in production, fetch from database
	items := []gin.H{
		{
			"id":          "1",
			"name":        "Item 1",
			"description": "This is the first item",
			"status":      "active",
			"created_at":  "2024-01-15T10:00:00Z",
		},
		{
			"id":          "2",
			"name":        "Item 2",
			"description": "This is the second item",
			"status":      "inactive",
			"created_at":  "2024-01-14T15:30:00Z",
		},
		{
			"id":          "3",
			"name":        "Item 3",
			"description": "This is the third item",
			"status":      "active",
			"created_at":  "2024-01-13T09:15:00Z",
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/example/items-list.html", gin.H{
			"items": items,
		})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (p *Plugin) createItem(c *gin.Context) {
	var req struct {
		Name        string `json:"name" form:"name"`
		Description string `json:"description" form:"description"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, save to database
	item := gin.H{
		"id":          "new-item-id",
		"name":        req.Name,
		"description": req.Description,
		"status":      "active",
		"created_at":  "2024-01-15T10:00:00Z",
	}

	p.logger.Infof("Created item: %s", req.Name)

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusCreated, "partials/example/item-row.html", gin.H{
			"item": item,
		})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (p *Plugin) getItem(c *gin.Context) {
	id := c.Param("id")

	// Mock item - in production, fetch from database
	item := gin.H{
		"id":          id,
		"name":        "Item " + id,
		"description": "Description for item " + id,
		"status":      "active",
		"created_at":  "2024-01-15T10:00:00Z",
		"updated_at":  "2024-01-15T12:00:00Z",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/example/item-detail.html", gin.H{
			"item": item,
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (p *Plugin) updateItem(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Name        string `json:"name" form:"name"`
		Description string `json:"description" form:"description"`
		Status      string `json:"status" form:"status"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, update in database
	item := gin.H{
		"id":          id,
		"name":        req.Name,
		"description": req.Description,
		"status":      req.Status,
		"updated_at":  "2024-01-15T12:00:00Z",
	}

	p.logger.Infof("Updated item: %s", id)

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/example/item-row.html", gin.H{
			"item": item,
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (p *Plugin) deleteItem(c *gin.Context) {
	id := c.Param("id")

	// In production, delete from database
	p.logger.Infof("Deleted item: %s", id)

	if c.GetHeader("HX-Request") == "true" {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Item deleted successfully",
	})
}
