package handlers

import (
	"net/http"

	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/gin-gonic/gin"
)

// HealthCheck handles health check requests
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"version":   "1.0.0",
		"service":   "saas-platform",
	})
}

// APIHealthCheck handles API health check requests
func APIHealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"version": "1.0.0",
		"api":     "v1",
	})
}

// HomePage handles the home page
func HomePage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/home.html", gin.H{
		"title":       "Welcome to SaaS Platform",
		"description": "Enterprise-grade SaaS platform built with Go, Gin, and HTMX",
	})
}

// LoginPage handles the login page
func LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/login.html", gin.H{
		"title": "Sign In",
	})
}

// DashboardPage handles the dashboard page
func DashboardPage(c *gin.Context) {
	user, _ := c.Get("user")
	c.HTML(http.StatusOK, "pages/dashboard.html", gin.H{
		"title":     "Dashboard",
		"user":      user,
		"pageTitle": "Dashboard",
	})
}

// Login handles user login
func Login(client *supabase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" form:"email"`
			Password string `json:"password" form:"password"`
		}

		// Try to bind JSON first, then form data
		if err := c.ShouldBindJSON(&req); err != nil {
			if err := c.ShouldBind(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
				return
			}
		}

		if req.Email == "" || req.Password == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
			return
		}

		resp, err := client.SignIn(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		if resp.Error != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": resp.Error.Message})
			return
		}

		// Set auth cookie
		c.SetCookie("auth_token", resp.Session.AccessToken, 86400, "/", "", false, true)

		// Check if HTMX request
		if c.GetHeader("HX-Request") == "true" {
			c.Header("HX-Redirect", "/dashboard")
			c.Status(http.StatusOK)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user":    resp.User,
			"message": "Login successful",
		})
	}
}

// Register handles user registration
func Register(client *supabase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email     string `json:"email" form:"email"`
			Password  string `json:"password" form:"password"`
			FirstName string `json:"first_name" form:"first_name"`
			LastName  string `json:"last_name" form:"last_name"`
		}

		// Try to bind JSON first, then form data
		if err := c.ShouldBindJSON(&req); err != nil {
			if err := c.ShouldBind(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
				return
			}
		}

		if req.Email == "" || req.Password == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
			return
		}

		metadata := map[string]interface{}{
			"first_name": req.FirstName,
			"last_name":  req.LastName,
		}

		resp, err := client.SignUp(c.Request.Context(), req.Email, req.Password, metadata)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if resp.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": resp.Error.Message})
			return
		}

		// Check if HTMX request
		if c.GetHeader("HX-Request") == "true" {
			c.HTML(http.StatusOK, "partials/success-message.html", gin.H{
				"message": "Registration successful! Please check your email to verify your account.",
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"user":    resp.User,
			"message": "Registration successful. Please check your email to verify your account.",
		})
	}
}

// Logout handles user logout
func Logout(client *supabase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie("auth_token")
		if token != "" {
			_ = client.SignOut(c.Request.Context(), token)
		}

		// Clear auth cookie
		c.SetCookie("auth_token", "", -1, "/", "", false, true)

		// Check if HTMX request
		if c.GetHeader("HX-Request") == "true" {
			c.Header("HX-Redirect", "/login")
			c.Status(http.StatusOK)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
	}
}

// AuthCallback handles OAuth callbacks
func AuthCallback(client *supabase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code is required"})
			return
		}

		// Handle OAuth callback (implementation depends on OAuth provider)
		// This is a placeholder - you'll need to implement the actual OAuth flow

		c.Redirect(http.StatusFound, "/dashboard")
	}
}

// GetCurrentUser returns the current authenticated user
func GetCurrentUser(client *supabase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}

// NotFound handles 404 errors
func NotFound(c *gin.Context) {
	if c.GetHeader("HX-Request") == "true" {
		c.HTML(http.StatusNotFound, "partials/error-message.html", gin.H{
			"status":  404,
			"message": "Page not found",
		})
		return
	}

	c.HTML(http.StatusNotFound, "pages/error.html", gin.H{
		"status":  404,
		"message": "Page not found",
	})
}

// ErrorHandler handles errors
func ErrorHandler(c *gin.Context) {
	c.Next()

	if len(c.Errors) > 0 {
		err := c.Errors.Last()
		
		if c.GetHeader("HX-Request") == "true" {
			c.HTML(http.StatusInternalServerError, "partials/error-message.html", gin.H{
				"status":  500,
				"message": err.Error(),
			})
			return
		}

		c.HTML(http.StatusInternalServerError, "pages/error.html", gin.H{
			"status":  500,
			"message": "Internal server error",
		})
	}
}
