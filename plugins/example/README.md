# Example Plugin

This is an example plugin demonstrating the plugin architecture of the SaaS Platform.

## Structure

```
example/
├── README.md
├── example.go          # Main plugin implementation
└── templates/          # Plugin-specific templates
    └── example.html
```

## Features

This example plugin demonstrates:

- Plugin lifecycle (Initialize/Shutdown)
- Route registration
- Menu item registration
- Permission definitions
- Hook registration
- HTMX integration
- Database operations

## Usage

To use this plugin as a template:

1. Copy this directory to `plugins/yourplugin/`
2. Rename `example.go` to `yourplugin.go`
3. Update the package name and struct names
4. Implement your plugin logic
5. Register in `cmd/api/main.go`

## API Endpoints

- `GET /plugins/example` - Main plugin page
- `GET /plugins/example/data` - Get plugin data (JSON)
- `POST /plugins/example/action` - Perform action

## Hooks

This plugin registers the following hooks:

- `user.created` - Logs when a new user is created
- `user.login` - Logs when a user logs in
