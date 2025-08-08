package magicpods

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HTTPClient handles HTTP communication with MagicPodsCore server
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// NewHTTPClient creates a new HTTP client for MagicPodsCore server
func NewHTTPClient(port int) *HTTPClient {
	return &HTTPClient{
		baseURL: fmt.Sprintf("http://localhost:%d", port),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		timeout: 10 * time.Second,
	}
}

// ServerRequest represents a request to the MagicPodsCore server
type ServerRequest struct {
	Action string                 `json:"action"`
	Params map[string]interface{} `json:"params,omitempty"`
}

// ServerResponse represents a response from the MagicPodsCore server
type ServerResponse struct {
	Status string                 `json:"status"`
	Data   map[string]interface{} `json:"data,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

// IsServerAvailable checks if the MagicPodsCore server is responding
func (hc *HTTPClient) IsServerAvailable(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	req, err := http.NewRequestWithContext(ctx, "GET", hc.baseURL+"/", nil)
	if err != nil {
		return false
	}
	
	resp, err := hc.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	// Any HTTP response means the server is available
	return true
}

// makeRequest makes an HTTP request to the server
func (hc *HTTPClient) makeRequest(ctx context.Context, method, endpoint string, payload interface{}) (*ServerResponse, error) {
	var body io.Reader
	
	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewReader(jsonData)
	}
	
	req, err := http.NewRequestWithContext(ctx, method, hc.baseURL+endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	
	resp, err := hc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	// If we get HTML, the endpoint doesn't exist
	if bytes.Contains(responseBody, []byte("<html>")) {
		return nil, fmt.Errorf("endpoint not found (got HTML response)")
	}
	
	var serverResp ServerResponse
	if err := json.Unmarshal(responseBody, &serverResp); err != nil {
		// If it's not JSON, return the raw response as error
		return nil, fmt.Errorf("non-JSON response: %s", string(responseBody))
	}
	
	return &serverResp, nil
}

// GetBatteryViaHTTP attempts to get battery info via HTTP API
func (hc *HTTPClient) GetBatteryViaHTTP(ctx context.Context) (*BatteryInfo, error) {
	// Try different possible endpoints
	endpoints := []string{
		"/api/battery",
		"/battery",
		"/api/v1/battery",
		"/api/status",
		"/status",
	}
	
	for _, endpoint := range endpoints {
		if battery, err := hc.tryBatteryEndpoint(ctx, endpoint); err == nil {
			return battery, nil
		}
	}
	
	// Try POST requests with JSON
	requests := []ServerRequest{
		{Action: "get_battery"},
		{Action: "battery"},
		{Action: "status"},
	}
	
	for _, req := range requests {
		if battery, err := hc.tryBatteryRequest(ctx, req); err == nil {
			return battery, nil
		}
	}
	
	return nil, fmt.Errorf("no working battery API endpoint found")
}

func (hc *HTTPClient) tryBatteryEndpoint(ctx context.Context, endpoint string) (*BatteryInfo, error) {
	resp, err := hc.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	
	return hc.parseBatteryResponse(resp)
}

func (hc *HTTPClient) tryBatteryRequest(ctx context.Context, req ServerRequest) (*BatteryInfo, error) {
	resp, err := hc.makeRequest(ctx, "POST", "/", req)
	if err != nil {
		return nil, err
	}
	
	return hc.parseBatteryResponse(resp)
}

func (hc *HTTPClient) parseBatteryResponse(resp *ServerResponse) (*BatteryInfo, error) {
	if resp.Status != "ok" && resp.Status != "success" && resp.Status != "" {
		return nil, fmt.Errorf("server error: %s", resp.Error)
	}
	
	// Try to extract battery info from various possible formats
	battery := &BatteryInfo{Left: -1, Right: -1, Case: -1}
	
	if resp.Data != nil {
		if left, ok := resp.Data["left"].(float64); ok {
			battery.Left = int(left)
		}
		if right, ok := resp.Data["right"].(float64); ok {
			battery.Right = int(right)
		}
		if caseLevel, ok := resp.Data["case"].(float64); ok {
			battery.Case = int(caseLevel)
		}
		
		// Also try alternative field names
		if leftBat, ok := resp.Data["left_battery"].(float64); ok {
			battery.Left = int(leftBat)
		}
		if rightBat, ok := resp.Data["right_battery"].(float64); ok {
			battery.Right = int(rightBat)
		}
		if caseBat, ok := resp.Data["case_battery"].(float64); ok {
			battery.Case = int(caseBat)
		}
	}
	
	return battery, nil
}

// SetModeViaHTTP attempts to set audio mode via HTTP API
func (hc *HTTPClient) SetModeViaHTTP(ctx context.Context, mode AudioMode) error {
	// Try different possible endpoints
	endpoints := []string{
		"/api/mode",
		"/mode",
		"/api/v1/mode",
		"/api/set_mode",
		"/set_mode",
	}
	
	modeStr := mode.String()
	
	for _, endpoint := range endpoints {
		if err := hc.trySetModeEndpoint(ctx, endpoint, modeStr); err == nil {
			return nil
		}
	}
	
	// Try POST requests with JSON
	requests := []ServerRequest{
		{Action: "set_mode", Params: map[string]interface{}{"mode": modeStr}},
		{Action: "mode", Params: map[string]interface{}{"value": modeStr}},
		{Action: "change_mode", Params: map[string]interface{}{"mode": modeStr}},
	}
	
	for _, req := range requests {
		if err := hc.trySetModeRequest(ctx, req); err == nil {
			return nil
		}
	}
	
	return fmt.Errorf("no working mode setting API endpoint found")
}

func (hc *HTTPClient) trySetModeEndpoint(ctx context.Context, endpoint, mode string) error {
	payload := map[string]string{"mode": mode}
	resp, err := hc.makeRequest(ctx, "POST", endpoint, payload)
	if err != nil {
		return err
	}
	
	if resp.Status != "ok" && resp.Status != "success" && resp.Status != "" {
		return fmt.Errorf("server error: %s", resp.Error)
	}
	
	return nil
}

func (hc *HTTPClient) trySetModeRequest(ctx context.Context, req ServerRequest) error {
	resp, err := hc.makeRequest(ctx, "POST", "/", req)
	if err != nil {
		return err
	}
	
	if resp.Status != "ok" && resp.Status != "success" && resp.Status != "" {
		return fmt.Errorf("server error: %s", resp.Error)
	}
	
	return nil
}