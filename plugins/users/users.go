package users

import (
	"context"
	"net/http"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/plugins"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Plugin represents the users plugin
type Plugin struct {
	*plugins.BasePlugin
	client *supabase.Client
	logger *logger.Logger
}

// NewUsersPlugin creates a new users plugin
func NewUsersPlugin() plugins.Plugin {
	return &Plugin{
		BasePlugin: plugins.NewBasePlugin(
			"users",
			"1.0.0",
			"User management for the SaaS platform",
			"Enterprise Team",
		),
	}
}

// Initialize initializes the plugin
func (p *Plugin) Initialize(ctx context.Context, cfg *config.Config, client *supabase.Client, logger *logger.Logger) error {
	p.client = client
	p.logger = logger
	p.logger.Info("Users plugin initialized")
	return nil
}

// Shutdown shuts down the plugin
func (p *Plugin) Shutdown(ctx context.Context) error {
	p.logger.Info("Users plugin shutdown")
	return nil
}

// RegisterRoutes registers the plugin routes
func (p *Plugin) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	router.GET("", authMiddleware, p.listUsers)
	router.GET("/:id", authMiddleware, p.getUser)
	router.POST("", authMiddleware, p.createUser)
	router.PUT("/:id", authMiddleware, p.updateUser)
	router.DELETE("/:id", authMiddleware, p.deleteUser)
	router.GET("/:id/activity", authMiddleware, p.getUserActivity)
	router.POST("/:id/invite", authMiddleware, p.inviteUser)
}

// GetMenuItems returns the plugin menu items
func (p *Plugin) GetMenuItems() []plugins.MenuItem {
	return []plugins.MenuItem{
		{
			ID:       "users",
			Label:    "Users",
			Icon:     "users",
			Route:    "/plugins/users",
			Position: 10,
		},
		{
			ID:       "users-list",
			Label:    "All Users",
			Icon:     "list",
			Route:    "/plugins/users",
			Position: 1,
			ParentID: "users",
		},
		{
			ID:         "users-invite",
			Label:      "Invite User",
			Icon:       "user-plus",
			Route:      "/plugins/users/invite",
			Position:   2,
			ParentID:   "users",
			Permission: "users.create",
		},
	}
}

// GetPermissions returns the plugin permissions
func (p *Plugin) GetPermissions() []plugins.Permission {
	return []plugins.Permission{
		{
			ID:          "users.view",
			Name:        "View Users",
			Description: "View user list and details",
			Category:    "Users",
		},
		{
			ID:          "users.create",
			Name:        "Create Users",
			Description: "Create new users",
			Category:    "Users",
		},
		{
			ID:          "users.edit",
			Name:        "Edit Users",
			Description: "Edit existing users",
			Category:    "Users",
		},
		{
			ID:          "users.delete",
			Name:        "Delete Users",
			Description: "Delete users",
			Category:    "Users",
		},
		{
			ID:          "users.invite",
			Name:        "Invite Users",
			Description: "Send invitations to new users",
			Category:    "Users",
		},
	}
}

// GetHooks returns the plugin hooks
func (p *Plugin) GetHooks() []plugins.Hook {
	return []plugins.Hook{
		{
			Name:     "user.created",
			Priority: 10,
			Handler: func(data interface{}) error {
				p.logger.Info("User created hook triggered")
				return nil
			},
		},
		{
			Name:     "user.updated",
			Priority: 10,
			Handler: func(data interface{}) error {
				p.logger.Info("User updated hook triggered")
				return nil
			},
		},
	}
}

// Handler methods

func (p *Plugin) listUsers(c *gin.Context) {
	// Mock users data - in production, fetch from database
	users := []gin.H{
		{
			"id":         "1",
			"email":      "admin@example.com",
			"first_name": "Admin",
			"last_name":  "User",
			"role":       "admin",
			"status":     "active",
			"created_at": "2024-01-01T00:00:00Z",
		},
		{
			"id":         "2",
			"email":      "john@example.com",
			"first_name": "John",
			"last_name":  "Doe",
			"role":       "user",
			"status":     "active",
			"created_at": "2024-01-10T00:00:00Z",
		},
		{
			"id":         "3",
			"email":      "jane@example.com",
			"first_name": "Jane",
			"last_name":  "Smith",
			"role":       "user",
			"status":     "pending",
			"created_at": "2024-01-15T00:00:00Z",
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/users/list.html", gin.H{
			"users": users,
		})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (p *Plugin) getUser(c *gin.Context) {
	id := c.Param("id")

	// Mock user data
	user := gin.H{
		"id":          id,
		"email":       "john@example.com",
		"first_name":  "John",
		"last_name":   "Doe",
		"role":        "user",
		"status":      "active",
		"created_at":  "2024-01-10T00:00:00Z",
		"last_login":  "2024-01-15T08:30:00Z",
		"avatar_url":  "",
		"phone":       "+1 555-0123",
		"department":  "Engineering",
		"job_title":   "Software Engineer",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/users/detail.html", gin.H{
			"user": user,
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (p *Plugin) createUser(c *gin.Context) {
	var req struct {
		Email     string `json:"email" form:"email"`
		FirstName string `json:"first_name" form:"first_name"`
		LastName  string `json:"last_name" form:"last_name"`
		Role      string `json:"role" form:"role"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, create user in database
	user := gin.H{
		"id":         "new-user-id",
		"email":      req.Email,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"role":       req.Role,
		"status":     "active",
		"created_at": "2024-01-15T10:00:00Z",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusCreated, "partials/users/row.html", gin.H{
			"user": user,
		})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (p *Plugin) updateUser(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		FirstName string `json:"first_name" form:"first_name"`
		LastName  string `json:"last_name" form:"last_name"`
		Role      string `json:"role" form:"role"`
		Status    string `json:"status" form:"status"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, update user in database
	user := gin.H{
		"id":         id,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"role":       req.Role,
		"status":     req.Status,
		"updated_at": "2024-01-15T10:00:00Z",
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/users/row.html", gin.H{
			"user": user,
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (p *Plugin) deleteUser(c *gin.Context) {
	id := c.Param("id")

	// In production, delete user from database
	p.logger.Infof("Deleting user: %s", id)

	if c.GetHeader("HX-Request") == "true" {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func (p *Plugin) getUserActivity(c *gin.Context) {
	id := c.Param("id")

	// Mock activity data
	activities := []gin.H{
		{
			"id":        "1",
			"type":      "login",
			"message":   "User logged in",
			"timestamp": "2024-01-15T08:30:00Z",
			"ip":        "192.168.1.1",
		},
		{
			"id":        "2",
			"type":      "profile_update",
			"message":   "Profile updated",
			"timestamp": "2024-01-14T15:20:00Z",
			"ip":        "192.168.1.1",
		},
	}

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/users/activity.html", gin.H{
			"activities": activities,
			"userId":     id,
		})
		return
	}

	c.JSON(http.StatusOK, activities)
}

func (p *Plugin) inviteUser(c *gin.Context) {
	var req struct {
		Email     string `json:"email" form:"email"`
		FirstName string `json:"first_name" form:"first_name"`
		LastName  string `json:"last_name" form:"last_name"`
		Role      string `json:"role" form:"role"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In production, send invitation email
	p.logger.Infof("Inviting user: %s", req.Email)

	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
			"message": "Invitation sent successfully",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Invitation sent successfully"})
}
