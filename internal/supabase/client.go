package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Client represents a Supabase client
type Client struct {
	baseURL    string
	apiKey     string
	jwtSecret  string
	httpClient *http.Client
}

// NewClient creates a new Supabase client
func NewClient(baseURL, apiKey, jwtSecret string) (*Client, error) {
	if baseURL == "" || apiKey == "" {
		return nil, fmt.Errorf("supabase URL and API key are required")
	}

	return &Client{
		baseURL:   baseURL,
		apiKey:    apiKey,
		jwtSecret: jwtSecret,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// User represents a Supabase user
type User struct {
	ID           string                 `json:"id"`
	Email        string                 `json:"email"`
	Phone        string                 `json:"phone"`
	Role         string                 `json:"role"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	LastSignInAt *time.Time             `json:"last_sign_in_at"`
	AppMetadata  map[string]interface{} `json:"app_metadata"`
	UserMetadata map[string]interface{} `json:"user_metadata"`
	Aud          string                 `json:"aud"`
	ConfirmationSentAt *time.Time       `json:"confirmation_sent_at"`
	RecoverySentAt     *time.Time       `json:"recovery_sent_at"`
	EmailChangeSentAt  *time.Time       `json:"email_change_sent_at"`
	NewEmail           string           `json:"new_email"`
	InvitedAt          *time.Time       `json:"invited_at"`
	ActionLink         string           `json:"action_link"`
}

// Session represents a user session
type Session struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

// AuthResponse represents the response from auth endpoints
type AuthResponse struct {
	User    *User   `json:"user"`
	Session *Session `json:"session"`
	Error   *AuthError `json:"error"`
}

// AuthError represents an authentication error
type AuthError struct {
	Message   string `json:"message"`
	StatusCode int   `json:"status_code"`
}

func (e *AuthError) Error() string {
	return e.Message
}

// SignUp signs up a new user
func (c *Client) SignUp(ctx context.Context, email, password string, metadata map[string]interface{}) (*AuthResponse, error) {
	body := map[string]interface{}{
		"email":    email,
		"password": password,
	}
	if metadata != nil {
		body["data"] = metadata
	}

	return c.authRequest(ctx, "signup", body)
}

// SignIn signs in a user with email and password
func (c *Client) SignIn(ctx context.Context, email, password string) (*AuthResponse, error) {
	body := map[string]interface{}{
		"email":    email,
		"password": password,
	}

	return c.authRequest(ctx, "token?grant_type=password", body)
}

// SignOut signs out a user
func (c *Client) SignOut(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", c.authURL("logout"), nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("signout failed: %s", string(body))
	}

	return nil
}

// GetUser gets the current user from a token
func (c *Client) GetUser(ctx context.Context, token string) (*User, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.authURL("user"), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get user failed: %s", string(body))
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

// RefreshToken refreshes an access token
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	body := map[string]interface{}{
		"refresh_token": refreshToken,
	}

	return c.authRequest(ctx, "token?grant_type=refresh_token", body)
}

// VerifyToken verifies a JWT token and returns the user ID
func (c *Client) VerifyToken(tokenString string) (string, error) {
	if c.jwtSecret == "" {
		return "", fmt.Errorf("JWT secret not configured")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(c.jwtSecret), nil
	})

	if err != nil {
		return "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		sub, ok := claims["sub"].(string)
		if !ok {
			return "", fmt.Errorf("invalid token claims")
		}
		return sub, nil
	}

	return "", fmt.Errorf("invalid token")
}

// Database query methods

// Select performs a SELECT query on a table
func (c *Client) Select(ctx context.Context, table string, columns []string, filter map[string]interface{}) ([]map[string]interface{}, error) {
	url := c.restURL(table)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Add columns
	if len(columns) > 0 {
		cols := ""
		for i, col := range columns {
			if i > 0 {
				cols += ","
			}
			cols += col
		}
		req.Header.Set("Prefer", "return=representation")
		q := req.URL.Query()
		q.Add("select", cols)
		req.URL.RawQuery = q.Encode()
	}

	req.Header.Set("apikey", c.apiKey)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("select failed: %s", string(body))
	}

	var result []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// Insert performs an INSERT query
func (c *Client) Insert(ctx context.Context, table string, data interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.restURL(table), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", c.apiKey)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("insert failed: %s", string(body))
	}

	var result []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result) > 0 {
		return result[0], nil
	}

	return nil, nil
}

// Update performs an UPDATE query
func (c *Client) Update(ctx context.Context, table string, id string, data interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s?id=eq.%s", c.restURL(table), id)
	req, err := http.NewRequestWithContext(ctx, "PATCH", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", c.apiKey)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("update failed: %s", string(body))
	}

	var result []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result) > 0 {
		return result[0], nil
	}

	return nil, nil
}

// Delete performs a DELETE query
func (c *Client) Delete(ctx context.Context, table string, id string) error {
	url := fmt.Sprintf("%s?id=eq.%s", c.restURL(table), id)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("apikey", c.apiKey)
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed: %s", string(body))
	}

	return nil
}

// Helper methods

func (c *Client) authURL(endpoint string) string {
	return fmt.Sprintf("%s/auth/v1/%s", c.baseURL, endpoint)
}

func (c *Client) restURL(table string) string {
	return fmt.Sprintf("%s/rest/v1/%s", c.baseURL, table)
}

func (c *Client) authRequest(ctx context.Context, endpoint string, body interface{}) (*AuthResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.authURL(endpoint), bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(respBody, &authResp); err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var authError AuthError
		if err := json.Unmarshal(respBody, &authError); err == nil {
			return &authResp, &authError
		}
		return &authResp, fmt.Errorf("auth request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return &authResp, nil
}
