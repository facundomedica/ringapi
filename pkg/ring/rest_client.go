package ring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	clientAPIBaseURL   = "https://api.ring.com/clients_api/"
	deviceAPIBaseURL   = "https://api.ring.com/devices/v1/"
	commandsAPIBaseURL = "https://api.ring.com/commands/v1/"
	appAPIBaseURL      = "https://prd-api-us.prd.rings.solutions/api/v1/"
	oauthTokenURL      = "https://oauth.ring.com/oauth/token"
	apiVersion         = 11
)

// ClientAPI returns the full URL for a clients_api endpoint
func ClientAPI(path string) string {
	return clientAPIBaseURL + path
}

// DeviceAPI returns the full URL for a devices/v1 endpoint
func DeviceAPI(path string) string {
	return deviceAPIBaseURL + path
}

// CommandsAPI returns the full URL for a commands/v1 endpoint
func CommandsAPI(path string) string {
	return commandsAPIBaseURL + path
}

// AppAPI returns the full URL for an app API endpoint
func AppAPI(path string) string {
	return appAPIBaseURL + path
}

// RingRestClient handles authentication and HTTP requests to Ring API
type RingRestClient struct {
	httpClient   *http.Client
	authConfig   *AuthConfig
	hardwareID   string
	refreshToken string

	// Authentication state
	authMutex     sync.RWMutex
	currentAuth   *AuthTokenResponse
	authExpiresAt time.Time

	// Session metadata
	baseSessionMetadata SessionMetadata

	// Callbacks
	onRefreshTokenUpdated func(oldToken, newToken string)
	onSession             func(session *SessionResponse)
}

// RestClientOption is a functional option for RingRestClient
type RestClientOption func(*RingRestClient)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) RestClientOption {
	return func(rc *RingRestClient) {
		rc.httpClient = client
	}
}

// WithSessionMetadata sets custom session metadata
func WithSessionMetadata(metadata SessionMetadata) RestClientOption {
	return func(rc *RingRestClient) {
		rc.baseSessionMetadata = metadata
	}
}

// WithRefreshTokenCallback sets a callback for when the refresh token is updated
func WithRefreshTokenCallback(callback func(oldToken, newToken string)) RestClientOption {
	return func(rc *RingRestClient) {
		rc.onRefreshTokenUpdated = callback
	}
}

// WithSessionCallback sets a callback for when a session is created
func WithSessionCallback(callback func(session *SessionResponse)) RestClientOption {
	return func(rc *RingRestClient) {
		rc.onSession = callback
	}
}

// NewRingRestClient creates a new Ring REST client
func NewRingRestClient(refreshToken string, options ...RestClientOption) (*RingRestClient, error) {
	authConfig, err := ParseAuthConfig(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to parse refresh token: %w", err)
	}

	hardwareID := authConfig.HardwareID
	if hardwareID == "" {
		hardwareID = GenerateHardwareID()
		authConfig.HardwareID = hardwareID
	}

	client := &RingRestClient{
		httpClient:   &http.Client{Timeout: 20 * time.Second},
		authConfig:   authConfig,
		hardwareID:   hardwareID,
		refreshToken: refreshToken,
		baseSessionMetadata: SessionMetadata{
			APIVersion:  apiVersion,
			DeviceModel: "ring-client-api",
		},
	}

	// Apply options
	for _, opt := range options {
		opt(client)
	}

	return client, nil
}

// GetAuth retrieves or refreshes the authentication token
func (rc *RingRestClient) GetAuth(ctx context.Context) (*AuthTokenResponse, error) {
	rc.authMutex.RLock()
	if rc.currentAuth != nil && time.Now().Before(rc.authExpiresAt) {
		auth := rc.currentAuth
		rc.authMutex.RUnlock()
		return auth, nil
	}
	rc.authMutex.RUnlock()

	// Need to refresh
	rc.authMutex.Lock()
	defer rc.authMutex.Unlock()

	// Double-check after acquiring write lock
	if rc.currentAuth != nil && time.Now().Before(rc.authExpiresAt) {
		return rc.currentAuth, nil
	}

	// Prepare grant data - OAuth requires form encoding, not JSON
	formData := url.Values{}
	formData.Set("client_id", "ring_official_android")
	formData.Set("scope", "client")

	if rc.authConfig.RefreshToken != "" {
		formData.Set("grant_type", "refresh_token")
		formData.Set("refresh_token", rc.authConfig.RefreshToken)
	} else {
		return nil, fmt.Errorf("no refresh token available")
	}

	// Make the auth request with form-encoded body
	req, err := http.NewRequestWithContext(ctx, "POST", oauthTokenURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create auth request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("2fa-support", "true")
	req.Header.Set("2fa-code", "")
	req.Header.Set("hardware_id", rc.hardwareID)
	req.Header.Set("User-Agent", "android:com.ringapp")

	resp, err := rc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute auth request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read auth response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// Try to parse error response
		var errResp Auth2faResponse
		if err := json.Unmarshal(body, &errResp); err == nil {
			if resp.StatusCode == 412 {
				return nil, fmt.Errorf("2FA required: %s", errResp.ErrorDescription)
			}
			return nil, fmt.Errorf("authentication failed: %s", errResp.Error)
		}
		return nil, NewRingError(resp.StatusCode, "authentication failed", string(body))
	}

	var authResp AuthTokenResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return nil, fmt.Errorf("failed to parse auth response: %w", err)
	}

	// Update auth config with new refresh token
	oldRefreshToken := rc.refreshToken
	rc.authConfig.RefreshToken = authResp.RefreshToken
	rc.authConfig.HardwareID = rc.hardwareID

	newRefreshToken, err := EncodeAuthConfig(rc.authConfig)
	if err != nil {
		slog.Warn("failed to encode auth config", "error", err)
		newRefreshToken = authResp.RefreshToken
	}

	rc.refreshToken = newRefreshToken
	rc.currentAuth = &authResp
	rc.authExpiresAt = time.Now().Add(time.Duration(authResp.ExpiresIn-60) * time.Second)

	// Notify callback
	if rc.onRefreshTokenUpdated != nil {
		rc.onRefreshTokenUpdated(oldRefreshToken, newRefreshToken)
	}

	return &authResp, nil
}

// GetSession creates or retrieves a Ring session
func (rc *RingRestClient) GetSession(ctx context.Context) (*SessionResponse, error) {
	auth, err := rc.GetAuth(ctx)
	if err != nil {
		return nil, err
	}

	sessionReq := map[string]interface{}{
		"device": map[string]interface{}{
			"hardware_id": rc.hardwareID,
			"metadata":    rc.baseSessionMetadata,
			"os":          "android",
		},
	}

	reqBody, err := json.Marshal(sessionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal session request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", ClientAPI("session"), bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create session request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", auth.AccessToken))

	resp, err := rc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute session request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read session response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, NewRingError(resp.StatusCode, "session creation failed", string(body))
	}

	var sessionResp SessionResponse
	if err := json.Unmarshal(body, &sessionResp); err != nil {
		return nil, fmt.Errorf("failed to parse session response: %w", err)
	}

	// Notify callback
	if rc.onSession != nil {
		rc.onSession(&sessionResp)
	}

	return &sessionResp, nil
}

// Request makes an authenticated request to the Ring API
func (rc *RingRestClient) Request(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	auth, err := rc.GetAuth(ctx)
	if err != nil {
		return nil, err
	}

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", auth.AccessToken))
	req.Header.Set("hardware_id", rc.hardwareID)
	req.Header.Set("User-Agent", "android:com.ringapp")

	resp, err := rc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Check for specific error codes
		var errorResp struct {
			Errors []int `json:"errors"`
		}
		if err := json.Unmarshal(respBody, &errorResp); err == nil && len(errorResp.Errors) > 0 {
			var errorMsgs []string
			for _, code := range errorResp.Errors {
				if msg, ok := ErrorCodeMessages[code]; ok {
					errorMsgs = append(errorMsgs, msg)
				}
			}
			if len(errorMsgs) > 0 {
				return nil, NewRingError(resp.StatusCode, fmt.Sprintf("API errors: %v", errorMsgs), errorResp.Errors)
			}
		}

		// Handle 401 - refresh auth and retry once
		if resp.StatusCode == http.StatusUnauthorized {
			// Clear current auth to force refresh
			rc.authMutex.Lock()
			rc.currentAuth = nil
			rc.authMutex.Unlock()

			// Don't retry automatically here to avoid infinite recursion
			// Let the caller handle retry logic
		}

		return nil, NewRingError(resp.StatusCode, "request failed", string(respBody))
	}

	return respBody, nil
}

// GetCurrentRefreshToken returns the current refresh token
func (rc *RingRestClient) GetCurrentRefreshToken() string {
	return rc.refreshToken
}
