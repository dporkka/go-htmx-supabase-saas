package plugins

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/enterprise/saas-platform/internal/config"
	"github.com/enterprise/saas-platform/internal/middleware"
	"github.com/enterprise/saas-platform/internal/supabase"
	"github.com/enterprise/saas-platform/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Plugin represents a plugin interface that all plugins must implement
type Plugin interface {
	// Metadata
	Name() string
	Version() string
	Description() string
	Author() string

	// Lifecycle
	Initialize(ctx context.Context, config *config.Config, client *supabase.Client, logger *logger.Logger) error
	Shutdown(ctx context.Context) error

	// Routes
	RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc)

	// Hooks
	GetHooks() []Hook

	// Menu items
	GetMenuItems() []MenuItem

	// Permissions
	GetPermissions() []Permission

	// Enabled
	IsEnabled() bool
	Enable()
	Disable()
}

// Hook represents a plugin hook that can be registered
type Hook struct {
	Name     string
	Priority int
	Handler  interface{}
}

// MenuItem represents a menu item contributed by a plugin
type MenuItem struct {
	ID         string
	Label      string
	Icon       string
	Route      string
	Position   int
	ParentID   string
	Permission string
}

// Permission represents a permission defined by a plugin
type Permission struct {
	ID          string
	Name        string
	Description string
	Category    string
}

// Registry manages all plugins
type Registry struct {
	mu       sync.RWMutex
	plugins  map[string]Plugin
	hooks    map[string][]Hook
	logger   *logger.Logger
	menuItems []MenuItem
}

// NewRegistry creates a new plugin registry
func NewRegistry(logger *logger.Logger) *Registry {
	return &Registry{
		plugins:   make(map[string]Plugin),
		hooks:     make(map[string][]Hook),
		logger:    logger,
		menuItems: make([]MenuItem, 0),
	}
}

// Register registers a plugin
func (r *Registry) Register(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := plugin.Name()
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %s is already registered", name)
	}

	r.plugins[name] = plugin
	r.logger.Infof("Plugin registered: %s v%s by %s", name, plugin.Version(), plugin.Author())

	// Register plugin hooks
	for _, hook := range plugin.GetHooks() {
		r.registerHook(hook)
	}

	// Register menu items
	r.menuItems = append(r.menuItems, plugin.GetMenuItems()...)

	return nil
}

// Unregister unregisters a plugin
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s is not registered", name)
	}

	// Shutdown the plugin
	ctx := context.Background()
	if err := plugin.Shutdown(ctx); err != nil {
		r.logger.Warnf("Error shutting down plugin %s: %v", name, err)
	}

	delete(r.plugins, name)
	r.logger.Infof("Plugin unregistered: %s", name)

	return nil
}

// Get returns a plugin by name
func (r *Registry) Get(name string) (Plugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	return plugin, exists
}

// GetAll returns all registered plugins
func (r *Registry) GetAll() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugins := make([]Plugin, 0, len(r.plugins))
	for _, plugin := range r.plugins {
		plugins = append(plugins, plugin)
	}

	return plugins
}

// GetEnabled returns all enabled plugins
func (r *Registry) GetEnabled() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugins := make([]Plugin, 0)
	for _, plugin := range r.plugins {
		if plugin.IsEnabled() {
			plugins = append(plugins, plugin)
		}
	}

	return plugins
}

// InitializeAll initializes all registered plugins
func (r *Registry) InitializeAll(cfg *config.Config, client *supabase.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for name, plugin := range r.plugins {
		if !plugin.IsEnabled() {
			r.logger.Infof("Skipping disabled plugin: %s", name)
			continue
		}

		ctx := context.Background()
		if err := plugin.Initialize(ctx, cfg, client, r.logger); err != nil {
			return fmt.Errorf("failed to initialize plugin %s: %w", name, err)
		}

		r.logger.Infof("Plugin initialized: %s", name)
	}

	return nil
}

// ShutdownAll shuts down all registered plugins
func (r *Registry) ShutdownAll() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for name, plugin := range r.plugins {
		ctx := context.Background()
		if err := plugin.Shutdown(ctx); err != nil {
			r.logger.Warnf("Error shutting down plugin %s: %v", name, err)
		}
	}

	return nil
}

// RegisterRoutes registers routes for all plugins
func (r *Registry) RegisterRoutes(router *gin.Engine, client *supabase.Client, logger *logger.Logger) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Create plugin routes group
	pluginGroup := router.Group("/plugins")
	pluginGroup.Use(middleware.AuthRequired(client))

	for name, plugin := range r.plugins {
		if !plugin.IsEnabled() {
			continue
		}

		// Create plugin-specific group
		pluginRouter := pluginGroup.Group("/" + name)
		plugin.RegisterRoutes(pluginRouter, middleware.AuthRequired(client))

		logger.Infof("Routes registered for plugin: %s", name)
	}
}

// GetMenuItems returns all menu items from all plugins
func (r *Registry) GetMenuItems() []MenuItem {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent external modification
	items := make([]MenuItem, len(r.menuItems))
	copy(items, r.menuItems)

	return items
}

// GetPermissions returns all permissions from all plugins
func (r *Registry) GetPermissions() []Permission {
	r.mu.RLock()
	defer r.mu.RUnlock()

	permissions := make([]Permission, 0)
	for _, plugin := range r.plugins {
		permissions = append(permissions, plugin.GetPermissions()...)
	}

	return permissions
}

// ExecuteHook executes all handlers for a given hook
func (r *Registry) ExecuteHook(name string, data interface{}) error {
	r.mu.RLock()
	hooks, exists := r.hooks[name]
	r.mu.RUnlock()

	if !exists {
		return nil
	}

	for _, hook := range hooks {
		if handler, ok := hook.Handler.(func(interface{}) error); ok {
			if err := handler(data); err != nil {
				r.logger.Warnf("Hook %s handler error: %v", name, err)
			}
		}
	}

	return nil
}

// registerHook registers a hook
func (r *Registry) registerHook(hook Hook) {
	if _, exists := r.hooks[hook.Name]; !exists {
		r.hooks[hook.Name] = make([]Hook, 0)
	}

	r.hooks[hook.Name] = append(r.hooks[hook.Name], hook)

	// Sort hooks by priority
	sortHooks(r.hooks[hook.Name])
}

// sortHooks sorts hooks by priority (higher priority first)
func sortHooks(hooks []Hook) {
	sort.Slice(hooks, func(i, j int) bool {
		return hooks[i].Priority > hooks[j].Priority
	})
}

// BasePlugin provides a base implementation of the Plugin interface
type BasePlugin struct {
	name        string
	version     string
	description string
	author      string
	enabled     bool
	config      map[string]interface{}
}

// NewBasePlugin creates a new base plugin
func NewBasePlugin(name, version, description, author string) *BasePlugin {
	return &BasePlugin{
		name:        name,
		version:     version,
		description: description,
		author:      author,
		enabled:     true,
		config:      make(map[string]interface{}),
	}
}

// Name returns the plugin name
func (p *BasePlugin) Name() string {
	return p.name
}

// Version returns the plugin version
func (p *BasePlugin) Version() string {
	return p.version
}

// Description returns the plugin description
func (p *BasePlugin) Description() string {
	return p.description
}

// Author returns the plugin author
func (p *BasePlugin) Author() string {
	return p.author
}

// IsEnabled returns whether the plugin is enabled
func (p *BasePlugin) IsEnabled() bool {
	return p.enabled
}

// Enable enables the plugin
func (p *BasePlugin) Enable() {
	p.enabled = true
}

// Disable disables the plugin
func (p *BasePlugin) Disable() {
	p.enabled = false
}

// GetHooks returns the plugin hooks (override in implementation)
func (p *BasePlugin) GetHooks() []Hook {
	return make([]Hook, 0)
}

// GetMenuItems returns the plugin menu items (override in implementation)
func (p *BasePlugin) GetMenuItems() []MenuItem {
	return make([]MenuItem, 0)
}

// GetPermissions returns the plugin permissions (override in implementation)
func (p *BasePlugin) GetPermissions() []Permission {
	return make([]Permission, 0)
}

// RegisterRoutes registers the plugin routes (override in implementation)
func (p *BasePlugin) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// Override in implementation
}

// Initialize initializes the plugin (override in implementation)
func (p *BasePlugin) Initialize(ctx context.Context, config *config.Config, client *supabase.Client, logger *logger.Logger) error {
	// Override in implementation
	return nil
}

// Shutdown shuts down the plugin (override in implementation)
func (p *BasePlugin) Shutdown(ctx context.Context) error {
	// Override in implementation
	return nil
}
