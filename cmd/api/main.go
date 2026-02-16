package main

import (
	"log"
	"os"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/handlers"
	"github.com/enterprise/saas-platform/internal/middleware"
	"github.com/enterprise/saas-platform/internal/plugins"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	logger := logger.NewLogger()
	logger.Info("Starting SaaS Platform...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration: ", err)
	}

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Supabase client
	supabaseClient, err := supabase.NewClient(cfg.SupabaseURL, cfg.SupabaseKey, cfg.SupabaseJWTSecret)
	if err != nil {
		logger.Fatal("Failed to initialize Supabase client: ", err)
	}
	logger.Info("Supabase client initialized")

	// Initialize plugin registry
	pluginRegistry := plugins.NewRegistry(logger)

	// Register core plugins
	pluginRegistry.Register(plugins.NewDashboardPlugin())
	pluginRegistry.Register(plugins.NewUsersPlugin())
	pluginRegistry.Register(plugins.NewSettingsPlugin())

	// Initialize all plugins
	if err := pluginRegistry.InitializeAll(cfg, supabaseClient); err != nil {
		logger.Fatal("Failed to initialize plugins: ", err)
	}

	// Create Gin router
	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RateLimiter(cfg.RateLimitRequests, cfg.RateLimitWindow))

	// Static files
	r.Static("/static", "./web/static")
	r.StaticFile("/favicon.ico", "./web/static/favicon.ico")

	// Load HTML templates
	r.LoadHTMLGlob("web/templates/**/*")

	// Health check
	r.GET("/health", handlers.HealthCheck)

	// Public routes
	public := r.Group("/")
	{
		public.GET("/", handlers.HomePage)
		public.GET("/login", handlers.LoginPage)
		public.POST("/auth/login", handlers.Login(supabaseClient))
		public.POST("/auth/register", handlers.Register(supabaseClient))
		public.POST("/auth/logout", handlers.Logout(supabaseClient))
		public.GET("/auth/callback", handlers.AuthCallback(supabaseClient))
	}

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired(supabaseClient))
	{
		protected.GET("/dashboard", handlers.DashboardPage)
		protected.GET("/api/user", handlers.GetCurrentUser(supabaseClient))
	}

	// Plugin routes
	pluginRegistry.RegisterRoutes(r, supabaseClient, logger)

	// API routes (protected)
	api := r.Group("/api/v1")
	api.Use(middleware.AuthRequired(supabaseClient))
	api.Use(middleware.RequireJSON())
	{
		api.GET("/health", handlers.APIHealthCheck)
	}

	// Start server
	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	logger.Info("Server starting on port: ", port)
	if err := r.Run(":" + port); err != nil {
		logger.Fatal("Failed to start server: ", err)
		os.Exit(1)
	}
}
